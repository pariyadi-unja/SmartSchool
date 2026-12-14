package notifications

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

type Notification struct {
	ID        string  `json:"id"`
	Kind      string  `json:"kind"`
	EventDate string  `json:"event_date"`
	Title     string  `json:"title"`
	Body      string  `json:"body"`
	StudentID *string `json:"student_id"`
	Read      bool    `json:"read"`
	CreatedAt string  `json:"created_at"`
}

// NotifyAbsences writes one notification per guardian account of each absent
// student. Idempotent per (user, student, date) so re-running is safe. FCM
// push can hook into this outbox later; MVP delivers in-app.
func (s *Service) NotifyAbsences(ctx context.Context, tenantID string, studentIDs []string, date string) (int, error) {
	if len(studentIDs) == 0 {
		return 0, nil
	}

	tag, err := s.db.Exec(ctx, `
        INSERT INTO notifications (tenant_id, user_id, student_id, kind, event_date, title, body)
        SELECT g.tenant_id, g.user_id, sg.student_id, 'absence', $3::date,
               'Ananda tidak hadir',
               'Ananda tercatat tidak hadir (alpa) pada ' || $3 || '. Silakan hubungi wali kelas bila ada kekeliruan.'
        FROM student_guardians sg
        JOIN guardians g ON g.id = sg.guardian_id AND g.tenant_id = sg.tenant_id
        WHERE g.tenant_id = $1::uuid
          AND g.user_id IS NOT NULL
          AND sg.student_id = ANY($2::uuid[])
        ON CONFLICT (tenant_id, user_id, student_id, kind, event_date) DO NOTHING`,
		tenantID, studentIDs, date)
	if err != nil {
		return 0, fmt.Errorf("queue absence notifications: %w", err)
	}
	return int(tag.RowsAffected()), nil
}

func (s *Service) ListForUser(ctx context.Context, tenantID, userID string, limit int) ([]Notification, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := s.db.Query(ctx, `
        SELECT id::text, kind, event_date::text, title, body,
               COALESCE(student_id::text, ''), (read_at IS NOT NULL),
               to_char(created_at, 'YYYY-MM-DD HH24:MI')
        FROM notifications
        WHERE tenant_id = $1::uuid AND user_id = $2::uuid
        ORDER BY created_at DESC
        LIMIT $3`,
		tenantID, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("list notifications: %w", err)
	}
	defer rows.Close()

	items := []Notification{}
	for rows.Next() {
		var notification Notification
		if err := rows.Scan(&notification.ID, &notification.Kind, &notification.EventDate,
			&notification.Title, &notification.Body, &notification.StudentID,
			&notification.Read, &notification.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan notification: %w", err)
		}
		items = append(items, notification)
	}
	return items, rows.Err()
}

func (s *Service) MarkRead(ctx context.Context, tenantID, userID, notificationID string) error {
	tag, err := s.db.Exec(ctx, `
        UPDATE notifications SET read_at = now()
        WHERE tenant_id = $1::uuid AND user_id = $2::uuid AND id = $3::uuid AND read_at IS NULL`,
		tenantID, userID, notificationID)
	if err != nil {
		return fmt.Errorf("mark notification read: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("notification not found")
	}
	return nil
}
