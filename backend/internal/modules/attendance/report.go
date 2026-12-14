package attendance

import (
	"context"
	"fmt"
)

// SemesterAttendanceCounts returns per-status record counts for one student
// across all sessions whose date falls inside the semester's date range.
// Implements the academic.StudentAttendanceProvider interface.
func (s *Service) SemesterAttendanceCounts(ctx context.Context, tenantID, semesterID, studentID string) (present, permission, sick, absent int, err error) {
	row := s.db.QueryRow(ctx, `
        SELECT
            count(*) FILTER (WHERE r.status = 'present'),
            count(*) FILTER (WHERE r.status = 'permission'),
            count(*) FILTER (WHERE r.status = 'sick'),
            count(*) FILTER (WHERE r.status = 'absent')
        FROM attendance_records r
        JOIN attendance_sessions sess ON sess.tenant_id = r.tenant_id AND sess.id = r.session_id
        JOIN semesters sem ON sem.tenant_id = sess.tenant_id
            AND sess.session_date BETWEEN sem.starts_on AND sem.ends_on
        WHERE r.tenant_id = $1::uuid
          AND sem.id = $2::uuid
          AND r.student_id = $3::uuid`,
		tenantID, semesterID, studentID)

	if err := row.Scan(&present, &permission, &sick, &absent); err != nil {
		return 0, 0, 0, 0, fmt.Errorf("semester attendance counts: %w", err)
	}
	return present, permission, sick, absent, nil
}
