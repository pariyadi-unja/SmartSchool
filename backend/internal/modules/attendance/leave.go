package attendance

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type LeaveRequest struct {
	ID         string  `json:"id"`
	StudentID  string  `json:"student_id"`
	NIS        string  `json:"nis"`
	FullName   string  `json:"full_name"`
	Kind       string  `json:"kind"`
	StartsOn   string  `json:"starts_on"`
	EndsOn     string  `json:"ends_on"`
	Reason     *string `json:"reason"`
	Status     string  `json:"status"`
	CreatedAt  string  `json:"created_at"`
}

// StudentIDForUser resolves the student linked to a login account (siswa role).
func (s *Service) StudentIDForUser(ctx context.Context, tenantID, userID string) (string, error) {
	var studentID string
	err := s.db.QueryRow(ctx,
		`SELECT id::text FROM students WHERE tenant_id = $1::uuid AND user_id = $2::uuid AND deleted_at IS NULL LIMIT 1`,
		tenantID, userID).Scan(&studentID)
	if err != nil {
		return "", fmt.Errorf("akun ini tidak tertaut ke siswa mana pun")
	}
	return studentID, nil
}

func (s *Service) CreateLeave(ctx context.Context, tenantID, studentID, kind, startsOn, endsOn, reason, attachmentKey, requestedBy string) (*LeaveRequest, error) {
	if kind != "izin" && kind != "sakit" {
		return nil, fmt.Errorf("kind must be izin or sakit")
	}
	if startsOn == "" || endsOn == "" {
		return nil, fmt.Errorf("starts_on and ends_on are required")
	}

	leave := &LeaveRequest{StudentID: studentID, Kind: kind, StartsOn: startsOn, EndsOn: endsOn, Status: "pending"}
	err := s.db.QueryRow(ctx, `
        INSERT INTO leave_requests
            (tenant_id, student_id, kind, starts_on, ends_on, reason, attachment_key, requested_by)
        SELECT $1::uuid, $2::uuid, $3, $4::date, $5::date, NULLIF($6, ''), NULLIF($7, ''), NULLIF($8, '')::uuid
        WHERE EXISTS (SELECT 1 FROM students st
                      WHERE st.tenant_id = $1::uuid AND st.id = $2::uuid AND st.deleted_at IS NULL)
        RETURNING id::text`,
		tenantID, studentID, kind, startsOn, endsOn, reason, attachmentKey, requestedBy).
		Scan(&leave.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("student not found")
		}
		return nil, fmt.Errorf("create leave request: %w", err)
	}
	leave.Reason = nil
	if reason != "" {
		leave.Reason = &reason
	}
	return leave, nil
}

func (s *Service) ListLeaves(ctx context.Context, tenantID, studentID, status string) ([]LeaveRequest, error) {
	condition := " AND l.tenant_id = $1::uuid"
	args := []any{tenantID}
	if studentID != "" {
		args = append(args, studentID)
		condition += fmt.Sprintf(" AND l.student_id = $%d::uuid", len(args))
	}
	if status != "" {
		args = append(args, status)
		condition += fmt.Sprintf(" AND l.status = $%d", len(args))
	}

	rows, err := s.db.Query(ctx, `
        SELECT l.id::text, l.student_id::text, st.nis, st.full_name, l.kind,
               l.starts_on::text, l.ends_on::text, l.reason, l.status,
               to_char(l.created_at, 'YYYY-MM-DD HH24:MI')
        FROM leave_requests l
        JOIN students st ON st.id = l.student_id AND st.tenant_id = l.tenant_id
        WHERE 1 = 1`+condition+`
        ORDER BY l.created_at DESC
        LIMIT 200`, args...)
	if err != nil {
		return nil, fmt.Errorf("list leaves: %w", err)
	}
	defer rows.Close()

	items := []LeaveRequest{}
	for rows.Next() {
		var leave LeaveRequest
		if err := rows.Scan(&leave.ID, &leave.StudentID, &leave.NIS, &leave.FullName,
			&leave.Kind, &leave.StartsOn, &leave.EndsOn, &leave.Reason, &leave.Status,
			&leave.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan leave: %w", err)
		}
		items = append(items, leave)
	}
	return items, rows.Err()
}

// DecideLeave approves or rejects a leave. Approval writes permission records
// for every existing session in the requested range so rekap counts izin/sakit
// instead of alpa.
func (s *Service) DecideLeave(ctx context.Context, tenantID, leaveID, decision, decidedBy string) (int, error) {
	if decision != "approved" && decision != "rejected" {
		return 0, fmt.Errorf("decision must be approved or rejected")
	}

	tag, err := s.db.Exec(ctx, `
        UPDATE leave_requests
        SET status = $3, decided_by = NULLIF($4, '')::uuid, decided_at = now(), updated_at = now()
        WHERE tenant_id = $1::uuid AND id = $2::uuid AND status = 'pending'`,
		tenantID, leaveID, decision, decidedBy)
	if err != nil {
		return 0, fmt.Errorf("decide leave: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return 0, fmt.Errorf("leave request not found or already decided")
	}

	if decision != "approved" {
		return 0, nil
	}

	written, err := s.db.Exec(ctx, `
        INSERT INTO attendance_records
            (tenant_id, session_id, student_id, status, method, recorded_by_user_id)
        SELECT s.tenant_id, s.id, l.student_id, 'permission', 'manual_web', NULLIF($3, '')::uuid
        FROM leave_requests l
        JOIN student_enrollments e
          ON e.tenant_id = l.tenant_id AND e.student_id = l.student_id
        JOIN attendance_sessions s
          ON s.tenant_id = l.tenant_id AND s.class_group_id = e.class_group_id
         AND s.session_date BETWEEN l.starts_on AND l.ends_on
        WHERE l.tenant_id = $1::uuid AND l.id = $2::uuid
        ON CONFLICT (tenant_id, session_id, student_id) DO UPDATE SET
            status = 'permission', method = 'manual_web',
            recorded_by_user_id = EXCLUDED.recorded_by_user_id, updated_at = now()`,
		tenantID, leaveID, decidedBy)
	if err != nil {
		return 0, fmt.Errorf("apply leave to attendance: %w", err)
	}
	return int(written.RowsAffected()), nil
}
