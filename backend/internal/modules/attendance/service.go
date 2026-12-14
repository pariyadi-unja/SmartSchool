package attendance

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/smartschool-id/smartschool/backend/internal/platform/objectstorage"
)

var (
	ErrNotFound       = errors.New("not found")
	ErrInvalidStatus  = errors.New("status must be one of present, permission, sick, absent")
	ErrNotEnrolled    = errors.New("student is not enrolled in this class")
	ErrSessionClosed  = errors.New("session is closed")
	ErrNoLocation     = errors.New("school location is not configured")
)

type Service struct {
	db       *pgxpool.Pool
	storage  *objectstorage.Storage
	geo      GeoProvider
	calendar CalendarProvider
}

// GeoProvider supplies the school attendance fence; implemented by the school module.
type GeoProvider interface {
	AttendanceFence(ctx context.Context, tenantID string) (lat, lng, radiusM float64, err error)
}

// CalendarProvider supplies effective school days; implemented by the academic module.
type CalendarProvider interface {
	EffectiveDaysInMonth(ctx context.Context, tenantID, month string) (int, error)
}

func NewService(db *pgxpool.Pool, storage *objectstorage.Storage, geo GeoProvider, calendar CalendarProvider) *Service {
	return &Service{db: db, storage: storage, geo: geo, calendar: calendar}
}

const (
	StatusPresent    = "present"
	StatusPermission = "permission"
	StatusSick       = "sick"
	StatusAbsent     = "absent"
)

var validStatuses = map[string]bool{
	StatusPresent: true, StatusPermission: true, StatusSick: true, StatusAbsent: true,
}

type Session struct {
	ID            string `json:"id"`
	ClassGroupID  string `json:"class_group_id"`
	SessionDate   string `json:"session_date"`
	Status        string `json:"status"`
	RecordedCount int64  `json:"recorded_count"`
}

type Record struct {
	ID          string `json:"id"`
	StudentID   string `json:"student_id"`
	NIS         string `json:"nis"`
	FullName    string `json:"full_name"`
	Status      string `json:"status"`
	Method      string `json:"method"`
	RecordedAt  string `json:"recorded_at"`
}

type SessionDetail struct {
	Session Session  `json:"session"`
	Roster  []Record `json:"roster"`
}

// GetOrCreateSession returns today's (or the given date's) session for a class.
func (s *Service) GetOrCreateSession(ctx context.Context, tenantID, classGroupID, sessionDate, userID string) (*Session, error) {
	created, err := s.db.Exec(ctx, `
        INSERT INTO attendance_sessions (tenant_id, class_group_id, session_date, opened_by_user_id)
        SELECT $1::uuid, $2::uuid, $3::date, $4::uuid
        WHERE EXISTS (
            SELECT 1 FROM class_groups g WHERE g.tenant_id = $1::uuid AND g.id = $2::uuid
        )
        ON CONFLICT (tenant_id, class_group_id, session_date) DO NOTHING`,
		tenantID, classGroupID, sessionDate, userID)
	if err != nil {
		return nil, fmt.Errorf("open session: %w", err)
	}
	_ = created

	return s.getSession(ctx, tenantID, classGroupID, sessionDate)
}

func (s *Service) getSession(ctx context.Context, tenantID, classGroupID, sessionDate string) (*Session, error) {
	row := s.db.QueryRow(ctx, `
        SELECT id::text, class_group_id::text, session_date::text,
               CASE WHEN status IS NULL THEN 'open' ELSE status END,
               (SELECT count(*) FROM attendance_records r WHERE r.tenant_id = s.tenant_id AND r.session_id = s.id)
        FROM (
            SELECT id, class_group_id, session_date, tenant_id, NULL::text AS status
            FROM attendance_sessions
            WHERE tenant_id = $1::uuid AND class_group_id = $2::uuid AND session_date = $3::date
        ) s`,
		tenantID, classGroupID, sessionDate)

	var session Session
	if err := row.Scan(&session.ID, &session.ClassGroupID, &session.SessionDate, &session.Status, &session.RecordedCount); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("load session: %w", err)
	}
	return &session, nil
}

