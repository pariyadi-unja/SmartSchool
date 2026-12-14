package lms

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/smartschool-id/smartschool/backend/internal/platform/objectstorage"
)

type Service struct {
	db      *pgxpool.Pool
	storage *objectstorage.Storage
}

func NewService(db *pgxpool.Pool, storage *objectstorage.Storage) *Service {
	return &Service{db: db, storage: storage}
}

var ErrNotFound = errors.New("not found")

var attachmentExts = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".webp": true,
	".pdf": true, ".doc": true, ".docx": true, ".xls": true, ".xlsx": true,
	".ppt": true, ".pptx": true, ".zip": true,
}

// PresignUpload issues a presigned PUT URL for a lesson/submission attachment.
func (s *Service) PresignUpload(ctx context.Context, tenantID, filename string) (uploadURL, objectKey string, err error) {
	ext := strings.ToLower(filepath.Ext(filename))
	if !attachmentExts[ext] {
		return "", "", fmt.Errorf("tipe file tidak diizinkan")
	}
	raw := make([]byte, 12)
	if _, err := rand.Read(raw); err != nil {
		return "", "", fmt.Errorf("generate key: %w", err)
	}
	key := fmt.Sprintf("lms/%s/%s%s", tenantID, hex.EncodeToString(raw), ext)
	url, err := s.storage.PresignPutURL(ctx, key, 15*time.Minute)
	if err != nil {
		return "", "", err
	}
	return url, key, nil
}

// AttachmentURL issues a short-lived presigned GET URL for an attachment key.
func (s *Service) AttachmentURL(ctx context.Context, tenantID, key string) (string, error) {
	if !strings.HasPrefix(key, "lms/"+tenantID+"/") {
		return "", fmt.Errorf("key tidak valid")
	}
	return s.storage.PresignGetURL(ctx, key, 15*time.Minute)
}

// StudentIDForUser resolves the student linked to a login account (siswa role).
func (s *Service) StudentIDForUser(ctx context.Context, tenantID, userID string) (string, error) {
	var studentID string
	err := s.db.QueryRow(ctx,
		`SELECT id::text FROM students WHERE tenant_id = $1::uuid AND user_id = $2::uuid AND deleted_at IS NULL LIMIT 1`,
		tenantID, userID).Scan(&studentID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", fmt.Errorf("no student linked to this account")
		}
		return "", fmt.Errorf("resolve student: %w", err)
	}
	return studentID, nil
}

// ---------- Materi ----------

type Material struct {
	ID            string  `json:"id"`
	Title         string  `json:"title"`
	Description   string  `json:"description"`
	AttachmentKey *string `json:"attachment_key"`
	CreatedAt     string  `json:"created_at"`
}

func (s *Service) AddMaterial(ctx context.Context, tenantID, assignmentID, title, description, attachmentKey, userID string) (*Material, error) {
	if title == "" {
		return nil, fmt.Errorf("title is required")
	}
	material := &Material{Title: title, Description: description}
	err := s.db.QueryRow(ctx, `
        INSERT INTO materials (tenant_id, teaching_assignment_id, title, description, attachment_key, created_by)
        SELECT $1::uuid, $2::uuid, $3, NULLIF($4, ''), NULLIF($5, ''), NULLIF($6, '')::uuid
        WHERE EXISTS (SELECT 1 FROM teaching_assignments a
                      WHERE a.tenant_id = $1::uuid AND a.id = $2::uuid)
        RETURNING id::text, to_char(created_at, 'YYYY-MM-DD HH24:MI')`,
		tenantID, assignmentID, title, description, attachmentKey, userID).
		Scan(&material.ID, &material.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("teaching assignment not found")
		}
		return nil, fmt.Errorf("add material: %w", err)
	}
	return material, nil
}

func (s *Service) ListMaterials(ctx context.Context, tenantID, assignmentID string) ([]Material, error) {
	rows, err := s.db.Query(ctx, `
        SELECT id::text, title, COALESCE(description, ''), attachment_key, to_char(created_at, 'YYYY-MM-DD HH24:MI')
        FROM materials
        WHERE tenant_id = $1::uuid AND teaching_assignment_id = $2::uuid
        ORDER BY created_at DESC`,
		tenantID, assignmentID)
	if err != nil {
		return nil, fmt.Errorf("list materials: %w", err)
	}
	defer rows.Close()

	items := []Material{}
	for rows.Next() {
		var material Material
		if err := rows.Scan(&material.ID, &material.Title, &material.Description, &material.AttachmentKey, &material.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan material: %w", err)
		}
		items = append(items, material)
	}
	return items, rows.Err()
}

