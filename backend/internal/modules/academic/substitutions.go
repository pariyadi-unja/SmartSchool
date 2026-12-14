package academic

import (
	"context"
	"fmt"
)

type Substitution struct {
	ID                  string `json:"id"`
	ScheduleID          string `json:"schedule_id"`
	SubstitutionDate    string `json:"substitution_date"`
	SubstituteTeacherID string `json:"substitute_teacher_id"`
	SubstituteTeacher   string `json:"substitute_teacher_name"`
	OriginalTeacher     string `json:"original_teacher_name"`
	SubjectName         string `json:"subject_name"`
	ClassName           string `json:"class_name"`
	From                string `json:"starts_at"`
	To                  string `json:"ends_at"`
	Reason              string `json:"reason"`
}

type CreateSubstitutionInput struct {
	ScheduleID          string
	SubstitutionDate    string
	SubstituteTeacherID string
	Reason              string
	RecordedByUserID    string
}

func (s *Service) CreateSubstitution(ctx context.Context, tenantID string, input CreateSubstitutionInput) (*Substitution, error) {
	// Resolve the original schedule slot.
	var day int
	var from, to, originalTeacher, subjectName, className string
	err := s.db.QueryRow(ctx, `
        SELECT s.day_of_week, to_char(s.starts_at, 'HH24:MI'), to_char(s.ends_at, 'HH24:MI'),
               t.full_name, sb.name, g.name
        FROM schedules s
        JOIN teaching_assignments a ON a.id = s.teaching_assignment_id AND a.tenant_id = s.tenant_id
        JOIN teachers t ON t.id = a.teacher_id AND t.tenant_id = a.tenant_id
        JOIN subjects sb ON sb.id = a.subject_id AND sb.tenant_id = a.tenant_id
        JOIN class_groups g ON g.id = a.class_group_id AND g.tenant_id = a.tenant_id
        WHERE s.tenant_id = $1::uuid AND s.id = $2::uuid`,
		tenantID, input.ScheduleID).
		Scan(&day, &from, &to, &originalTeacher, &subjectName, &className)
	if err != nil {
		return nil, fmt.Errorf("schedule not found")
	}

	// The substitute must be free at that exact slot.
	var conflicts int
	err = s.db.QueryRow(ctx, `
        SELECT count(*)
        FROM schedules s
        JOIN teaching_assignments a ON a.id = s.teaching_assignment_id AND a.tenant_id = s.tenant_id
        WHERE s.tenant_id = $1::uuid
          AND a.teacher_id = $2::uuid
          AND s.day_of_week = $3
          AND s.starts_at < $4::time
          AND s.ends_at > $5::time`,
		tenantID, input.SubstituteTeacherID, day, to, from).Scan(&conflicts)
	if err != nil {
		return nil, fmt.Errorf("check substitute availability: %w", err)
	}
	if conflicts > 0 {
		return nil, fmt.Errorf("substitute teacher already has a class at %s-%s", from, to)
	}

	substitution := &Substitution{
		ScheduleID:          input.ScheduleID,
		SubstitutionDate:    input.SubstitutionDate,
		SubstituteTeacherID: input.SubstituteTeacherID,
		OriginalTeacher:     originalTeacher,
		SubjectName:         subjectName,
		ClassName:           className,
		From:                from,
		To:                  to,
		Reason:              input.Reason,
	}
	err = s.db.QueryRow(ctx, `
        INSERT INTO schedule_substitutions
            (tenant_id, schedule_id, substitution_date, substitute_teacher_id, reason, recorded_by_user_id)
        VALUES ($1::uuid, $2::uuid, $3::date, $4::uuid, NULLIF($5, ''), NULLIF($6, '')::uuid)
        RETURNING id::text`,
		tenantID, input.ScheduleID, input.SubstitutionDate, input.SubstituteTeacherID,
		input.Reason, input.RecordedByUserID).Scan(&substitution.ID)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, fmt.Errorf("a substitute is already assigned for this slot on %s", input.SubstitutionDate)
		}
		return nil, fmt.Errorf("create substitution: %w", err)
	}
	return substitution, nil
}

func (s *Service) ListSubstitutions(ctx context.Context, tenantID, date string) ([]Substitution, error) {
	rows, err := s.db.Query(ctx, `
        SELECT sub.id::text, sub.schedule_id::text, sub.substitution_date::text,
               sub.substitute_teacher_id::text, rep.full_name, orig.full_name,
               sb.name, g.name,
               to_char(s.starts_at, 'HH24:MI'), to_char(s.ends_at, 'HH24:MI'),
               COALESCE(sub.reason, '')
        FROM schedule_substitutions sub
        JOIN schedules s ON s.id = sub.schedule_id AND s.tenant_id = sub.tenant_id
        JOIN teaching_assignments a ON a.id = s.teaching_assignment_id AND a.tenant_id = s.tenant_id
        JOIN teachers rep ON rep.id = sub.substitute_teacher_id AND rep.tenant_id = sub.tenant_id
        JOIN teachers orig ON orig.id = a.teacher_id AND orig.tenant_id = sub.tenant_id
        JOIN subjects sb ON sb.id = a.subject_id AND sb.tenant_id = sub.tenant_id
        JOIN class_groups g ON g.id = a.class_group_id AND g.tenant_id = sub.tenant_id
        WHERE sub.tenant_id = $1::uuid AND sub.substitution_date = $2::date
        ORDER BY s.starts_at`,
		tenantID, date)
	if err != nil {
		return nil, fmt.Errorf("list substitutions: %w", err)
	}
	defer rows.Close()

	substitutions := []Substitution{}
	for rows.Next() {
		var sub Substitution
		if err := rows.Scan(&sub.ID, &sub.ScheduleID, &sub.SubstitutionDate,
			&sub.SubstituteTeacherID, &sub.SubstituteTeacher, &sub.OriginalTeacher,
			&sub.SubjectName, &sub.ClassName, &sub.From, &sub.To, &sub.Reason); err != nil {
			return nil, fmt.Errorf("scan substitution: %w", err)
		}
		substitutions = append(substitutions, sub)
	}
	return substitutions, rows.Err()
}
