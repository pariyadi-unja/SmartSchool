package audit

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	db     *pgxpool.Pool
	logger *slog.Logger
}

type Entry struct {
	TenantID    string
	ActorUserID *string
	Action      string
	EntityType  string
	EntityID    *string
	RequestID   string
	IPAddress   *string
	Changes     map[string]any
}

func NewService(db *pgxpool.Pool, logger *slog.Logger) *Service {
	return &Service{db: db, logger: logger}
}

// Record writes an append-only audit event. Audit failures are logged but must
// not abort the business operation they observe.
func (s *Service) Record(ctx context.Context, entry Entry) {
	changes := entry.Changes
	if changes == nil {
		changes = map[string]any{}
	}

	const query = `INSERT INTO audit_events
        (tenant_id, actor_user_id, action, entity_type, entity_id, request_id, ip_address, changes)
        VALUES ($1::uuid, $2::uuid, $3, $4, $5::uuid, $6, $7::inet, $8::jsonb)`

	if _, err := s.db.Exec(ctx, query,
		entry.TenantID, entry.ActorUserID, entry.Action, entry.EntityType,
		entry.EntityID, entry.RequestID, entry.IPAddress, changes,
	); err != nil {
		s.logger.Error("write audit event",
			"action", entry.Action,
			"entity_type", entry.EntityType,
			"error", err,
		)
	}
}

// MapString builds a simple change map for audit payloads.
func MapString(pairs ...string) map[string]any {
	changes := make(map[string]any, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		changes[pairs[i]] = pairs[i+1]
	}
	return changes
}

type ListEntry struct {
	ID         string `json:"id"`
	Action     string `json:"action"`
	EntityType string `json:"entity_type"`
	EntityID   string `json:"entity_id"`
	Actor      string `json:"actor"`
	RequestID  string `json:"request_id"`
	IPAddress  string `json:"ip_address"`
	Changes    string `json:"changes"`
	OccurredAt string `json:"occurred_at"`
}

type ListResult struct {
	Items []ListEntry `json:"items"`
	Total int64       `json:"total"`
}

// List returns recent audit events, optionally filtered by action/entity type.
func (s *Service) List(ctx context.Context, tenantID, action, entityType string, limit, offset int) (*ListResult, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	condition := ""
	args := []any{tenantID, limit, offset}
	if action != "" {
		condition += " AND e.action = $4"
		args = append(args, action)
	}
	if entityType != "" {
		args = append(args, entityType)
		condition += fmt.Sprintf(" AND e.entity_type = $%d", len(args))
	}

	rows, err := s.db.Query(ctx, `
        SELECT e.id::text, e.action, e.entity_type, COALESCE(e.entity_id::text, ''),
               COALESCE(u.display_name, ''), COALESCE(e.request_id, ''),
               COALESCE(e.ip_address::text, ''), e.changes::text,
               to_char(e.occurred_at, 'YYYY-MM-DD HH24:MI:SS'),
               count(*) OVER () AS total
        FROM audit_events e
        LEFT JOIN users u ON u.id = e.actor_user_id AND u.tenant_id = e.tenant_id
        WHERE e.tenant_id = $1::uuid`+condition+`
        ORDER BY e.occurred_at DESC
        LIMIT $2 OFFSET $3`, args...)
	if err != nil {
		return nil, fmt.Errorf("list audit: %w", err)
	}
	defer rows.Close()

	result := &ListResult{Items: []ListEntry{}}
	for rows.Next() {
		var entry ListEntry
		if err := rows.Scan(&entry.ID, &entry.Action, &entry.EntityType, &entry.EntityID,
			&entry.Actor, &entry.RequestID, &entry.IPAddress, &entry.Changes,
			&entry.OccurredAt, &result.Total); err != nil {
			return nil, fmt.Errorf("scan audit entry: %w", err)
		}
		result.Items = append(result.Items, entry)
	}
	return result, rows.Err()
}
