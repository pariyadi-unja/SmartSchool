package ppdb

import (
	"context"
	"fmt"
)

type Quota struct {
	TargetGrade int `json:"target_grade"`
	Quota       int `json:"quota"`
}

func (s *Service) ListQuotas(ctx context.Context, tenantID string) ([]Quota, error) {
	rows, err := s.db.Query(ctx, `
        SELECT target_grade, quota FROM ppdb_quotas
        WHERE tenant_id = $1::uuid ORDER BY target_grade`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("list quotas: %w", err)
	}
	defer rows.Close()

	items := []Quota{}
	for rows.Next() {
		var quota Quota
		if err := rows.Scan(&quota.TargetGrade, &quota.Quota); err != nil {
			return nil, fmt.Errorf("scan quota: %w", err)
		}
		items = append(items, quota)
	}
	return items, rows.Err()
}

func (s *Service) SetQuota(ctx context.Context, tenantID string, targetGrade, quota int) error {
	if targetGrade < 1 || targetGrade > 12 || quota < 0 {
		return fmt.Errorf("target_grade 1..12 dan quota >= 0 diperlukan")
	}
	_, err := s.db.Exec(ctx, `
        INSERT INTO ppdb_quotas (tenant_id, target_grade, quota)
        VALUES ($1::uuid, $2, $3)
        ON CONFLICT (tenant_id, target_grade) DO UPDATE SET quota = EXCLUDED.quota`,
		tenantID, targetGrade, quota)
	if err != nil {
		return fmt.Errorf("set quota: %w", err)
	}
	return nil
}

type SelectionResult struct {
	Accepted int `json:"accepted"`
	Rejected int `json:"rejected"`
	Quota    int `json:"quota"`
}

// RunSelection ranks verified applicants of a target grade by registration
// order and marks the quota first as lulus, the rest tidak_lulus.
func (s *Service) RunSelection(ctx context.Context, tenantID string, targetGrade int) (*SelectionResult, error) {
	var quota int
	err := s.db.QueryRow(ctx, `
        SELECT quota FROM ppdb_quotas WHERE tenant_id = $1::uuid AND target_grade = $2`,
		tenantID, targetGrade).Scan(&quota)
	if err != nil {
		return nil, fmt.Errorf("kuota kelas %d belum diatur", targetGrade)
	}

	tag, err := s.db.Exec(ctx, `
        WITH ranked AS (
            SELECT id, row_number() OVER (ORDER BY created_at, registration_number) AS rn
            FROM ppdb_registrants
            WHERE tenant_id = $1::uuid AND target_grade = $2 AND status = 'diverifikasi'
        )
        UPDATE ppdb_registrants p
        SET status = CASE WHEN r.rn <= $3 THEN 'lulus' ELSE 'tidak_lulus' END,
            updated_at = now()
        FROM ranked r
        WHERE p.tenant_id = $1::uuid AND p.id = r.id`,
		tenantID, targetGrade, quota)
	if err != nil {
		return nil, fmt.Errorf("run selection: %w", err)
	}

	var accepted, rejected int
	err = s.db.QueryRow(ctx, `
        SELECT
            count(*) FILTER (WHERE status = 'lulus'),
            count(*) FILTER (WHERE status = 'tidak_lulus')
        FROM ppdb_registrants
        WHERE tenant_id = $1::uuid AND target_grade = $2`,
		tenantID, targetGrade).Scan(&accepted, &rejected)
	if err != nil {
		return nil, fmt.Errorf("selection summary: %w", err)
	}
	_ = tag

	return &SelectionResult{Accepted: accepted, Rejected: rejected, Quota: quota}, nil
}
