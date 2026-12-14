package identity

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/smartschool-id/smartschool/backend/internal/platform/auth"
)

const (
	accessTTL          = 15 * time.Minute
	refreshTTL         = 7 * 24 * time.Hour
	maxLoginFailures   = 5
	loginFailureWindow = 15 * time.Minute
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrTooManyAttempts    = errors.New("too many login attempts")
	ErrTokenExpired       = errors.New("refresh token expired or revoked")
	ErrWrongPassword      = errors.New("old password is incorrect")
)

type Service struct {
	db     *pgxpool.Pool
	redis  *redis.Client
	issuer *auth.TokenIssuer
}

func NewService(db *pgxpool.Pool, redisClient *redis.Client, issuer *auth.TokenIssuer) *Service {
	return &Service{db: db, redis: redisClient, issuer: issuer}
}

type Tenant struct {
	ID   string
	Slug string
	Name string
}

func (s *Service) DefaultTenant(ctx context.Context, slug string) (Tenant, error) {
	row := s.db.QueryRow(ctx,
		`SELECT id::text, slug, name FROM tenants WHERE slug = $1`, slug)

	var tenant Tenant
	if err := row.Scan(&tenant.ID, &tenant.Slug, &tenant.Name); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Tenant{}, fmt.Errorf("tenant %q not found", slug)
		}
		return Tenant{}, fmt.Errorf("load tenant: %w", err)
	}
	return tenant, nil
}

type User struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"-"`
	Username    string    `json:"username"`
	Email       *string   `json:"email"`
	DisplayName string    `json:"display_name"`
	Status      string    `json:"status"`
	Roles       []string  `json:"roles"`
	CreatedAt   time.Time `json:"created_at"`
}

type Session struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
}

func (s *Service) Login(ctx context.Context, tenantSlug, identifier, password, ip string) (*Session, *User, error) {
	tenant, err := s.DefaultTenant(ctx, tenantSlug)
	if err != nil {
		// Do not reveal whether the tenant exists; treat as bad credentials.
		return nil, nil, ErrInvalidCredentials
	}

	failKey := fmt.Sprintf("login:fail:%s:%s", tenant.ID, identifier)
	ipKey := fmt.Sprintf("login:fail:%s:ip:%s", tenant.ID, ip)

	if blocked(s.redis.Get(ctx, failKey)) || blocked(s.redis.Get(ctx, ipKey)) {
		return nil, nil, ErrTooManyAttempts
	}

	user, err := s.findUserByIdentifier(ctx, tenant.ID, identifier)
	if err != nil {
		s.bumpLoginFailure(ctx, failKey, ipKey)
		return nil, nil, ErrInvalidCredentials
	}
	if user.Status != "active" {
		// Same generic error so attackers cannot distinguish account status.
		return nil, nil, ErrInvalidCredentials
	}

	ok, err := auth.VerifyPassword(password, user.passwordHash)
	if err != nil || !ok {
		s.bumpLoginFailure(ctx, failKey, ipKey)
		return nil, nil, ErrInvalidCredentials
	}

	s.redis.Del(ctx, failKey, ipKey)

	session, err := s.issueSession(ctx, tenant.ID, user.ID, user.Roles)
	if err != nil {
		return nil, nil, err
	}

	_, _ = s.db.Exec(ctx,
		`UPDATE users SET last_login_at = now() WHERE id = $1::uuid AND tenant_id = $2::uuid`,
		user.ID, tenant.ID)

	return session, user.toPublic(), nil
}

func (s *Service) Refresh(ctx context.Context, tenantSlug, rawToken string) (*Session, *User, error) {
	tenant, err := s.DefaultTenant(ctx, tenantSlug)
	if err != nil {
		return nil, nil, ErrInvalidCredentials
	}

	row := s.db.QueryRow(ctx, `
        SELECT u.id::text, u.status, u.display_name, u.username,
               COALESCE(r.codes, '{}')
        FROM refresh_tokens t
        JOIN users u ON u.id = t.user_id AND u.tenant_id = t.tenant_id
        LEFT JOIN (
            SELECT ur.user_id, array_agg(ro.code) AS codes
            FROM user_roles ur JOIN roles ro ON ro.id = ur.role_id AND ro.tenant_id = ur.tenant_id
            GROUP BY ur.user_id
        ) r ON r.user_id = u.id
        WHERE t.tenant_id = $1::uuid AND t.token_hash = $2`,
		tenant.ID, auth.TokenHash(rawToken))

	var userID, status, displayName, username string
	var roles []string
	if err := row.Scan(&userID, &status, &displayName, &username, &roles); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil, ErrInvalidCredentials
		}
		return nil, nil, fmt.Errorf("load refresh token: %w", err)
	}
	if status != "active" {
		return nil, nil, ErrInvalidCredentials
	}

	tag, err := s.db.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = now()
         WHERE tenant_id = $1::uuid AND token_hash = $2 AND revoked_at IS NULL`,
		tenant.ID, auth.TokenHash(rawToken))
	if err != nil {
		return nil, nil, fmt.Errorf("revoke refresh token: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil, nil, ErrTokenExpired
	}

	user := &User{
		ID:          userID,
		TenantID:    tenant.ID,
		Username:    username,
		DisplayName: displayName,
		Status:      status,
		Roles:       roles,
	}

	session, err := s.issueSession(ctx, tenant.ID, userID, roles)
	if err != nil {
		return nil, nil, err
	}
	return session, user, nil
}

