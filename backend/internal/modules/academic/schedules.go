package academic

import (
	"context"
	"fmt"
)

// ScheduleSlot describes one timetable entry.
type ScheduleSlot struct {
	Day  int    // 0=Sunday .. 6=Saturday
	From string // "HH:MM"
	To   string // "HH:MM"
	Room string
}

// SlotsConflict reports whether two slots on the same day overlap in time.
// It is a pure time-overlap check: shared-room conflicts are resolved by the
// query that preselects schedules with the same teacher, class, or room.
func SlotsConflict(a, b ScheduleSlot) bool {
	if a.Day != b.Day {
		return false
	}
	return overlaps(a, b)
}

func overlaps(a, b ScheduleSlot) bool {
	return a.From < b.To && b.From < a.To
}

type Schedule struct {
	ID                  string `json:"id"`
	TeachingAssignmentID string `json:"teaching_assignment_id"`
	Day                 int    `json:"day_of_week"`
	From                string `json:"starts_at"`
	To                  string `json:"ends_at"`
	Room                string `json:"room"`
	SubjectName         string `json:"subject_name"`
	ClassName           string `json:"class_name"`
	TeacherName         string `json:"teacher_name"`
}

type CreateScheduleInput struct {
	TeachingAssignmentID string
	Day                  int
	From                 string
	To                   string
	Room                 string
}

func (s *Service) CreateSchedule(ctx context.Context, tenantID string, input CreateScheduleInput) (*Schedule, error) {
	if input.Day < 0 || input.Day > 6 {
		return nil, fmt.Errorf("day_of_week must be 0 (Sunday) to 6 (Saturday)")
	}
	if !validTime(input.From) || !validTime(input.To) {
		return nil, fmt.Errorf("times must use HH:MM format")
	}
	if input.To <= input.From {
		return nil, fmt.Errorf("ends_at must be after starts_at")
	}

	// Resolve the assignment: teacher, class, semester.
	var teacherID, classGroupID, semesterID string
	err := s.db.QueryRow(ctx, `
        SELECT teacher_id::text, class_group_id::text, semester_id::text
        FROM teaching_assignments
        WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, input.TeachingAssignmentID).
		Scan(&teacherID, &classGroupID, &semesterID)
	if err != nil {
		return nil, fmt.Errorf("teaching assignment not found")
	}

	newSlot := ScheduleSlot{Day: input.Day, From: input.From, To: input.To, Room: input.Room}

	existing, err := s.db.Query(ctx, `
        SELECT s.day_of_week, to_char(s.starts_at, 'HH24:MI'), to_char(s.ends_at, 'HH24:MI'),
               COALESCE(s.room, '')
        FROM schedules s
        JOIN teaching_assignments a ON a.id = s.teaching_assignment_id AND a.tenant_id = s.tenant_id
        WHERE s.tenant_id = $1::uuid
          AND a.semester_id = $2::uuid
          AND (a.teacher_id = $3::uuid OR a.class_group_id = $4::uuid OR (s.room IS NOT NULL AND s.room = $5))
          AND s.day_of_week = $6`,
		tenantID, semesterID, teacherID, classGroupID, input.Room, input.Day)
	if err != nil {
		return nil, fmt.Errorf("load existing schedules: %w", err)
	}
	defer existing.Close()

	for existing.Next() {
		var slot ScheduleSlot
		if err := existing.Scan(&slot.Day, &slot.From, &slot.To, &slot.Room); err != nil {
			return nil, fmt.Errorf("scan schedule: %w", err)
		}
		if SlotsConflict(newSlot, slot) {
			return nil, fmt.Errorf("schedule conflict: teacher, class, or room is already busy at %s-%s",
				slot.From, slot.To)
		}
	}
	if err := existing.Err(); err != nil {
		return nil, fmt.Errorf("iterate schedules: %w", err)
	}

	schedule := &Schedule{
		TeachingAssignmentID: input.TeachingAssignmentID,
		Day:                  input.Day,
		From:                 input.From,
		To:                   input.To,
		Room:                 input.Room,
	}
	err = s.db.QueryRow(ctx, `
        INSERT INTO schedules (tenant_id, teaching_assignment_id, day_of_week, starts_at, ends_at, room)
        VALUES ($1::uuid, $2::uuid, $3, $4::time, $5::time, NULLIF($6, ''))
        RETURNING id::text`,
		tenantID, input.TeachingAssignmentID, input.Day, input.From, input.To, input.Room).
		Scan(&schedule.ID)
	if err != nil {
		return nil, fmt.Errorf("create schedule: %w", err)
	}
	return schedule, nil
}

func (s *Service) ListSchedules(ctx context.Context, tenantID, classGroupID string) ([]Schedule, error) {
	condition := ""
	args := []any{tenantID}
	if classGroupID != "" {
		condition = " AND a.class_group_id = $2::uuid"
		args = append(args, classGroupID)
	}

	rows, err := s.db.Query(ctx, `
        SELECT s.id::text, s.teaching_assignment_id::text, s.day_of_week,
               to_char(s.starts_at, 'HH24:MI'), to_char(s.ends_at, 'HH24:MI'),
               COALESCE(s.room, ''), sb.name, g.name, t.full_name
        FROM schedules s
        JOIN teaching_assignments a ON a.id = s.teaching_assignment_id AND a.tenant_id = s.tenant_id
        JOIN subjects sb ON sb.id = a.subject_id AND sb.tenant_id = a.tenant_id
        JOIN class_groups g ON g.id = a.class_group_id AND g.tenant_id = a.tenant_id
        JOIN teachers t ON t.id = a.teacher_id AND t.tenant_id = a.tenant_id
        WHERE s.tenant_id = $1::uuid`+condition+`
        ORDER BY s.day_of_week, s.starts_at`, args...)
	if err != nil {
		return nil, fmt.Errorf("list schedules: %w", err)
	}
	defer rows.Close()

	schedules := []Schedule{}
	for rows.Next() {
		var schedule Schedule
		if err := rows.Scan(&schedule.ID, &schedule.TeachingAssignmentID, &schedule.Day,
			&schedule.From, &schedule.To, &schedule.Room, &schedule.SubjectName,
			&schedule.ClassName, &schedule.TeacherName); err != nil {
			return nil, fmt.Errorf("scan schedule: %w", err)
		}
		schedules = append(schedules, schedule)
	}
	return schedules, rows.Err()
}

func validTime(value string) bool {
	if len(value) != 5 || value[2] != ':' {
		return false
	}
	hh, mm := value[0:2], value[3:5]
	for _, pair := range [][2]byte{{hh[0], hh[1]}, {mm[0], mm[1]}} {
		if pair[0] < '0' || pair[0] > '9' || pair[1] < '0' || pair[1] > '9' {
			return false
		}
	}
	h := (hh[0]-'0')*10 + (hh[1] - '0')
	m := (mm[0]-'0')*10 + (mm[1] - '0')
	return h < 24 && m < 60
}
