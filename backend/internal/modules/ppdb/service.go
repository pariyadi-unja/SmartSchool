package ppdb

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"github.com/smartschool-id/smartschool/backend/internal/platform/auth"
)

var ErrNotFound = errors.New("not found")

type Tenant struct {
	ID   string
	Slug string
	Name string
}

func (s *Service) DefaultTenant(ctx context.Context, slug string) (Tenant, error) {
	var tenant Tenant
	err := s.db.QueryRow(ctx,
		`SELECT id::text, slug, name FROM tenants WHERE slug = $1`, slug).
		Scan(&tenant.ID, &tenant.Slug, &tenant.Name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Tenant{}, fmt.Errorf("tenant %q not found", slug)
		}
		return Tenant{}, fmt.Errorf("load tenant: %w", err)
	}
	return tenant, nil
}

type Service struct {
	db     *pgxpool.Pool
	issuer *auth.TokenIssuer
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

type Registrant struct {
	ID                 string `json:"id"`
	RegistrationNumber string `json:"registration_number"`
	FullName           string `json:"full_name"`
	NISN               *string `json:"nisn"`
	BirthDate          *string `json:"birth_date"`
	Gender             *string `json:"gender"`
	PreviousSchool     *string `json:"previous_school"`
	ParentName         string `json:"parent_name"`
	Phone              string `json:"phone"`
	Address            *string `json:"address"`
	TargetGrade        int    `json:"target_grade"`
	Status             string `json:"status"`
	CreatedAt          string `json:"created_at"`
}

type RegisterInput struct {
	FullName       string
	NISN           string
	BirthDate      string
	Gender         string
	PreviousSchool string
	ParentName     string
	Phone          string
	Address        string
	TargetGrade    int
}

func (s *Service) Register(ctx context.Context, tenantID string, input RegisterInput) (*Registrant, error) {
	if input.FullName == "" || input.ParentName == "" || input.Phone == "" {
		return nil, fmt.Errorf("full_name, parent_name, and phone are required")
	}
	if input.Gender != "" && input.Gender != "L" && input.Gender != "P" {
		return nil, fmt.Errorf("gender must be L or P")
	}
	if input.TargetGrade <= 0 {
		input.TargetGrade = 7
	}

	year := time.Now().Format("2006")
	registrant := &Registrant{
		FullName: input.FullName, ParentName: input.ParentName, Phone: input.Phone,
		TargetGrade: input.TargetGrade, Status: "baru",
	}
	err := s.db.QueryRow(ctx, `
        INSERT INTO ppdb_registrants
            (tenant_id, registration_number, full_name, nisn, birth_date, gender, previous_school, parent_name, phone, address, target_grade)
        VALUES (
            $1::uuid,
            'PPDB-' || $2 || '-' || lpad((SELECT count(*) + 1 FROM ppdb_registrants WHERE tenant_id = $1::uuid)::text, 6, '0'),
            $3, NULLIF($4, ''), NULLIF($5, '')::date, NULLIF($6, ''), NULLIF($7, ''), $8, $9, NULLIF($10, ''), $11)
        RETURNING id::text, registration_number, nisn, birth_date::text, gender, previous_school, address, to_char(created_at, 'YYYY-MM-DD HH24:MI')`,
		tenantID, year, input.FullName, input.NISN, input.BirthDate, input.Gender,
		input.PreviousSchool, input.ParentName, input.Phone, input.Address, input.TargetGrade).
		Scan(&registrant.ID, &registrant.RegistrationNumber, &registrant.NISN,
			&registrant.BirthDate, &registrant.Gender, &registrant.PreviousSchool,
			&registrant.Address, &registrant.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, fmt.Errorf("NISN sudah terdaftar")
		}
		return nil, fmt.Errorf("register: %w", err)
	}
	return registrant, nil
}

// CheckStatus allows a registrant to look up their own application using
// registration number + phone (no login needed).
func (s *Service) CheckStatus(ctx context.Context, tenantID, registrationNumber, phone string) (*Registrant, error) {
	row := s.db.QueryRow(ctx, `
        SELECT id::text, registration_number, full_name, nisn, birth_date::text, gender,
               previous_school, parent_name, phone, address, target_grade, status,
               to_char(created_at, 'YYYY-MM-DD HH24:MI')
        FROM ppdb_registrants
        WHERE tenant_id = $1::uuid AND registration_number = $2 AND phone = $3`,
		tenantID, registrationNumber, phone)

	registrant := &Registrant{}
	if err := scanRegistrant(row, registrant); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("nomor registrasi / telepon tidak cocok")
		}
		return nil, fmt.Errorf("check status: %w", err)
	}
	return registrant, nil
}

func (s *Service) List(ctx context.Context, tenantID, status string) ([]Registrant, error) {
	condition := " WHERE tenant_id = $1::uuid"
	args := []any{tenantID}
	if status != "" {
		condition += " AND status = $2"
		args = append(args, status)
	}
	rows, err := s.db.Query(ctx, `
        SELECT id::text, registration_number, full_name, nisn, birth_date::text, gender,
               previous_school, parent_name, phone, address, target_grade, status,
               to_char(created_at, 'YYYY-MM-DD HH24:MI')
        FROM ppdb_registrants`+condition+`
        ORDER BY created_at DESC`, args...)
	if err != nil {
		return nil, fmt.Errorf("list registrants: %w", err)
	}
	defer rows.Close()

	items := []Registrant{}
	for rows.Next() {
		registrant := &Registrant{}
		if err := scanRegistrant(rows, registrant); err != nil {
			return nil, fmt.Errorf("scan registrant: %w", err)
		}
		items = append(items, *registrant)
	}
	return items, rows.Err()
}

