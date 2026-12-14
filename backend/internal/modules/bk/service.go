package bk

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")

type Service struct {
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

// ---------- Catatan konseling (rahasia — hanya peran BK & superadmin) ----------

type CounselingRecord struct {
	ID          string `json:"id"`
	StudentID   string `json:"student_id"`
	NIS         string `json:"nis"`
	FullName    string `json:"full_name"`
	Counselor   string `json:"counselor"`
	SessionDate string `json:"session_date"`
	Category    string `json:"category"`
	Summary     string `json:"summary"`
	FollowUp    *string `json:"follow_up"`
}

type CreateCounselingInput struct {
	StudentID  string
	Counselor  string
	SessionDate string
	Category   string
	Summary    string
	FollowUp   string
}

var validCategories = map[string]bool{"pribadi": true, "sosial": true, "belajar": true, "karier": true}

func (s *Service) CreateCounseling(ctx context.Context, tenantID string, input CreateCounselingInput) (*CounselingRecord, error) {
	if input.StudentID == "" || input.Summary == "" {
		return nil, fmt.Errorf("student_id and summary are required")
	}
	if !validCategories[input.Category] {
		input.Category = "pribadi"
	}

	record := &CounselingRecord{
		StudentID: input.StudentID, SessionDate: input.SessionDate,
		Category: input.Category, Summary: input.Summary,
	}
	err := s.db.QueryRow(ctx, `
        INSERT INTO counseling_records (tenant_id, student_id, counselor_user_id, session_date, category, summary, follow_up)
        SELECT $1::uuid, $2::uuid, $3::uuid, $4::date, $5, $6, NULLIF($7, '')
        WHERE EXISTS (SELECT 1 FROM students st
                      WHERE st.tenant_id = $1::uuid AND st.id = $2::uuid AND st.deleted_at IS NULL)
        RETURNING id::text`,
		tenantID, input.StudentID, input.Counselor, input.SessionDate, input.Category,
		input.Summary, input.FollowUp).Scan(&record.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("student not found")
		}
		return nil, fmt.Errorf("create counseling record: %w", err)
	}

	if err := s.fillCounselingNames(ctx, tenantID, record); err != nil {
		return nil, err
	}
	return record, nil
}

func (s *Service) fillCounselingNames(ctx context.Context, tenantID string, record *CounselingRecord) error {
	return s.db.QueryRow(ctx, `
        SELECT st.nis, st.full_name, u.display_name
        FROM counseling_records c
        JOIN students st ON st.id = c.student_id AND st.tenant_id = c.tenant_id
        JOIN users u ON u.id = c.counselor_user_id AND u.tenant_id = c.tenant_id
        WHERE c.tenant_id = $1::uuid AND c.id = $2::uuid`,
		tenantID, record.ID).Scan(&record.NIS, &record.FullName, &record.Counselor)
}

func (s *Service) ListCounseling(ctx context.Context, tenantID, studentID string) ([]CounselingRecord, error) {
	condition := " WHERE c.tenant_id = $1::uuid"
	args := []any{tenantID}
	if studentID != "" {
		condition += " AND c.student_id = $2::uuid"
		args = append(args, studentID)
	}
	rows, err := s.db.Query(ctx, `
        SELECT c.id::text, c.student_id::text, st.nis, st.full_name, u.display_name,
               c.session_date::text, c.category, c.summary, c.follow_up
        FROM counseling_records c
        JOIN students st ON st.id = c.student_id AND st.tenant_id = c.tenant_id
        JOIN users u ON u.id = c.counselor_user_id AND u.tenant_id = c.tenant_id`+condition+`
        ORDER BY c.session_date DESC, c.created_at DESC`, args...)
	if err != nil {
		return nil, fmt.Errorf("list counseling records: %w", err)
	}
	defer rows.Close()

	items := []CounselingRecord{}
	for rows.Next() {
		var record CounselingRecord
		if err := rows.Scan(&record.ID, &record.StudentID, &record.NIS, &record.FullName,
			&record.Counselor, &record.SessionDate, &record.Category, &record.Summary,
			&record.FollowUp); err != nil {
			return nil, fmt.Errorf("scan counseling record: %w", err)
		}
		items = append(items, record)
	}
	return items, rows.Err()
}

// ---------- Poin pelanggaran & penghargaan ----------

