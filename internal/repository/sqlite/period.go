package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"company-okr-system/internal/models"
)

func (b base) CreatePeriod(ctx context.Context, m *models.Period) error {
	org := orgFromCtx(ctx)
	if org == "" {
		return ErrMissingTenant
	}
	_, err := b.q().ExecContext(ctx, `
INSERT INTO periods (id, name, start_date, end_date, is_current, status, org_id, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		m.ID, m.Name, m.StartDate.Format("2006-01-02"), m.EndDate.Format("2006-01-02"),
		m.IsCurrent, m.Status, org, m.CreatedAt.UTC())
	return err
}

func (b base) GetPeriod(ctx context.Context, id string) (*models.Period, error) {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return nil, ErrNotFound
	}
	row := b.q().QueryRowContext(ctx, `
SELECT id, name, start_date, end_date, is_current, status, created_at
FROM periods WHERE id = ?`+clause, id, bind)
	return scanPeriod(row)
}

func (b base) ListPeriods(ctx context.Context) ([]*models.Period, error) {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return []*models.Period{}, nil
	}
	rows, err := b.q().QueryContext(ctx, `
SELECT id, name, start_date, end_date, is_current, status, created_at
FROM periods WHERE 1=1`+clause+` ORDER BY start_date DESC`, bind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*models.Period
	for rows.Next() {
		p, err := scanPeriod(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (b base) GetCurrentPeriod(ctx context.Context) (*models.Period, error) {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return nil, ErrNotFound
	}
	row := b.q().QueryRowContext(ctx, `
SELECT id, name, start_date, end_date, is_current, status, created_at
FROM periods WHERE is_current = 1`+clause+` LIMIT 1`, bind)
	return scanPeriod(row)
}

// SetCurrentPeriod 把指定的有效周期置为当前。调用方应在事务内使用，避免目标无效时清空既有当前周期。
func (b base) SetCurrentPeriod(ctx context.Context, id string) error {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return ErrMissingTenant
	}
	result, err := b.q().ExecContext(ctx, `UPDATE periods SET is_current = 1 WHERE id = ? AND status = 'active'`+clause, id, bind)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows != 1 {
		return ErrNotFound
	}
	_, err = b.q().ExecContext(ctx, `UPDATE periods SET is_current = 0 WHERE is_current = 1 AND id <> ?`+clause, id, bind)
	return err
}

func (b base) ArchivePeriod(ctx context.Context, id string) error {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return ErrMissingTenant
	}
	_, err := b.q().ExecContext(ctx, `UPDATE periods SET status = 'archived', is_current = 0 WHERE id = ?`+clause, id, bind)
	return err
}

// UpdatePeriod 更新周期的名称/起止/状态（不在此切换 is_current，置顶走 SetCurrentPeriod）。
func (b base) UpdatePeriod(ctx context.Context, m *models.Period) error {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return ErrMissingTenant
	}
	_, err := b.q().ExecContext(ctx, `
UPDATE periods SET name=?, start_date=?, end_date=?, status=? WHERE id=?`+clause,
		m.Name, m.StartDate.Format("2006-01-02"), m.EndDate.Format("2006-01-02"), m.Status, m.ID, bind)
	return err
}

// DeletePeriod 删除周期。周期下若仍有目标，外键约束会阻止删除——先由服务层用 CountObjectivesInPeriod 校验。
func (b base) DeletePeriod(ctx context.Context, id string) error {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return ErrMissingTenant
	}
	_, err := b.q().ExecContext(ctx, `DELETE FROM periods WHERE id = ?`+clause, id, bind)
	return err
}

// CountObjectivesInPeriod 统计周期下目标数，用于删除前校验。
func (b base) CountObjectivesInPeriod(ctx context.Context, periodID string) (int64, error) {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return 0, nil
	}
	var n int64
	err := b.q().QueryRowContext(ctx, `SELECT COUNT(*) FROM objectives WHERE period_id = ?`+clause, periodID, bind).Scan(&n)
	return n, err
}

func scanPeriod(s scanner) (*models.Period, error) {
	p := &models.Period{}
	var (
		startStr, endStr, createdStr string
		isCurrent                    int
	)
	if err := s.Scan(&p.ID, &p.Name, &startStr, &endStr, &isCurrent, &p.Status, &createdStr); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	p.IsCurrent = isCurrent == 1
	p.StartDate = parseTime(startStr)
	p.EndDate = parseTime(endStr)
	p.CreatedAt = parseTime(createdStr)
	return p, nil
}
