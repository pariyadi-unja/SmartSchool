package identity

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/smartschool-id/smartschool/backend/internal/platform/auth"
)

const maxListLimit = 100

type CreateUserInput struct {
	Username    string
	Email       *string
	DisplayName string
	Password    string
	Roles       []string
}

type ListUsersResult struct {
	Items []User `json:"items"`
	Total int64  `json:"total"`
}

var allowedStatuses = map[string]bool{"active": true, "inactive": true, "locked": true}

// Role lists a role available for assignment.
type Role struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

func (s *Service) ListRoles(ctx context.Context, tenantID string) ([]Role, error) {
	rows, err := s.db.Query(ctx, `
        SELECT code, name FROM roles
        WHERE tenant_id = $1::uuid ORDER BY name`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("list roles: %w", err)
	}
	defer rows.Close()

	roles := []Role{}
	for rows.Next() {
		var role Role
		if err := rows.Scan(&role.Code, &role.Name); err != nil {
			return nil, fmt.Errorf("scan role: %w", err)
		}
		roles = append(roles, role)
	}
	return roles, rows.Err()
}

// SetUserRoles replaces the user's role assignments with the given codes.
func (s *Service) SetUserRoles(ctx context.Context, tenantID, userID, actorID string, roleCodes []string) error {
	if len(roleCodes) == 0 {
		return fmt.Errorf("at least one role is required")
	}

	// Guard: superadmin tidak boleh melepas peran superadmin-nya sendiri.
	if userID == actorID {
		var isSuperadmin bool
		err := s.db.QueryRow(ctx, `
            SELECT EXISTS (
                SELECT 1 FROM user_roles ur
                JOIN roles r ON r.id = ur.role_id AND r.tenant_id = ur.tenant_id
                WHERE ur.tenant_id = $1::uuid AND ur.user_id = $2::uuid AND r.code = 'superadmin'
            )`,
			tenantID, userID).Scan(&isSuperadmin)
		if err != nil {
			return fmt.Errorf("check superadmin: %w", err)
		}
		if isSuperadmin {
			still := false
			for _, code := range roleCodes {
				if code == "superadmin" {
					still = true
					break
				}
			}
			if !still {
				return fmt.Errorf("tidak dapat melepas peran superadmin dari akun sendiri")
			}
		}
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin set roles: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx,
		`DELETE FROM user_roles WHERE tenant_id = $1::uuid AND user_id = $2::uuid`,
		tenantID, userID); err != nil {
		return fmt.Errorf("clear roles: %w", err)
	}

	for _, code := range roleCodes {
		tag, err := tx.Exec(ctx, `
            INSERT INTO user_roles (tenant_id, user_id, role_id)
            SELECT $1::uuid, $2::uuid, id FROM roles
            WHERE tenant_id = $1::uuid AND code = $3`,
			tenantID, userID, code)
		if err != nil {
			return fmt.Errorf("assign role %q: %w", code, err)
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("role %q tidak dikenal", code)
		}
	}

	return tx.Commit(ctx)
}