// ---------- Tugas ----------

type Assignment struct {
	ID            string  `json:"id"`
	Title         string  `json:"title"`
	Description   string  `json:"description"`
	DueDate       string  `json:"due_date"`
	AttachmentKey *string `json:"attachment_key"`
}

func (s *Service) AddAssignment(ctx context.Context, tenantID, assignmentID, title, description, dueDate, attachmentKey, userID string) (*Assignment, error) {
	if title == "" {
		return nil, fmt.Errorf("title is required")
	}
	task := &Assignment{Title: title, Description: description}
	err := s.db.QueryRow(ctx, `
        INSERT INTO assignments (tenant_id, teaching_assignment_id, title, description, due_date, attachment_key, created_by)
        SELECT $1::uuid, $2::uuid, $3, NULLIF($4, ''), NULLIF($5, '')::date, NULLIF($6, ''), NULLIF($7, '')::uuid
        WHERE EXISTS (SELECT 1 FROM teaching_assignments a
                      WHERE a.tenant_id = $1::uuid AND a.id = $2::uuid)
        RETURNING id::text, COALESCE(due_date::text, '')`,
		tenantID, assignmentID, title, description, dueDate, attachmentKey, userID).
		Scan(&task.ID, &task.DueDate)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("teaching assignment not found")
		}
		return nil, fmt.Errorf("add assignment: %w", err)
	}
	return task, nil
}

func (s *Service) ListAssignments(ctx context.Context, tenantID, assignmentID string) ([]Assignment, error) {
	rows, err := s.db.Query(ctx, `
        SELECT a.id::text, a.title, COALESCE(a.description, ''), COALESCE(a.due_date::text, ''),
               a.attachment_key,
               (SELECT count(*) FROM assignment_submissions sub
                WHERE sub.tenant_id = a.tenant_id AND sub.assignment_id = a.id)
        FROM assignments a
        WHERE a.tenant_id = $1::uuid AND a.teaching_assignment_id = $2::uuid
        ORDER BY a.created_at DESC`,
		tenantID, assignmentID)
	if err != nil {
		return nil, fmt.Errorf("list assignments: %w", err)
	}
	defer rows.Close()

	items := []Assignment{}
	for rows.Next() {
		var task Assignment
		var submissionCount int64
		if err := rows.Scan(&task.ID, &task.Title, &task.Description, &task.DueDate, &task.AttachmentKey, &submissionCount); err != nil {
			return nil, fmt.Errorf("scan assignment: %w", err)
		}
		items = append(items, task)
	}
	return items, rows.Err()
}

type Submission struct {
	ID          string   `json:"id"`
	Assignment  string   `json:"assignment,omitempty"`
	StudentID   string   `json:"student_id"`
	NIS         string   `json:"nis"`
	FullName    string   `json:"full_name"`
	Note        *string  `json:"note"`
	Score       *float64 `json:"score"`
	Feedback    *string  `json:"feedback"`
	SubmittedAt string   `json:"submitted_at"`
}