func (s *Service) Logout(ctx context.Context, tenantID, userID, rawToken string) error {
	if rawToken != "" {
		_, err := s.db.Exec(ctx,
			`UPDATE refresh_tokens SET revoked_at = now()
             WHERE tenant_id = $1::uuid AND user_id = $2::uuid AND token_hash = $3 AND revoked_at IS NULL`,
			tenantID, userID, auth.TokenHash(rawToken))
		return err
	}
	_, err := s.db.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = now()
         WHERE tenant_id = $1::uuid AND user_id = $2::uuid AND revoked_at IS NULL`,
		tenantID, userID)
	return err
}

func (s *Service) ChangePassword(ctx context.Context, tenantID, userID, oldPassword, newPassword string) error {
	if len(newPassword) < 8 {
		return fmt.Errorf("new password must be at least 8 characters")
	}

	var currentHash string
	err := s.db.QueryRow(ctx,
		`SELECT password_hash FROM users WHERE id = $1::uuid AND tenant_id = $2::uuid AND deleted_at IS NULL`,
		userID, tenantID).Scan(&currentHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInvalidCredentials
		}
		return fmt.Errorf("load user password: %w", err)
	}

	ok, err := auth.VerifyPassword(oldPassword, currentHash)
	if err != nil || !ok {
		return ErrWrongPassword
	}

	newHash, err := auth.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("hash new password: %w", err)
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin password change: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx,
		`UPDATE users SET password_hash = $3, updated_at = now()
         WHERE id = $1::uuid AND tenant_id = $2::uuid`,
		userID, tenantID, newHash); err != nil {
		return fmt.Errorf("update password: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = now()
         WHERE tenant_id = $1::uuid AND user_id = $2::uuid AND revoked_at IS NULL`,
		tenantID, userID); err != nil {
		return fmt.Errorf("revoke sessions: %w", err)
	}

	return tx.Commit(ctx)
}

func (s *Service) issueSession(ctx context.Context, tenantID, userID string, roles []string) (*Session, error) {
	rawRefresh, tokenHash, err := auth.NewRefreshToken()
	if err != nil {
		return nil, err
	}

	expiresAt := time.Now().Add(refreshTTL)
	if _, err := s.db.Exec(ctx,
		`INSERT INTO refresh_tokens (tenant_id, user_id, token_hash, expires_at)
         VALUES ($1::uuid, $2::uuid, $3, $4)`,
		tenantID, userID, tokenHash, expiresAt); err != nil {
		return nil, fmt.Errorf("store refresh token: %w", err)
	}

	access, err := s.issuer.IssueAccess(userID, tenantID, roles, accessTTL)
	if err != nil {
		return nil, fmt.Errorf("issue access token: %w", err)
	}

	return &Session{AccessToken: access, RefreshToken: rawRefresh, ExpiresAt: expiresAt}, nil
}

func (s *Service) findUserByIdentifier(ctx context.Context, tenantID, identifier string) (*userRecord, error) {
	row := s.db.QueryRow(ctx, `
        SELECT u.id::text, u.tenant_id::text, u.username, u.email, u.display_name,
               u.status, u.password_hash,
               COALESCE(r.codes, '{}')
        FROM users u
        LEFT JOIN (
            SELECT ur.user_id, array_agg(ro.code) AS codes
            FROM user_roles ur JOIN roles ro ON ro.id = ur.role_id AND ro.tenant_id = ur.tenant_id
            GROUP BY ur.user_id
        ) r ON r.user_id = u.id
        WHERE u.tenant_id = $1::uuid
          AND u.deleted_at IS NULL
          AND (u.username = $2 OR lower(u.email) = lower($2))
        LIMIT 1`,
		tenantID, identifier)

	var record userRecord
	if err := record.scan(row); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInvalidCredentials
		}
		return nil, fmt.Errorf("find user: %w", err)
	}
	return &record, nil
}

func (s *Service) bumpLoginFailure(ctx context.Context, keys ...string) {
	for _, key := range keys {
		count, err := s.redis.Incr(ctx, key).Result()
		if err != nil {
			continue
		}
		if count == 1 {
			s.redis.Expire(ctx, key, loginFailureWindow)
		}
	}
}

func blocked(cmd *redis.StringCmd) bool {
	value, err := cmd.Int()
	return err == nil && value >= maxLoginFailures
}

type userRecord struct {
	ID           string
	TenantID     string
	Username     string
	Email        *string
	DisplayName  string
	Status       string
	passwordHash string
	Roles        []string
}

type rowScanner interface {
	Scan(dest ...any) error
}

func (r *userRecord) scan(row rowScanner) error {
	return row.Scan(&r.ID, &r.TenantID, &r.Username, &r.Email, &r.DisplayName,
		&r.Status, &r.passwordHash, &r.Roles)
}

func (r *userRecord) toPublic() *User {
	return &User{
		ID:          r.ID,
		TenantID:    r.TenantID,
		Username:    r.Username,
		Email:       r.Email,
		DisplayName: r.DisplayName,
		Status:      r.Status,
		Roles:       r.Roles,
	}
}
