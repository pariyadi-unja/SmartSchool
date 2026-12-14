package attendance

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

type Submission struct {
	ID                 string    `json:"id"`
	ClientSubmissionID string    `json:"client_submission_id"`
	UserID             string    `json:"user_id"`
	StudentID          *string   `json:"student_id"`
	SessionID          *string   `json:"session_id"`
	Method             string    `json:"method"`
	Latitude           *float64  `json:"latitude"`
	Longitude          *float64  `json:"longitude"`
	AccuracyM          *float64  `json:"accuracy_m"`
	MockLocation       bool      `json:"mock_location"`
	DistanceM          *float64  `json:"distance_m"`
	PhotoObjectKey     *string   `json:"photo_object_key"`
	PhotoStatus        string    `json:"photo_status"`
	Result             string    `json:"result"`
	RejectReason       *string   `json:"reject_reason"`
	LocalDate          string    `json:"local_date"`
	ServerReceivedAt   time.Time `json:"server_received_at"`

	PhotoUploadURL string `json:"photo_upload_url,omitempty"`
	Duplicate      bool   `json:"duplicate,omitempty"`
}

type CreateSubmissionInput struct {
	ClientSubmissionID string
	UserID             string
	StudentID          string
	Latitude           float64
	Longitude          float64
	AccuracyM          float64
	MockLocation       bool
	ClientCreatedAt    *time.Time
}

