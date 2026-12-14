package extracurricular

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")

type Service struct {
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

type Extracurricular struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Coach      string `json:"coach"`
	Schedule   string `json:"schedule_note"`
	MemberCount int64 `json:"member_count"`
}

func (s *Service) Create(ctx context.Context, tenantID, name, coachTeacherID, scheduleNote string) (*Extracurricular, error) {
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	item := &Extracurricular{Name: name, Schedule: scheduleNote}
	err := s.db.QueryRow(ctx, `
        INSERT INTO extracurriculars (tenant_id, name, coach_teacher_id, schedule_note)
        VALUES ($1::uuid, $2, NULLIF($3, '')::uuid, NULLIF($4, ''))
        RETURNING id::text`,
		tenantID, name, coachTeacherID, scheduleNote).Scan(&item.ID)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, fmt.Errorf("ekskul %q sudah ada", name)
		}
		return nil, fmt.Errorf("create extracurricular: %w", err)
	}
	return item, nil
}

func (s *Service) List(ctx context.Context, tenantID string) ([]Extracurricular, error) {
	rows, err := s.db.Query(ctx, `
        SELECT x.id::text, x.name, COALESCE(t.full_name, ''), COALESCE(x.schedule_note, ''),
               (SELECT count(*) FROM extracurricular_members m
                WHERE m.tenant_id = x.tenant_id AND m.extracurricular_id = x.id)
        FROM extracurriculars x
        LEFT JOIN teachers t ON t.id = x.coach_teacher_id AND t.tenant_id = x.tenant_id
        WHERE x.tenant_id = $1::uuid
        ORDER BY x.name`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("list extracurriculars: %w", err)
	}
	defer rows.Close()

	items := []Extracurricular{}
	for rows.Next() {
		var item Extracurricular
		if err := rows.Scan(&item.ID, &item.Name, &item.Coach, &item.Schedule, &item.MemberCount); err != nil {
			return nil, fmt.Errorf("scan extracurricular: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Service) AddMember(ctx context.Context, tenantID, extracurricularID, studentID string) error {
	tag, err := s.db.Exec(ctx, `
        INSERT INTO extracurricular_members (tenant_id, extracurricular_id, student_id)
        SELECT $1::uuid, $2::uuid, $3::uuid
        WHERE EXISTS (SELECT 1 FROM extracurriculars x
                      WHERE x.tenant_id = $1::uuid AND x.id = $2::uuid)
          AND EXISTS (SELECT 1 FROM students st
                      WHERE st.tenant_id = $1::uuid AND st.id = $3::uuid AND st.deleted_at IS NULL)
        ON CONFLICT (tenant_id, extracurricular_id, student_id) DO NOTHING`,
		tenantID, extracurricularID, studentID)
	if err != nil {
		return fmt.Errorf("add member: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("ekskul atau siswa tidak ditemukan / sudah menjadi anggota")
	}
	return nil
}

func (s *Service) RemoveMember(ctx context.Context, tenantID, extracurricularID, studentID string) error {
	tag, err := s.db.Exec(ctx, `
        DELETE FROM extracurricular_members
        WHERE tenant_id = $1::uuid AND extracurricular_id = $2::uuid AND student_id = $3::uuid`,
		tenantID, extracurricularID, studentID)
	if err != nil {
		return fmt.Errorf("remove member: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

type Member struct {
	StudentID string `json:"student_id"`
	NIS       string `json:"nis"`
	FullName  string `json:"full_name"`
}

func (s *Service) ListMembers(ctx context.Context, tenantID, extracurricularID string) ([]Member, error) {
	rows, err := s.db.Query(ctx, `
        SELECT m.student_id::text, st.nis, st.full_name
        FROM extracurricular_members m
        JOIN students st ON st.id = m.student_id AND st.tenant_id = m.tenant_id
        WHERE m.tenant_id = $1::uuid AND m.extracurricular_id = $2::uuid
        ORDER BY st.full_name`, tenantID, extracurricularID)
	if err != nil {
		return nil, fmt.Errorf("list members: %w", err)
	}
	defer rows.Close()

	items := []Member{}
	for rows.Next() {
		var member Member
		if err := rows.Scan(&member.StudentID, &member.NIS, &member.FullName); err != nil {
			return nil, fmt.Errorf("scan member: %w", err)
		}
		items = append(items, member)
	}
	return items, rows.Err()
}

type Entry struct {
	StudentID string `json:"student_id"`
	Status    string `json:"status"`
}

var validStatuses = map[string]bool{"present": true, "absent": true, "permission": true}

func (s *Service) RecordAttendance(ctx context.Context, tenantID, extracurricularID, meetingDate, userID string, entries []Entry) (int, error) {
	if meetingDate == "" {
		return 0, fmt.Errorf("meeting_date is required")
	}
	set := 0
	for _, entry := range entries {
		if !validStatuses[entry.Status] {
			return set, fmt.Errorf("status must be present, absent, or permission")
		}
		tag, err := s.db.Exec(ctx, `
            INSERT INTO extracurricular_attendance
                (tenant_id, extracurricular_id, student_id, meeting_date, status)
            SELECT $1::uuid, $2::uuid, $3::uuid, $4::date, $5
            WHERE EXISTS (SELECT 1 FROM extracurricular_members m
                          WHERE m.tenant_id = $1::uuid AND m.extracurricular_id = $2::uuid
                            AND m.student_id = $3::uuid)
            ON CONFLICT (tenant_id, extracurricular_id, student_id, meeting_date) DO UPDATE SET
                status = EXCLUDED.status`,
			tenantID, extracurricularID, entry.StudentID, meetingDate, entry.Status)
		if err != nil {
			return set, fmt.Errorf("record attendance: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return set, fmt.Errorf("siswa bukan anggota ekskul ini")
		}
		set++
	}
	_ = userID
	return set, nil
}

type AttendanceRow struct {
	StudentID string `json:"student_id"`
	NIS       string `json:"nis"`
	FullName  string `json:"full_name"`
	MeetingDate string `json:"meeting_date"`
	Status    string `json:"status"`
}

func (s *Service) ListAttendance(ctx context.Context, tenantID, extracurricularID, month string) ([]AttendanceRow, error) {
	if month == "" {
		month = time.Now().Format("2006-01")
	}
	rows, err := s.db.Query(ctx, `
        SELECT a.student_id::text, st.nis, st.full_name, a.meeting_date::text, a.status
        FROM extracurricular_attendance a
        JOIN students st ON st.id = a.student_id AND st.tenant_id = a.tenant_id
        WHERE a.tenant_id = $1::uuid AND a.extracurricular_id = $2::uuid
          AND to_char(a.meeting_date, 'YYYY-MM') = $3
        ORDER BY a.meeting_date DESC, st.full_name`, tenantID, extracurricularID, month)
	if err != nil {
		return nil, fmt.Errorf("list attendance: %w", err)
	}
	defer rows.Close()

	items := []AttendanceRow{}
	for rows.Next() {
		var row AttendanceRow
		if err := rows.Scan(&row.StudentID, &row.NIS, &row.FullName, &row.MeetingDate, &row.Status); err != nil {
			return nil, fmt.Errorf("scan attendance: %w", err)
		}
		items = append(items, row)
	}
	return items, rows.Err()
}

func isUniqueViolation(err error) bool {
	var pgErr interface{ SQLState() string }
	if errors.As(err, &pgErr) {
		return pgErr.SQLState() == "23505"
	}
	return false
}