type PointRecord struct {
	ID          string  `json:"id"`
	StudentID   string  `json:"student_id"`
	NIS         string  `json:"nis"`
	FullName    string  `json:"full_name"`
	Kind        string  `json:"kind"`
	Category    string  `json:"category"`
	Points      int     `json:"points"`
	Description *string `json:"description"`
	EventDate   string  `json:"event_date"`
}

type CreatePointInput struct {
	StudentID   string
	Kind        string
	Category    string
	Points      int
	Description string
	EventDate   string
	RecordedBy  string
}

func (s *Service) CreatePoint(ctx context.Context, tenantID string, input CreatePointInput) (*PointRecord, error) {
	if input.Kind != "pelanggaran" && input.Kind != "penghargaan" {
		return nil, fmt.Errorf("kind must be pelanggaran or penghargaan")
	}
	if input.Category == "" {
		return nil, fmt.Errorf("category is required")
	}
	if input.Points <= 0 {
		return nil, fmt.Errorf("points must be positive (sign follows kind)")
	}
	if input.Kind == "pelanggaran" {
		input.Points = -input.Points
	}

	record := &PointRecord{
		StudentID: input.StudentID, Kind: input.Kind, Category: input.Category,
		Points: input.Points, EventDate: input.EventDate,
	}
	if input.Description != "" {
		record.Description = &input.Description
	}
	err := s.db.QueryRow(ctx, `
        INSERT INTO point_records (tenant_id, student_id, kind, category, points, description, event_date, recorded_by)
        SELECT $1::uuid, $2::uuid, $3, $4, $5, NULLIF($6, ''), $7::date, NULLIF($8, '')::uuid
        WHERE EXISTS (SELECT 1 FROM students st
                      WHERE st.tenant_id = $1::uuid AND st.id = $2::uuid AND st.deleted_at IS NULL)
        RETURNING id::text`,
		tenantID, input.StudentID, input.Kind, input.Category, input.Points,
		input.Description, input.EventDate, input.RecordedBy).Scan(&record.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("student not found")
		}
		return nil, fmt.Errorf("create point record: %w", err)
	}

	if err := s.fillPointNames(ctx, tenantID, record); err != nil {
		return nil, err
	}
	return record, nil
}

func (s *Service) fillPointNames(ctx context.Context, tenantID string, record *PointRecord) error {
	return s.db.QueryRow(ctx, `
        SELECT st.nis, st.full_name
        FROM point_records p
        JOIN students st ON st.id = p.student_id AND st.tenant_id = p.tenant_id
        WHERE p.tenant_id = $1::uuid AND p.id = $2::uuid`,
		tenantID, record.ID).Scan(&record.NIS, &record.FullName)
}

func (s *Service) ListPoints(ctx context.Context, tenantID, studentID string) ([]PointRecord, error) {
	condition := " WHERE p.tenant_id = $1::uuid"
	args := []any{tenantID}
	if studentID != "" {
		condition += " AND p.student_id = $2::uuid"
		args = append(args, studentID)
	}
	rows, err := s.db.Query(ctx, `
        SELECT p.id::text, p.student_id::text, st.nis, st.full_name,
               p.kind, p.category, p.points, p.description, p.event_date::text
        FROM point_records p
        JOIN students st ON st.id = p.student_id AND st.tenant_id = p.tenant_id`+condition+`
        ORDER BY p.event_date DESC, p.created_at DESC`, args...)
	if err != nil {
		return nil, fmt.Errorf("list point records: %w", err)
	}
	defer rows.Close()

	items := []PointRecord{}
	for rows.Next() {
		var record PointRecord
		if err := rows.Scan(&record.ID, &record.StudentID, &record.NIS, &record.FullName,
			&record.Kind, &record.Category, &record.Points, &record.Description,
			&record.EventDate); err != nil {
			return nil, fmt.Errorf("scan point record: %w", err)
		}
		items = append(items, record)
	}
	return items, rows.Err()
}

// PointTotals returns violation and reward totals for one student.
func (s *Service) PointTotals(ctx context.Context, tenantID, studentID string) (violations, rewards int, err error) {
	err = s.db.QueryRow(ctx, `
        SELECT
            COALESCE(sum(points) FILTER (WHERE kind = 'pelanggaran'), 0),
            COALESCE(sum(points) FILTER (WHERE kind = 'penghargaan'), 0)
        FROM point_records WHERE tenant_id = $1::uuid AND student_id = $2::uuid`,
		tenantID, studentID).Scan(&violations, &rewards)
	if err != nil {
		return 0, 0, fmt.Errorf("point totals: %w", err)
	}
	return violations, rewards, nil
}
