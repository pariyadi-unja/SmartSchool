package school

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("school profile not found")

type Service struct {
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

type Profile struct {
	TenantID          string   `json:"-"`
	Name              string   `json:"name"`
	NPSN              *string  `json:"npsn"`
	Address           *string  `json:"address"`
	Latitude          *float64 `json:"latitude"`
	Longitude         *float64 `json:"longitude"`
	AttendanceRadiusM int      `json:"attendance_radius_m"`
	EffectiveDays     int      `json:"effective_days"`
}

type UpdateProfileInput struct {
	Name              string
	NPSN              string
	Address           string
	Latitude          *float64
	Longitude         *float64
	AttendanceRadiusM int
	EffectiveDays     int
}

func (s *Service) GetProfile(ctx context.Context, tenantID string) (*Profile, error) {
	row := s.db.QueryRow(ctx, `
        SELECT t.name, p.npsn, p.address, p.latitude, p.longitude,
               COALESCE(p.attendance_radius_m, 100), COALESCE(p.effective_days, 31)
        FROM tenants t
        LEFT JOIN school_profiles p ON p.tenant_id = t.id
        WHERE t.id = $1::uuid`, tenantID)

	profile := &Profile{TenantID: tenantID}
	var npsn, address *string
	var lat, lng *float64
	if err := row.Scan(&profile.Name, &npsn, &address, &lat, &lng, &profile.AttendanceRadiusM, &profile.EffectiveDays); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("load school profile: %w", err)
	}
	profile.NPSN, profile.Address, profile.Latitude, profile.Longitude = npsn, address, lat, lng
	return profile, nil
}

// AttendanceFence returns the configured center and radius for geo-fencing.
func (s *Service) AttendanceFence(ctx context.Context, tenantID string) (lat, lng, radiusM float64, err error) {
	profile, err := s.GetProfile(ctx, tenantID)
	if err != nil {
		return 0, 0, 0, err
	}
	if profile.Latitude == nil || profile.Longitude == nil {
		return 0, 0, 0, fmt.Errorf("school location is not configured; ask the operator to set it")
	}
	return *profile.Latitude, *profile.Longitude, float64(profile.AttendanceRadiusM), nil
}

func (s *Service) UpdateProfile(ctx context.Context, tenantID string, input UpdateProfileInput) (*Profile, error) {
	if input.Name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if input.AttendanceRadiusM <= 0 {
		input.AttendanceRadiusM = 100
	}
	if input.EffectiveDays <= 0 || input.EffectiveDays > 127 {
		input.EffectiveDays = 31
	}

	hasCoords := input.Latitude != nil && input.Longitude != nil
	if (input.Latitude != nil) != (input.Longitude != nil) {
		return nil, fmt.Errorf("latitude and longitude must be set together")
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin profile update: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx,
		`UPDATE tenants SET name = $2, updated_at = now() WHERE id = $1::uuid`,
		tenantID, input.Name); err != nil {
		return nil, fmt.Errorf("update tenant name: %w", err)
	}

	if _, err := tx.Exec(ctx, `
        INSERT INTO school_profiles (tenant_id, npsn, address, latitude, longitude, attendance_radius_m, effective_days)
        VALUES ($1::uuid, NULLIF($2, ''), NULLIF($3, ''),
                CASE WHEN $6 THEN $4::double precision END,
                CASE WHEN $6 THEN $5::double precision END,
                $7, $8)
        ON CONFLICT (tenant_id) DO UPDATE SET
            npsn = EXCLUDED.npsn,
            address = EXCLUDED.address,
            latitude = COALESCE(EXCLUDED.latitude, school_profiles.latitude),
            longitude = COALESCE(EXCLUDED.longitude, school_profiles.longitude),
            attendance_radius_m = EXCLUDED.attendance_radius_m,
            effective_days = EXCLUDED.effective_days,
            updated_at = now()`,
		tenantID, input.NPSN, input.Address, input.Latitude, input.Longitude,
		hasCoords, input.AttendanceRadiusM, input.EffectiveDays); err != nil {
		return nil, fmt.Errorf("update school profile: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit profile update: %w", err)
	}
	return s.GetProfile(ctx, tenantID)
}

// EffectiveDays returns the weekday bitmask for effective school days
// (Senin=1 .. Minggu=64). Implements the academic.SchoolConfig interface.
func (s *Service) EffectiveDays(ctx context.Context, tenantID string) (int, error) {
	profile, err := s.GetProfile(ctx, tenantID)
	if err != nil {
		return 31, err
	}
	if profile.EffectiveDays <= 0 {
		return 31, nil
	}
	return profile.EffectiveDays, nil
}
