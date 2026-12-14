package audit

import (
	"context"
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