var allowedStatuses = map[string]bool{
	"baru": true, "diverifikasi": true, "lulus": true,
	"tidak_lulus": true, "daftar_ulang": true,
}

func (s *Service) SetStatus(ctx context.Context, tenantID, registrantID, status string) error {
	if !allowedStatuses[status] {
		return fmt.Errorf("invalid status")
	}
	tag, err := s.db.Exec(ctx,
		`UPDATE ppdb_registrants SET status = $3, updated_at = now()
         WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, registrantID, status)
	if err != nil {
		return fmt.Errorf("set status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// OnboardDaftarUlang creates the student + login account for an accepted
// registrant and marks them daftar_ulang. Password is the phone number by
// default (must be changed at first login).
func (s *Service) OnboardDaftarUlang(ctx context.Context, tenantID, registrantID, operatorUserID string) (*Registrant, error) {
	registrant, err := s.getByID(ctx, tenantID, registrantID)
	if err != nil {
		return nil, err
	}
	if registrant.Status != "lulus" {
		return nil, fmt.Errorf("hanya pendaftar berstatus lulus yang dapat didaftarkan ulang")
	}

	passwordHash, err := auth.HashPassword(registrant.Phone)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	_ = bcrypt.CompareHashAndPassword // keep bcrypt linked for future resets

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin onboarding: %w", err)
	}
	defer tx.Rollback(ctx)

	// Login account: username = registration number.
	var userID string
	err = tx.QueryRow(ctx, `
        INSERT INTO users (tenant_id, username, email, password_hash, display_name)
        VALUES ($1::uuid, $2, $3, $4, $5)
        ON CONFLICT (tenant_id, username) DO UPDATE SET updated_at = now()
        RETURNING id::text`,
		tenantID, registrant.RegistrationNumber, registrant.Phone, passwordHash, registrant.FullName).
		Scan(&userID)
	if err != nil {
		return nil, fmt.Errorf("create account: %w", err)
	}
	if _, err := tx.Exec(ctx, `
        INSERT INTO user_roles (tenant_id, user_id, role_id)
        SELECT $1::uuid, $2::uuid, id FROM roles WHERE tenant_id = $1::uuid AND code = 'siswa'
        ON CONFLICT (tenant_id, user_id, role_id) DO NOTHING`,
		tenantID, userID); err != nil {
		return nil, fmt.Errorf("assign siswa role: %w", err)
	}

	// Student record linked to the account.
	nis := registrant.RegistrationNumber
	var studentID string
	err = tx.QueryRow(ctx, `
        INSERT INTO students (tenant_id, user_id, nis, full_name, gender, birth_date)
        VALUES ($1::uuid, $2::uuid, $3, $4, $5, NULLIF($6, '')::date)
        ON CONFLICT (tenant_id, nis) DO UPDATE SET user_id = EXCLUDED.user_id, updated_at = now()
        RETURNING id::text`,
		tenantID, userID, nis, registrant.FullName, registrant.Gender, deref(registrant.BirthDate)).
		Scan(&studentID)
	if err != nil {
		return nil, fmt.Errorf("create student: %w", err)
	}

	if _, err := tx.Exec(ctx,
		`UPDATE ppdb_registrants SET status = 'daftar_ulang', updated_at = now()
         WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, registrantID); err != nil {
		return nil, fmt.Errorf("mark daftar ulang: %w", err)
	}

	if _, err := tx.Exec(ctx, `
        INSERT INTO student_guardians (tenant_id, student_id, guardian_id, relation, is_primary)
        SELECT $1::uuid, $2::uuid, g.id, 'wali', true
        FROM (VALUES (NULLIF($3, '')::uuid)) AS v(guardian_id)
        LEFT JOIN guardians g ON g.tenant_id = $1::uuid AND g.user_id = v.guardian_id
        WHERE v.guardian_id IS NOT NULL AND g.id IS NOT NULL`,
		tenantID, studentID, userID); err != nil {
		return nil, fmt.Errorf("link guardian: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit onboarding: %w", err)
	}

	_ = operatorUserID
	return s.getByID(ctx, tenantID, registrantID)
}

func (s *Service) getByID(ctx context.Context, tenantID, registrantID string) (*Registrant, error) {
	row := s.db.QueryRow(ctx, `
        SELECT id::text, registration_number, full_name, nisn, birth_date::text, gender,
               previous_school, parent_name, phone, address, target_grade, status,
               to_char(created_at, 'YYYY-MM-DD HH24:MI')
        FROM ppdb_registrants
        WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, registrantID)
	registrant := &Registrant{}
	if err := scanRegistrant(row, registrant); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("load registrant: %w", err)
	}
	return registrant, nil
}

type rowScanner interface{ Scan(dest ...any) error }

func scanRegistrant(row rowScanner, registrant *Registrant) error {
	return row.Scan(&registrant.ID, &registrant.RegistrationNumber, &registrant.FullName,
		&registrant.NISN, &registrant.BirthDate, &registrant.Gender, &registrant.PreviousSchool,
		&registrant.ParentName, &registrant.Phone, &registrant.Address,
		&registrant.TargetGrade, &registrant.Status, &registrant.CreatedAt)
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func isUniqueViolation(err error) bool {
	var pgErr interface{ SQLState() string }
	if errors.As(err, &pgErr) {
		return pgErr.SQLState() == "23505"
	}
	return false
}
