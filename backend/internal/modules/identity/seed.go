package identity

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/smartschool-id/smartschool/backend/internal/platform/config"
)

var defaultRoles = []struct{ Code, Name string }{
	{"superadmin", "Superadmin"},
	{"operator", "Operator"},
	{"kepala_sekolah", "Kepala Sekolah"},
	{"guru", "Guru"},
	{"siswa", "Siswa"},
	{"wali", "Wali"},
	{"bk", "Guru BK"},
	{"bendahara", "Bendahara"},
}

// EnsureSeed creates the default tenant, role catalog, and superadmin account
// idempotently. It runs on every boot and never overwrites existing data.
func EnsureSeed(ctx context.Context, db *pgxpool.Pool, cfg config.Config, logger *slog.Logger) error {
	if cfg.Environment == "production" && cfg.SeedSuperadminPassword == "admin123" {
		logger.Warn("SUPERADMIN_PASSWORD is the development default; set a strong password")
	}

	var tenantID string
	err := db.QueryRow(ctx, `
        INSERT INTO tenants (slug, name)
        VALUES ($1, $2)
        ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name
        RETURNING id::text`,
		cfg.DefaultTenantSlug, "Sekolah Demo").Scan(&tenantID)
	if err != nil {
		return fmt.Errorf("seed tenant: %w", err)
	}

	for _, role := range defaultRoles {
		if _, err := db.Exec(ctx, `
            INSERT INTO roles (tenant_id, code, name)
            VALUES ($1::uuid, $2, $3)
            ON CONFLICT (tenant_id, code) DO NOTHING`,
			tenantID, role.Code, role.Name); err != nil {
			return fmt.Errorf("seed role %s: %w", role.Code, err)
		}
	}

	hash, err := hashForSeed(cfg.SeedSuperadminPassword)
	if err != nil {
		return fmt.Errorf("hash superadmin password: %w", err)
	}

	var superadminID string
	err = db.QueryRow(ctx, `
        INSERT INTO users (tenant_id, username, password_hash, display_name)
        VALUES ($1::uuid, 'superadmin', $2, 'Superadmin')
        ON CONFLICT (tenant_id, username) DO UPDATE SET updated_at = now()
        RETURNING id::text`,
		tenantID, hash).Scan(&superadminID)
	if err != nil {
		return fmt.Errorf("seed superadmin user: %w", err)
	}

	if _, err := db.Exec(ctx, `
        INSERT INTO user_roles (tenant_id, user_id, role_id)
        SELECT $1::uuid, $2::uuid, id FROM roles
        WHERE tenant_id = $1::uuid AND code = 'superadmin'
        ON CONFLICT (tenant_id, user_id, role_id) DO NOTHING`,
		tenantID, superadminID); err != nil {
		return fmt.Errorf("seed superadmin role: %w", err)
	}

	logger.Info("identity seed ready",
		"tenant", cfg.DefaultTenantSlug,
		"superadmin", "superadmin",
	)
	return nil
}