func (s *Service) CreateUser(ctx context.Context, tenantID string, input CreateUserInput) (*User, error) {
	input.Username = strings.TrimSpace(input.Username)
	if input.Username == "" {
		return nil, fmt.Errorf("username is required")
	}
	if len(input.Password) < 8 {
		return nil, fmt.Errorf("password must be at least 8 characters")
	}
	if input.DisplayName == "" {
		return nil, fmt.Errorf("display name is required")
	}
	if len(input.Roles) == 0 {
		return nil, fmt.Errorf("at least one role is required")
	}

	hash, err := auth.HashPassword(input.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin create user: %w", err)
	}
	defer tx.Rollback(ctx)

	var userID string
	err = tx.QueryRow(ctx, `
        INSERT INTO users (tenant_id, username, email, password_hash, display_name)
        VALUES ($1::uuid, $2, $3, $4, $5)
        RETURNING id::text`,
		tenantID, input.Username, input.Email, hash, input.DisplayName).Scan(&userID)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, fmt.Errorf("username or email already exists")
		}
		return nil, fmt.Errorf("insert user: %w", err)
	}

	for _, role := range input.Roles {
		if _, err := tx.Exec(ctx, `
            INSERT INTO user_roles (tenant_id, user_id, role_id)
            SELECT $1::uuid, $2::uuid, id FROM roles
            WHERE tenant_id = $1::uuid AND code = $3`,
			tenantID, userID, role); err != nil {
			return nil, fmt.Errorf("assign role %q: %w", role, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit create user: %w", err)
	}

	user, err := s.GetUser(ctx, tenantID, userID)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *Service) GetUser(ctx context.Context, tenantID, userID string) (*User, error) {
	record, err := s.findUserByIdentifierOrID(ctx, tenantID, userID)
	if err != nil {
		return nil, err
	}
	return record.toPublic(), nil
}

func (s *Service) ListUsers(ctx context.Context, tenantID string, limit, offset int) (*ListUsersResult, error) {
	if limit <= 0 || limit > maxListLimit {
		limit = maxListLimit
	}
	if offset < 0 {
		offset = 0
	}

	rows, err := s.db.Query(ctx, `
        SELECT u.id::text, u.username, u.email, u.display_name, u.status, u.created_at,
               COALESCE(r.codes, '{}'),
               count(*) OVER () AS total
        FROM users u
        LEFT JOIN (
            SELECT ur.user_id, array_agg(ro.code) AS codes
            FROM user_roles ur JOIN roles ro ON ro.id = ur.role_id AND ro.tenant_id = ur.tenant_id
            GROUP BY ur.user_id
        ) r ON r.user_id = u.id
        WHERE u.tenant_id = $1::uuid AND u.deleted_at IS NULL
        ORDER BY u.created_at DESC
        LIMIT $2 OFFSET $3`,
		tenantID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	result := &ListUsersResult{Items: []User{}}
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Username, &user.Email, &user.DisplayName,
			&user.Status, &user.CreatedAt, &user.Roles, &result.Total); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		result.Items = append(result.Items, user)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}
	return result, nil
}

func (s *Service) ChangeUserStatus(ctx context.Context, tenantID, userID, status, actorID string) error {
	if !allowedStatuses[status] {
		return fmt.Errorf("status must be one of active, inactive, locked")
	}
	if userID == actorID && status != "active" {
		return fmt.Errorf("cannot deactivate own account")
	}

	tag, err := s.db.Exec(ctx,
		`UPDATE users SET status = $3, updated_at = now()
         WHERE id = $1::uuid AND tenant_id = $2::uuid AND deleted_at IS NULL`,
		userID, tenantID, status)
	if err != nil {
		return fmt.Errorf("update user status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("user not found")
	}

	if status != "active" {
		if _, err := s.db.Exec(ctx,
			`UPDATE refresh_tokens SET revoked_at = now()
             WHERE tenant_id = $1::uuid AND user_id = $2::uuid AND revoked_at IS NULL`,
			tenantID, userID); err != nil {
			return fmt.Errorf("revoke sessions: %w", err)
		}
	}
	return nil
}

func (s *Service) ResetUserPassword(ctx context.Context, tenantID, userID, newPassword string) error {
	if len(newPassword) < 8 {
		return fmt.Errorf("new password must be at least 8 characters")
	}

	hash, err := auth.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin password reset: %w", err)
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx,
		`UPDATE users SET password_hash = $3, updated_at = now()
         WHERE id = $1::uuid AND tenant_id = $2::uuid AND deleted_at IS NULL`,
		userID, tenantID, hash)
	if err != nil {
		return fmt.Errorf("update password: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("user not found")
	}

	if _, err := tx.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = now()
         WHERE tenant_id = $1::uuid AND user_id = $2::uuid AND revoked_at IS NULL`,
		tenantID, userID); err != nil {
		return fmt.Errorf("revoke sessions: %w", err)
	}

	return tx.Commit(ctx)
}

func (s *Service) findUserByIdentifierOrID(ctx context.Context, tenantID, idOrUsername string) (*userRecord, error) {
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
          AND u.id::text = $2
        LIMIT 1`,
		tenantID, idOrUsername)

	var record userRecord
	if err := record.scan(row); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("find user by id: %w", err)
	}
	return &record, nil
}

func isUniqueViolation(err error) bool {
	var pgErr interface{ SQLState() string }
	if errors.As(err, &pgErr) {
		return pgErr.SQLState() == "23505"
	}
	return false
}