// SessionDetail returns the session plus the full roster with recorded status.
func (s *Service) SessionDetail(ctx context.Context, tenantID, sessionID string) (*SessionDetail, error) {
	var classGroupID, sessionDate string
	err := s.db.QueryRow(ctx, `
        SELECT class_group_id::text, session_date::text
        FROM attendance_sessions
        WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, sessionID).Scan(&classGroupID, &sessionDate)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("load session: %w", err)
	}

	rows, err := s.db.Query(ctx, `
        SELECT st.id::text, st.nis, st.full_name,
               COALESCE(r.status, ''), COALESCE(r.method, ''),
               COALESCE(to_char(r.recorded_at, 'YYYY-MM-DD HH24:MI'), ''),
               COALESCE(r.id::text, '')
        FROM student_enrollments e
        JOIN students st ON st.id = e.student_id AND st.tenant_id = e.tenant_id AND st.deleted_at IS NULL
        LEFT JOIN attendance_sessions s
            ON s.tenant_id = e.tenant_id AND s.class_group_id = e.class_group_id AND s.session_date = $3::date
        LEFT JOIN attendance_records r
            ON r.tenant_id = e.tenant_id AND r.session_id = s.id AND r.student_id = e.student_id
        WHERE e.tenant_id = $1::uuid AND e.class_group_id = $2::uuid
        ORDER BY st.full_name`,
		tenantID, classGroupID, sessionDate)
	if err != nil {
		return nil, fmt.Errorf("load roster: %w", err)
	}
	defer rows.Close()

	detail := &SessionDetail{Session: Session{
		ID: sessionID, ClassGroupID: classGroupID, SessionDate: sessionDate, Status: "open",
	}, Roster: []Record{}}
	for rows.Next() {
		var record Record
		var recordID string
		if err := rows.Scan(&record.StudentID, &record.NIS, &record.FullName,
			&record.Status, &record.Method, &record.RecordedAt, &recordID); err != nil {
			return nil, fmt.Errorf("scan roster: %w", err)
		}
		record.ID = recordID
		detail.Roster = append(detail.Roster, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate roster: %w", err)
	}
	return detail, nil
}

type BulkRecordInput struct {
	StudentID string `json:"student_id"`
	Status    string `json:"status"`
}

// BulkSetRecords upserts one record per student for a session (the "all
// present plus corrections" flow is a list of these entries).
func (s *Service) BulkSetRecords(ctx context.Context, tenantID, sessionID, userID string, entries []BulkRecordInput) (int, error) {
	set := 0
	for _, entry := range entries {
		if !validStatuses[entry.Status] {
			return set, ErrInvalidStatus
		}
		tag, err := s.db.Exec(ctx, `
            INSERT INTO attendance_records (tenant_id, session_id, student_id, status, method, recorded_by_user_id)
            SELECT $1::uuid, $2::uuid, $3::uuid, $4, 'manual_web', $5::uuid
            FROM attendance_sessions sess
            WHERE sess.tenant_id = $1::uuid AND sess.id = $2::uuid
              AND EXISTS (
                  SELECT 1 FROM student_enrollments e
                  WHERE e.tenant_id = $1::uuid
                    AND e.student_id = $3::uuid
                    AND e.class_group_id = sess.class_group_id
              )
            ON CONFLICT (tenant_id, session_id, student_id) DO UPDATE SET
                status = EXCLUDED.status,
                method = EXCLUDED.method,
                recorded_by_user_id = EXCLUDED.recorded_by_user_id,
                updated_at = now()`,
			tenantID, sessionID, entry.StudentID, entry.Status, userID)
		if err != nil {
			return set, fmt.Errorf("set record: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return set, ErrNotEnrolled
		}
		set++
	}
	return set, nil
}

func (s *Service) ChangeRecord(ctx context.Context, tenantID, recordID, status, userID string) error {
	if !validStatuses[status] {
		return ErrInvalidStatus
	}
	tag, err := s.db.Exec(ctx, `
        UPDATE attendance_records r SET status = $3, method = 'manual_web',
               recorded_by_user_id = $4::uuid, updated_at = now()
        FROM attendance_sessions s
        WHERE r.tenant_id = $1::uuid AND r.id = $2::uuid
          AND s.tenant_id = r.tenant_id AND s.id = r.session_id`,
		tenantID, recordID, status, userID)
	if err != nil {
		return fmt.Errorf("change record: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

type StudentSummary struct {
	StudentID  string `json:"student_id"`
	NIS        string `json:"nis"`
	FullName   string `json:"full_name"`
	Present    int    `json:"present"`
	Permission int    `json:"permission"`
	Sick       int    `json:"sick"`
	Absent     int    `json:"absent"`
}

// MonthlySummary aggregates per-student attendance counts for a class in a
// month (YYYY-MM), covering the sessions that exist for that class.
func (s *Service) MonthlySummary(ctx context.Context, tenantID, classGroupID, month string) ([]StudentSummary, error) {
	rows, err := s.db.Query(ctx, `
        SELECT st.id::text, st.nis, st.full_name,
               count(*) FILTER (WHERE r.status = 'present'),
               count(*) FILTER (WHERE r.status = 'permission'),
               count(*) FILTER (WHERE r.status = 'sick'),
               count(*) FILTER (WHERE r.status = 'absent')
        FROM student_enrollments e
        JOIN students st ON st.id = e.student_id AND st.tenant_id = e.tenant_id AND st.deleted_at IS NULL
        LEFT JOIN attendance_sessions s
            ON s.tenant_id = e.tenant_id AND s.class_group_id = e.class_group_id
           AND to_char(s.session_date, 'YYYY-MM') = $3
        LEFT JOIN attendance_records r
            ON r.tenant_id = s.tenant_id AND r.session_id = s.id AND r.student_id = e.student_id
        WHERE e.tenant_id = $1::uuid AND e.class_group_id = $2::uuid
        GROUP BY st.id, st.nis, st.full_name
        ORDER BY st.full_name`,
		tenantID, classGroupID, month)
	if err != nil {
		return nil, fmt.Errorf("monthly summary: %w", err)
	}
	defer rows.Close()

	summary := []StudentSummary{}
	for rows.Next() {
		var item StudentSummary
		if err := rows.Scan(&item.StudentID, &item.NIS, &item.FullName,
			&item.Present, &item.Permission, &item.Sick, &item.Absent); err != nil {
			return nil, fmt.Errorf("scan summary: %w", err)
		}
		summary = append(summary, item)
	}
	return summary, rows.Err()
}

// localDate formats now in the school's timezone (Asia/Jakarta for MVP).
func LocalDate(now time.Time) string {
	jakarta, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return now.UTC().Format("2006-01-02")
	}
	return now.In(jakarta).Format("2006-01-02")
}