// CreateSubmission applies the offline-first presensi flow: idempotent on the
// client-generated ID, geo-fenced server-side, one accepted presence per day.
func (s *Service) CreateSubmission(ctx context.Context, tenantID string, input CreateSubmissionInput) (*Submission, error) {
	if input.ClientSubmissionID == "" {
		return nil, fmt.Errorf("client_submission_id is required")
	}

	// 1. Idempotent retry: same client ID returns the original submission.
	existing, err := s.submissionByClientID(ctx, tenantID, input.ClientSubmissionID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		if err := s.attachPhotoURL(ctx, existing); err != nil {
			return nil, err
		}
		existing.Duplicate = true
		return existing, nil
	}

	// 2. Anti-replay: one accepted GPS presence per person per day.
	if daily, err := s.acceptedSubmissionForDay(ctx, tenantID, input.UserID, input.StudentID); err != nil {
		return nil, err
	} else if daily != nil {
		if err := s.attachPhotoURL(ctx, daily); err != nil {
			return nil, err
		}
		daily.Duplicate = true
		return daily, nil
	}

	// 3. Geo-fence evaluation (server-side, never trusting the client).
	schoolLat, schoolLng, radiusM, err := s.geo.AttendanceFence(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	verdict := EvaluatePosition(input.Latitude, input.Longitude, schoolLat, schoolLng, radiusM, input.MockLocation)

	// 4. Link to the student's class session when attending as a student.
	sessionID, err := s.sessionForStudent(ctx, tenantID, input.StudentID)
	if err != nil {
		return nil, err
	}

	submission := &Submission{
		ClientSubmissionID: input.ClientSubmissionID,
		UserID:             input.UserID,
		Method:             "gps_photo",
		Latitude:           &input.Latitude,
		Longitude:          &input.Longitude,
		AccuracyM:          &input.AccuracyM,
		MockLocation:       input.MockLocation,
		DistanceM:          &verdict.Distance,
		PhotoStatus:        "pending",
		Result:             verdict.Result,
		LocalDate:          LocalDate(time.Now()),
	}
	if verdict.Reason != "" {
		submission.RejectReason = &verdict.Reason
	}
	if input.StudentID != "" {
		submission.StudentID = &input.StudentID
	}
	if sessionID != "" {
		submission.SessionID = &sessionID
	}

	err = s.db.QueryRow(ctx, `
        INSERT INTO attendance_submissions
            (tenant_id, client_submission_id, user_id, student_id, session_id, method,
             latitude, longitude, accuracy_m, mock_location, distance_m,
             photo_status, result, reject_reason, local_date, client_created_at)
        VALUES ($1::uuid, $2, $3::uuid, NULLIF($4, '')::uuid, NULLIF($5, '')::uuid, 'gps_photo',
                $6, $7, $8, $9, $10, 'pending', $11, $12, $13::date, $14)
        RETURNING id::text`,
		tenantID, input.ClientSubmissionID, input.UserID, input.StudentID, sessionID,
		input.Latitude, input.Longitude, input.AccuracyM, input.MockLocation, verdict.Distance,
		verdict.Result, verdict.Reason, submission.LocalDate, input.ClientCreatedAt).
		Scan(&submission.ID)
	if err != nil {
		if isUniqueViolation(err) {
			// Concurrent duplicate; return the stored one.
			return s.submissionByClientID(ctx, tenantID, input.ClientSubmissionID)
		}
		return nil, fmt.Errorf("create submission: %w", err)
	}

	// Bind the photo object key now so the client can upload to the presigned
	// URL even while offline (upload happens right after this response).
	objectKey := fmt.Sprintf("attendance/%s/%s.jpg", tenantID, submission.ID)
	if _, err := s.db.Exec(ctx,
		`UPDATE attendance_submissions SET photo_object_key = $3
         WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, submission.ID, objectKey); err != nil {
		return nil, fmt.Errorf("bind photo key: %w", err)
	}
	submission.PhotoObjectKey = &objectKey

	// 5. Accepted student presence writes/updates the attendance record.
	if verdict.Result == ResultAccepted && input.StudentID != "" && sessionID != "" {
		if _, err := s.db.Exec(ctx, `
            INSERT INTO attendance_records (tenant_id, session_id, student_id, status, method, submission_id)
            SELECT $1::uuid, $2::uuid, $3::uuid, 'present', 'gps_photo', $4::uuid
            WHERE EXISTS (
                SELECT 1 FROM attendance_sessions s
                WHERE s.tenant_id = $1::uuid AND s.id = $2::uuid
            )
            ON CONFLICT (tenant_id, session_id, student_id) DO UPDATE SET
                status = 'present', method = 'gps_photo', submission_id = EXCLUDED.submission_id,
                updated_at = now()`,
			tenantID, sessionID, input.StudentID, submission.ID); err != nil {
			return nil, fmt.Errorf("write attendance record: %w", err)
		}
	}

	if err := s.attachPhotoURL(ctx, submission); err != nil {
		return nil, err
	}
	return submission, nil
}

// ConfirmPhoto verifies the client uploaded the photo to the presigned URL.
func (s *Service) ConfirmPhoto(ctx context.Context, tenantID, submissionID string) (*Submission, error) {
	var objectKey *string
	err := s.db.QueryRow(ctx, `
        SELECT photo_object_key FROM attendance_submissions
        WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, submissionID).Scan(&objectKey)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("load submission: %w", err)
	}
	if objectKey == nil {
		return nil, fmt.Errorf("submission has no photo key")
	}

	exists, err := s.storage.Exists(ctx, *objectKey)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, fmt.Errorf("photo object not found in storage")
	}

	if _, err := s.db.Exec(ctx, `
        UPDATE attendance_submissions SET photo_status = 'uploaded'
        WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, submissionID); err != nil {
		return nil, fmt.Errorf("mark photo uploaded: %w", err)
	}

	return s.submissionByID(ctx, tenantID, submissionID)
}

type ListSubmissionsResult struct {
	Items []Submission `json:"items"`
	Total int64        `json:"total"`
}

func (s *Service) ListSubmissions(ctx context.Context, tenantID, date, result string, limit, offset int) (*ListSubmissionsResult, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	condition := ""
	args := []any{tenantID, limit, offset}
	if date != "" {
		condition += " AND local_date = $4::date"
		args = append(args, date)
	}
	if result != "" {
		args = append(args, result)
		condition += fmt.Sprintf(" AND result = $%d", len(args))
	}

	rows, err := s.db.Query(ctx, `
        SELECT id::text, client_submission_id, user_id::text, COALESCE(student_id::text, ''),
               COALESCE(session_id::text, ''), method, latitude, longitude, accuracy_m,
               mock_location, distance_m, COALESCE(photo_object_key, ''), photo_status,
               result, COALESCE(reject_reason, ''), local_date::text, server_received_at,
               count(*) OVER () AS total
        FROM attendance_submissions
        WHERE tenant_id = $1::uuid`+condition+`
        ORDER BY server_received_at DESC
        LIMIT $2 OFFSET $3`, args...)
	if err != nil {
		return nil, fmt.Errorf("list submissions: %w", err)
	}
	defer rows.Close()

	out := &ListSubmissionsResult{Items: []Submission{}}
	for rows.Next() {
		var submission Submission
		var studentID, sessionID, objectKey, rejectReason string
		if err := rows.Scan(&submission.ID, &submission.ClientSubmissionID, &submission.UserID,
			&studentID, &sessionID, &submission.Method, &submission.Latitude, &submission.Longitude,
			&submission.AccuracyM, &submission.MockLocation, &submission.DistanceM, &objectKey,
			&submission.PhotoStatus, &submission.Result, &rejectReason, &submission.LocalDate,
			&submission.ServerReceivedAt, &out.Total); err != nil {
			return nil, fmt.Errorf("scan submission: %w", err)
		}
		setPointerStrings(&submission, studentID, sessionID, objectKey, rejectReason)
		out.Items = append(out.Items, submission)
	}
	return out, rows.Err()
}

// MySubmissions returns the caller's recent submissions (mobile history).
func (s *Service) MySubmissions(ctx context.Context, tenantID, userID string, limit int) ([]Submission, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}

	rows, err := s.db.Query(ctx, `
        SELECT id::text, client_submission_id, user_id::text, COALESCE(student_id::text, ''),
               COALESCE(session_id::text, ''), method, latitude, longitude, accuracy_m,
               mock_location, distance_m, COALESCE(photo_object_key, ''), photo_status,
               result, COALESCE(reject_reason, ''), local_date::text, server_received_at
        FROM attendance_submissions
        WHERE tenant_id = $1::uuid AND user_id = $2::uuid
        ORDER BY server_received_at DESC
        LIMIT $3`,
		tenantID, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("list my submissions: %w", err)
	}
	defer rows.Close()

	items := []Submission{}
	for rows.Next() {
		var submission Submission
		var studentID, sessionID, objectKey, rejectReason string
		if err := rows.Scan(&submission.ID, &submission.ClientSubmissionID, &submission.UserID,
			&studentID, &sessionID, &submission.Method, &submission.Latitude, &submission.Longitude,
			&submission.AccuracyM, &submission.MockLocation, &submission.DistanceM, &objectKey,
			&submission.PhotoStatus, &submission.Result, &rejectReason, &submission.LocalDate,
			&submission.ServerReceivedAt); err != nil {
			return nil, fmt.Errorf("scan submission: %w", err)
		}
		setPointerStrings(&submission, studentID, sessionID, objectKey, rejectReason)
		items = append(items, submission)
	}
	return items, rows.Err()
}

func setPointerStrings(submission *Submission, studentID, sessionID, objectKey, rejectReason string) {
	if studentID != "" {
		submission.StudentID = &studentID
	}
	if sessionID != "" {
		submission.SessionID = &sessionID
	}
	if objectKey != "" {
		submission.PhotoObjectKey = &objectKey
	}
	if rejectReason != "" {
		submission.RejectReason = &rejectReason
	}
}

func (s *Service) attachPhotoURL(ctx context.Context, submission *Submission) error {
	if submission.PhotoStatus != "pending" || submission.PhotoObjectKey == nil {
		return nil
	}
	url, err := s.storage.PresignPutURL(ctx, *submission.PhotoObjectKey, 15*time.Minute)
	if err != nil {
		return err
	}
	submission.PhotoUploadURL = url
	return nil
}

func (s *Service) submissionByClientID(ctx context.Context, tenantID, clientID string) (*Submission, error) {
	row := s.db.QueryRow(ctx, `
        SELECT id::text, client_submission_id, user_id::text, COALESCE(student_id::text, ''),
               COALESCE(session_id::text, ''), method, latitude, longitude, accuracy_m,
               mock_location, distance_m, COALESCE(photo_object_key, ''), photo_status,
               result, COALESCE(reject_reason, ''), local_date::text, server_received_at
        FROM attendance_submissions
        WHERE tenant_id = $1::uuid AND client_submission_id = $2`,
		tenantID, clientID)
	return s.scanSubmission(row)
}

func (s *Service) submissionByID(ctx context.Context, tenantID, id string) (*Submission, error) {
	row := s.db.QueryRow(ctx, `
        SELECT id::text, client_submission_id, user_id::text, COALESCE(student_id::text, ''),
               COALESCE(session_id::text, ''), method, latitude, longitude, accuracy_m,
               mock_location, distance_m, COALESCE(photo_object_key, ''), photo_status,
               result, COALESCE(reject_reason, ''), local_date::text, server_received_at
        FROM attendance_submissions
        WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, id)
	submission, err := s.scanSubmission(row)
	if err != nil {
		return nil, err
	}
	if err := s.attachPhotoURL(ctx, submission); err != nil {
		return nil, err
	}
	return submission, nil
}

