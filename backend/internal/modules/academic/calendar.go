package academic

import (
	"context"
	"fmt"
	"time"
)

// SchoolConfig supplies tenant-level school settings; implemented by the school module.
type SchoolConfig interface {
	EffectiveDays(ctx context.Context, tenantID string) (int, error)
}

type CalendarEvent struct {
	ID          string `json:"id"`
	EventDate   string `json:"event_date"`
	Kind        string `json:"kind"`
	Description string `json:"description"`
}

func (s *Service) AddCalendarEvent(ctx context.Context, tenantID, date, kind, description, userID string) (*CalendarEvent, error) {
	if kind != "holiday" && kind != "activity" {
		return nil, fmt.Errorf("kind must be holiday or activity")
	}
	if description == "" {
		return nil, fmt.Errorf("description is required")
	}

	event := &CalendarEvent{EventDate: date, Kind: kind, Description: description}
	err := s.db.QueryRow(ctx, `
        INSERT INTO calendar_events (tenant_id, event_date, kind, description, created_by)
        VALUES ($1::uuid, $2::date, $3, $4, NULLIF($5, '')::uuid)
        RETURNING id::text`,
		tenantID, date, kind, description, userID).Scan(&event.ID)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, fmt.Errorf("a %s event already exists on %s", kind, date)
		}
		return nil, fmt.Errorf("create calendar event: %w", err)
	}
	return event, nil
}

func (s *Service) ListCalendarEvents(ctx context.Context, tenantID, month string) ([]CalendarEvent, error) {
	rows, err := s.db.Query(ctx, `
        SELECT id::text, event_date::text, kind, description
        FROM calendar_events
        WHERE tenant_id = $1::uuid AND to_char(event_date, 'YYYY-MM') = $2
        ORDER BY event_date`,
		tenantID, month)
	if err != nil {
		return nil, fmt.Errorf("list calendar events: %w", err)
	}
	defer rows.Close()

	events := []CalendarEvent{}
	for rows.Next() {
		var event CalendarEvent
		if err := rows.Scan(&event.ID, &event.EventDate, &event.Kind, &event.Description); err != nil {
			return nil, fmt.Errorf("scan calendar event: %w", err)
		}
		events = append(events, event)
	}
	return events, rows.Err()
}

func (s *Service) DeleteCalendarEvent(ctx context.Context, tenantID, eventID string) error {
	tag, err := s.db.Exec(ctx,
		`DELETE FROM calendar_events WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, eventID)
	if err != nil {
		return fmt.Errorf("delete calendar event: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// IsEffectiveDay reports whether a date is an effective school day: the
// weekday must be enabled in the school's bitmask and the date must not be a
// holiday. Activity days still count for attendance.
func (s *Service) IsEffectiveDay(ctx context.Context, tenantID string, date time.Time) (bool, error) {
	effectiveDays, err := s.schoolConfig.EffectiveDays(ctx, tenantID)
	if err != nil {
		return false, err
	}

	// Go: Sunday=0..Saturday=6. Bitmask: Monday=1..Sunday=64.
	weekdayBit := 1 << ((int(date.Weekday()) + 6) % 7)
	if effectiveDays&weekdayBit == 0 {
		return false, nil
	}

	var exists bool
	err = s.db.QueryRow(ctx, `
        SELECT EXISTS (
            SELECT 1 FROM calendar_events
            WHERE tenant_id = $1::uuid AND event_date = $2::date AND kind = 'holiday'
        )`,
		tenantID, date.Format("2006-01-02")).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check holiday: %w", err)
	}
	return !exists, nil
}

// EffectiveDaysInMonth counts effective school days in a month (YYYY-MM).
func (s *Service) EffectiveDaysInMonth(ctx context.Context, tenantID, month string) (int, error) {
	firstDay, err := time.Parse("2006-01", month)
	if err != nil {
		return 0, fmt.Errorf("month must use YYYY-MM format")
	}

	effective := 0
	for day := firstDay; day.Month() == firstDay.Month(); day = day.AddDate(0, 0, 1) {
		ok, err := s.IsEffectiveDay(ctx, tenantID, day)
		if err != nil {
			return 0, err
		}
		if ok {
			effective++
		}
	}
	return effective, nil
}