// SubmitAssignment records (or replaces) a student's submission.
func (s *Service) SubmitAssignment(ctx context.Context, tenantID, assignmentID, studentID, note, attachmentKey string) (*Submission, error) {
	submission := &Submission{StudentID: studentID}
	err := s.db.QueryRow(ctx, `
        INSERT INTO assignment_submissions (tenant_id, assignment_id, student_id, note, attachment_key)
        SELECT $1::uuid, $2::uuid, $3::uuid, NULLIF($4, ''), NULLIF($5, '')
        WHERE EXISTS (
            SELECT 1 FROM assignments a
            WHERE a.tenant_id = $1::uuid AND a.id = $2::uuid
        )         AND EXISTS (
            SELECT 1 FROM student_enrollments e
            WHERE e.tenant_id = $1::uuid AND e.student_id = $3::uuid
              AND e.class_group_id = (
                  SELECT ta.class_group_id
                  FROM assignments a2
                  JOIN teaching_assignments ta ON ta.id = a2.teaching_assignment_id
                       AND ta.tenant_id = a2.tenant_id
                  WHERE a2.tenant_id = $1::uuid AND a2.id = $2::uuid
              )
        )
        ON CONFLICT (tenant_id, assignment_id, student_id) DO UPDATE SET
            note = EXCLUDED.note, attachment_key = EXCLUDED.attachment_key, submitted_at = now()
        RETURNING id::text, note, score, feedback, to_char(submitted_at, 'YYYY-MM-DD HH24:MI')`,
		tenantID, assignmentID, studentID, note, attachmentKey).
		Scan(&submission.ID, &submission.Note, &submission.Score, &submission.Feedback, &submission.SubmittedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("assignment not found or student not enrolled")
		}
		return nil, fmt.Errorf("submit assignment: %w", err)
	}
	return submission, nil
}

func (s *Service) ListSubmissions(ctx context.Context, tenantID, assignmentID string) ([]Submission, error) {
	rows, err := s.db.Query(ctx, `
        SELECT sub.id::text, sub.student_id::text, st.nis, st.full_name,
               sub.note, sub.score, sub.feedback, to_char(sub.submitted_at, 'YYYY-MM-DD HH24:MI')
        FROM assignment_submissions sub
        JOIN students st ON st.id = sub.student_id AND st.tenant_id = sub.tenant_id
        WHERE sub.tenant_id = $1::uuid AND sub.assignment_id = $2::uuid
        ORDER BY st.full_name`,
		tenantID, assignmentID)
	if err != nil {
		return nil, fmt.Errorf("list submissions: %w", err)
	}
	defer rows.Close()

	items := []Submission{}
	for rows.Next() {
		var submission Submission
		if err := rows.Scan(&submission.ID, &submission.StudentID, &submission.NIS,
			&submission.FullName, &submission.Note, &submission.Score,
			&submission.Feedback, &submission.SubmittedAt); err != nil {
			return nil, fmt.Errorf("scan submission: %w", err)
		}
		items = append(items, submission)
	}
	return items, rows.Err()
}

// MySubmissions returns a student's own submissions across assignments.
func (s *Service) MySubmissions(ctx context.Context, tenantID, studentID string) ([]Submission, error) {
	rows, err := s.db.Query(ctx, `
        SELECT sub.id::text, sub.student_id::text, st.nis, st.full_name,
               sub.note, sub.score, sub.feedback, to_char(sub.submitted_at, 'YYYY-MM-DD HH24:MI'),
               a.title
        FROM assignment_submissions sub
        JOIN students st ON st.id = sub.student_id AND st.tenant_id = sub.tenant_id
        JOIN assignments a ON a.id = sub.assignment_id AND a.tenant_id = sub.tenant_id
        WHERE sub.tenant_id = $1::uuid AND sub.student_id = $2::uuid
        ORDER BY sub.submitted_at DESC`,
		tenantID, studentID)
	if err != nil {
		return nil, fmt.Errorf("my submissions: %w", err)
	}
	defer rows.Close()

	items := []Submission{}
	for rows.Next() {
		var submission Submission
		if err := rows.Scan(&submission.ID, &submission.StudentID, &submission.NIS,
			&submission.FullName, &submission.Note, &submission.Score,
			&submission.Feedback, &submission.SubmittedAt, &submission.Assignment); err != nil {
			return nil, fmt.Errorf("scan submission: %w", err)
		}
		items = append(items, submission)
	}
	return items, rows.Err()
}

// GradeSubmission sets score and feedback for one submission.
func (s *Service) GradeSubmission(ctx context.Context, tenantID, submissionID string, score float64, feedback, userID string) error {
	if score < 0 || score > 100 {
		return fmt.Errorf("score must be between 0 and 100")
	}
	tag, err := s.db.Exec(ctx, `
        UPDATE assignment_submissions SET score = $3, feedback = NULLIF($4, ''), graded_by = NULLIF($5, '')::uuid
        WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, submissionID, score, feedback, userID)
	if err != nil {
		return fmt.Errorf("grade submission: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