func (s *Service) acceptedSubmissionForDay(ctx context.Context, tenantID, userID, studentID string) (*Submission, error) {
	if studentID != "" {
		row := s.db.QueryRow(ctx, `
            SELECT id::text, client_submission_id, user_id::text, COALESCE(student_id::text, ''),
                   COALESCE(session_id::text, ''), method, latitude, longitude, accuracy_m,
                   mock_location, distance_m, COALESCE(photo_object_key, ''), photo_status,
                   result, COALESCE(reject_reason, ''), local_date::text, server_received_at
            FROM attendance_submissions
            WHERE tenant_id = $1::uuid AND student_id = $2::uuid
              AND local_date = $3::date AND result = 'accepted'
            LIMIT 1`,
			tenantID, studentID, LocalDate(time.Now()))
		submission, err := s.scanSubmission(row)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return submission, err
	}

	row := s.db.QueryRow(ctx, `
        SELECT id::text, client_submission_id, user_id::text, COALESCE(student_id::text, ''),
               COALESCE(session_id::text, ''), method, latitude, longitude, accuracy_m,
               mock_location, distance_m, COALESCE(photo_object_key, ''), photo_status,
               result, COALESCE(reject_reason, ''), local_date::text, server_received_at
        FROM attendance_submissions
        WHERE tenant_id = $1::uuid AND user_id = $2::uuid AND student_id IS NULL
          AND local_date = $3::date AND result = 'accepted'
        LIMIT 1`,
		tenantID, userID, LocalDate(time.Now()))
	submission, err := s.scanSubmission(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return submission, err
}

type rowScanner interface{ Scan(dest ...any) error }

func (s *Service) scanSubmission(row rowScanner) (*Submission, error) {
	submission := &Submission{}
	var studentID, sessionID, objectKey, rejectReason string
	if err := row.Scan(&submission.ID, &submission.ClientSubmissionID, &submission.UserID,
		&studentID, &sessionID, &submission.Method, &submission.Latitude, &submission.Longitude,
		&submission.AccuracyM, &submission.MockLocation, &submission.DistanceM, &objectKey,
		&submission.PhotoStatus, &submission.Result, &rejectReason, &submission.LocalDate,
		&submission.ServerReceivedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("scan submission: %w", err)
	}
	setPointerStrings(submission, studentID, sessionID, objectKey, rejectReason)
	return submission, nil
}

// sessionForStudent resolves (and opens) the day's session for the student's
// enrolled class. Teachers pass an empty student ID and skip this step.
func (s *Service) sessionForStudent(ctx context.Context, tenantID, studentID string) (string, error) {
	if studentID == "" {
		return "", nil
	}
	var classGroupID string
	err := s.db.QueryRow(ctx, `
        SELECT e.class_group_id::text
        FROM student_enrollments e
        JOIN class_groups g ON g.id = e.class_group_id AND g.tenant_id = e.tenant_id
        JOIN semesters sem ON sem.id = g.semester_id AND sem.tenant_id = g.tenant_id
        WHERE e.tenant_id = $1::uuid AND e.student_id = $2::uuid AND sem.is_active
        LIMIT 1`,
		tenantID, studentID).Scan(&classGroupID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("find student class: %w", err)
	}

	var sessionID string
	err = s.db.QueryRow(ctx, `
        INSERT INTO attendance_sessions (tenant_id, class_group_id, session_date)
        VALUES ($1::uuid, $2::uuid, $3::date)
        ON CONFLICT (tenant_id, class_group_id, session_date) DO NOTHING
        RETURNING id::text`,
		tenantID, classGroupID, LocalDate(time.Now())).Scan(&sessionID)
	if errors.Is(err, pgx.ErrNoRows) {
		err = s.db.QueryRow(ctx, `
            SELECT id::text FROM attendance_sessions
            WHERE tenant_id = $1::uuid AND class_group_id = $2::uuid AND session_date = $3::date`,
			tenantID, classGroupID, LocalDate(time.Now())).Scan(&sessionID)
	}
	if err != nil {
		return "", fmt.Errorf("open student session: %w", err)
	}
	return sessionID, nil
}

// PhotoURL issues a short-lived presigned GET URL for a stored photo.
func (s *Service) PhotoURL(ctx context.Context, tenantID, submissionID string) (string, error) {
	var objectKey *string
	var photoStatus string
	err := s.db.QueryRow(ctx, `
        SELECT photo_object_key, photo_status FROM attendance_submissions
        WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, submissionID).Scan(&objectKey, &photoStatus)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", fmt.Errorf("load submission: %w", err)
	}
	if objectKey == nil || photoStatus != "uploaded" {
		return "", fmt.Errorf("foto belum tersimpan untuk submission ini")
	}

	url, err := s.storage.PresignGetURL(ctx, *objectKey, 15*time.Minute)
	if err != nil {
		return "", err
	}
	return url, nil
}

// CleanupOldPhotos deletes photo objects (and clears their keys) for
// submissions older than the retention window. Implements the UU PDP
// retention checklist (docs/03-regulatory.md).
func (s *Service) CleanupOldPhotos(ctx context.Context, retentionMonths int) (deleted int, err error) {
	if retentionMonths <= 0 {
		retentionMonths = 6
	}

	rows, err := s.db.Query(ctx, `
        SELECT id::text, photo_object_key
        FROM attendance_submissions
        WHERE photo_object_key IS NOT NULL
          AND server_received_at < now() - ($1 || ' months')::interval`,
		retentionMonths)
	if err != nil {
		return 0, fmt.Errorf("list expired photos: %w", err)
	}
	defer rows.Close()

	type photoRow struct {
		id  string
		key string
	}
	var photos []photoRow
	for rows.Next() {
		var row photoRow
		if err := rows.Scan(&row.id, &row.key); err != nil {
			return deleted, fmt.Errorf("scan expired photo: %w", err)
		}
		photos = append(photos, row)
	}
	if err := rows.Err(); err != nil {
		return deleted, fmt.Errorf("iterate expired photos: %w", err)
	}

	for _, photo := range photos {
		if err := s.storage.Remove(ctx, photo.key); err != nil {
			return deleted, err
		}
		if _, err := s.db.Exec(ctx, `
            UPDATE attendance_submissions SET photo_object_key = NULL
            WHERE id = $1::uuid`, photo.id); err != nil {
			return deleted, fmt.Errorf("clear photo key: %w", err)
		}
		deleted++
	}
	return deleted, nil
}

func isUniqueViolation(err error) bool {
	var pgErr interface{ SQLState() string }
	if errors.As(err, &pgErr) {
		return pgErr.SQLState() == "23505"
	}
	return false
}
