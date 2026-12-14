package people

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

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

type Student struct {
	ID        string     `json:"id"`
	NIS       string     `json:"nis"`
	NISN      *string    `json:"nisn"`
	FullName  string     `json:"full_name"`
	Gender    *string    `json:"gender"`
	BirthDate *string    `json:"birth_date"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
}

type Teacher struct {
	ID       string    `json:"id"`
	NIP      *string   `json:"nip"`
	NUPTK    *string   `json:"nuptk"`
	FullName string    `json:"full_name"`
	Status   string    `json:"status"`
	Created  time.Time `json:"created_at"`
}

type Guardian struct {
	ID       string    `json:"id"`
	FullName string    `json:"full_name"`
	Phone    *string   `json:"phone"`
	Relation string    `json:"relation"`
	Primary  bool      `json:"is_primary"`
}

type CreateStudentInput struct {
	NIS       string
	NISN      string
	FullName  string
	Gender    string
	BirthDate string
}

func (s *Service) CreateStudent(ctx context.Context, tenantID string, input CreateStudentInput) (*Student, error) {
	input.NIS = strings.TrimSpace(input.NIS)
	input.FullName = strings.TrimSpace(input.FullName)
	if input.NIS == "" {
		return nil, fmt.Errorf("nis is required")
	}
	if input.FullName == "" {
		return nil, fmt.Errorf("full_name is required")
	}
	if input.Gender != "" && input.Gender != "L" && input.Gender != "P" {
		return nil, fmt.Errorf("gender must be L or P")
	}

	student := &Student{NIS: input.NIS, FullName: input.FullName, Status: "active"}
	err := s.db.QueryRow(ctx, `
        INSERT INTO students (tenant_id, nis, nisn, full_name, gender, birth_date)
        VALUES ($1::uuid, $2, NULLIF($3, ''), $4, NULLIF($5, ''), NULLIF($6, '')::date)
        RETURNING id::text, nisn, gender, birth_date::text, status, created_at`,
		tenantID, input.NIS, strings.TrimSpace(input.NISN), input.FullName, input.Gender, input.BirthDate).
		Scan(&student.ID, &student.NISN, &student.Gender, &student.BirthDate, &student.Status, &student.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, fmt.Errorf("NIS/NISN %q already exists", input.NIS)
		}
		return nil, fmt.Errorf("create student: %w", err)
	}
	return student, nil
}

type ListStudentsResult struct {
	Items []Student `json:"items"`
	Total int64     `json:"total"`
}

func (s *Service) ListStudents(ctx context.Context, tenantID string, limit, offset int, search string) (*ListStudentsResult, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	filter := ""
	args := []any{tenantID, limit, offset}
	if search != "" {
		filter = " AND (full_name ILIKE $4 OR nis ILIKE $4)"
		args = append(args, "%"+search+"%")
	}

	rows, err := s.db.Query(ctx, `
        SELECT id::text, nis, nisn, full_name, gender, birth_date::text, status, created_at,
               count(*) OVER () AS total
        FROM students
        WHERE tenant_id = $1::uuid AND deleted_at IS NULL`+filter+`
        ORDER BY full_name LIMIT $2 OFFSET $3`, args...)
	if err != nil {
		return nil, fmt.Errorf("list students: %w", err)
	}
	defer rows.Close()

	result := &ListStudentsResult{Items: []Student{}}
	for rows.Next() {
		var student Student
		if err := rows.Scan(&student.ID, &student.NIS, &student.NISN, &student.FullName, &student.Gender,
			&student.BirthDate, &student.Status, &student.CreatedAt, &result.Total); err != nil {
			return nil, fmt.Errorf("scan student: %w", err)
		}
		result.Items = append(result.Items, student)
	}
	return result, rows.Err()
}

func (s *Service) GetStudent(ctx context.Context, tenantID, studentID string) (*Student, error) {
	row := s.db.QueryRow(ctx, `
        SELECT id::text, nis, nisn, full_name, gender, birth_date::text, status, created_at
        FROM students
        WHERE tenant_id = $1::uuid AND id = $2::uuid AND deleted_at IS NULL`,
		tenantID, studentID)

	var student Student
	if err := row.Scan(&student.ID, &student.NIS, &student.NISN, &student.FullName, &student.Gender,
		&student.BirthDate, &student.Status, &student.CreatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get student: %w", err)
	}
	return &student, nil
}

func (s *Service) CreateTeacher(ctx context.Context, tenantID, nip, nuptk, fullName string) (*Teacher, error) {
	fullName = strings.TrimSpace(fullName)
	if fullName == "" {
		return nil, fmt.Errorf("full_name is required")
	}

	teacher := &Teacher{NIP: nil, FullName: fullName, Status: "active"}
	err := s.db.QueryRow(ctx, `
        INSERT INTO teachers (tenant_id, nip, nuptk, full_name)
        VALUES ($1::uuid, NULLIF($2, ''), NULLIF($3, ''), $4)
        RETURNING id::text, nip, nuptk, status, created_at`,
		tenantID, strings.TrimSpace(nip), strings.TrimSpace(nuptk), fullName).
		Scan(&teacher.ID, &teacher.NIP, &teacher.NUPTK, &teacher.Status, &teacher.Created)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, fmt.Errorf("NIP %q already exists", nip)
		}
		return nil, fmt.Errorf("create teacher: %w", err)
	}
	return teacher, nil
}

func (s *Service) ListTeachers(ctx context.Context, tenantID string) ([]Teacher, error) {
	rows, err := s.db.Query(ctx, `
        SELECT id::text, nip, nuptk, full_name, status, created_at
        FROM teachers
        WHERE tenant_id = $1::uuid AND deleted_at IS NULL
        ORDER BY full_name`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("list teachers: %w", err)
	}
	defer rows.Close()

	teachers := []Teacher{}
	for rows.Next() {
		var teacher Teacher
		if err := rows.Scan(&teacher.ID, &teacher.NIP, &teacher.NUPTK, &teacher.FullName, &teacher.Status, &teacher.Created); err != nil {
			return nil, fmt.Errorf("scan teacher: %w", err)
		}
		teachers = append(teachers, teacher)
	}
	return teachers, rows.Err()
}

type CreateGuardianInput struct {
	FullName  string
	Phone     string
	Relation  string
	IsPrimary bool
}

func (s *Service) LinkGuardian(ctx context.Context, tenantID, studentID string, input CreateGuardianInput) (*Guardian, error) {
	input.FullName = strings.TrimSpace(input.FullName)
	if input.FullName == "" {
		return nil, fmt.Errorf("full_name is required")
	}
	if input.Relation == "" {
		input.Relation = "wali"
	}

	// Ensure the student exists before creating a guardian record.
	if _, err := s.GetStudent(ctx, tenantID, studentID); err != nil {
		return nil, err
	}

	var guardianID string
	err := s.db.QueryRow(ctx, `
        INSERT INTO guardians (tenant_id, full_name, phone)
        VALUES ($1::uuid, $2, NULLIF($3, ''))
        RETURNING id::text`,
		tenantID, input.FullName, input.Phone).Scan(&guardianID)
	if err != nil {
		return nil, fmt.Errorf("create guardian: %w", err)
	}

	if _, err := s.db.Exec(ctx, `
        INSERT INTO student_guardians (tenant_id, student_id, guardian_id, relation, is_primary)
        VALUES ($1::uuid, $2::uuid, $3::uuid, $4, $5)`,
		tenantID, studentID, guardianID, input.Relation, input.IsPrimary); err != nil {
		return nil, fmt.Errorf("link guardian: %w", err)
	}

	phone := strings.TrimSpace(input.Phone)
	if phone == "" {
		phone = ""
	}
	var phonePtr *string
	if phone != "" {
		phonePtr = &phone
	}

	return &Guardian{
		ID:       guardianID,
		FullName: input.FullName,
		Phone:    phonePtr,
		Relation: input.Relation,
		Primary:  input.IsPrimary,
	}, nil
}

func (s *Service) ListStudentGuardians(ctx context.Context, tenantID, studentID string) ([]Guardian, error) {
	rows, err := s.db.Query(ctx, `
        SELECT g.id::text, g.full_name, g.phone, sg.relation, sg.is_primary
        FROM student_guardians sg
        JOIN guardians g ON g.id = sg.guardian_id AND g.tenant_id = sg.tenant_id
        WHERE sg.tenant_id = $1::uuid AND sg.student_id = $2::uuid
        ORDER BY sg.is_primary DESC, g.full_name`, tenantID, studentID)
	if err != nil {
		return nil, fmt.Errorf("list guardians: %w", err)
	}
	defer rows.Close()

	guardians := []Guardian{}
	for rows.Next() {
		var guardian Guardian
		if err := rows.Scan(&guardian.ID, &guardian.FullName, &guardian.Phone, &guardian.Relation, &guardian.Primary); err != nil {
			return nil, fmt.Errorf("scan guardian: %w", err)
		}
		guardians = append(guardians, guardian)
	}
	return guardians, rows.Err()
}

// LinkUser associates a login account with a student so siswa-role endpoints
// (LMS submissions, CBT) can resolve the student behind the token.
func (s *Service) LinkUser(ctx context.Context, tenantID, studentID, userID string) error {
	if userID == "" {
		return fmt.Errorf("user_id is required")
	}
	tag, err := s.db.Exec(ctx, `
        UPDATE students SET user_id = $3::uuid, updated_at = now()
        WHERE tenant_id = $1::uuid AND id = $2::uuid AND deleted_at IS NULL
          AND EXISTS (SELECT 1 FROM users u WHERE u.tenant_id = $1::uuid AND u.id = $3::uuid)`,
		tenantID, studentID, userID)
	if err != nil {
		return fmt.Errorf("link user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("student or user not found")
	}
	return nil
}

func isUniqueViolation(err error) bool {
	var pgErr interface{ SQLState() string }
	if errors.As(err, &pgErr) {
		return pgErr.SQLState() == "23505"
	}
	return false
}
