package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"company-okr-system/internal/models"
	"company-okr-system/internal/repository"
)

func (b base) CreateObjective(ctx context.Context, m *models.Objective) error {
	org := orgFromCtx(ctx)
	if org == "" {
		return ErrMissingTenant
	}
	if err := checkParentSamePeriod(ctx, b, m.ParentID, m.PeriodID); err != nil {
		return err
	}
	_, err := b.q().ExecContext(ctx, `
INSERT INTO objectives (id, period_id, parent_id, owner_id, team_id, title, description, weight, status, progress, org_id, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.ID, m.PeriodID, m.ParentID, m.OwnerID, m.TeamID, m.Title, m.Description,
		m.Weight, m.Status, m.Progress, org, m.CreatedAt.UTC(), m.UpdatedAt.UTC())
	return err
}

func (b base) GetObjective(ctx context.Context, id string) (*models.Objective, error) {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return nil, ErrNotFound
	}
	row := b.q().QueryRowContext(ctx, `
SELECT id, period_id, parent_id, owner_id, team_id, title, description, weight, status, progress, created_at, updated_at
FROM objectives WHERE id = ?`+clause, id, bind)
	return scanObjective(row)
}

func (b base) UpdateObjective(ctx context.Context, m *models.Objective) error {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return ErrMissingTenant
	}
	if err := checkParentSamePeriod(ctx, b, m.ParentID, m.PeriodID); err != nil {
		return err
	}
	_, err := b.q().ExecContext(ctx, `
UPDATE objectives SET parent_id=?, owner_id=?, team_id=?, title=?, description=?, weight=?, status=?, progress=?, updated_at=?
WHERE id = ?`+clause,
		m.ParentID, m.OwnerID, m.TeamID, m.Title, m.Description, m.Weight, m.Status, m.Progress, time.Now().UTC(), m.ID, bind)
	return err
}

func (b base) DeleteObjective(ctx context.Context, id string) error {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return ErrMissingTenant
	}
	_, err := b.q().ExecContext(ctx, `DELETE FROM objectives WHERE id = ?`+clause, id, bind)
	return err
}

func (b base) ListObjectives(ctx context.Context, periodID string) ([]*models.Objective, error) {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return []*models.Objective{}, nil
	}
	rows, err := b.q().QueryContext(ctx, `
SELECT id, period_id, parent_id, owner_id, team_id, title, description, weight, status, progress, created_at, updated_at
FROM objectives WHERE period_id = ?`+clause+` ORDER BY created_at`, periodID, bind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanObjectives(rows)
}

func (b base) ListByParent(ctx context.Context, parentID string) ([]*models.Objective, error) {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return []*models.Objective{}, nil
	}
	rows, err := b.q().QueryContext(ctx, `
SELECT id, period_id, parent_id, owner_id, team_id, title, description, weight, status, progress, created_at, updated_at
FROM objectives WHERE parent_id = ?`+clause+` ORDER BY weight DESC`, parentID, bind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanObjectives(rows)
}

func (b base) ListTopLevel(ctx context.Context, periodID string) ([]*models.Objective, error) {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return []*models.Objective{}, nil
	}
	rows, err := b.q().QueryContext(ctx, `
SELECT id, period_id, parent_id, owner_id, team_id, title, description, weight, status, progress, created_at, updated_at
FROM objectives WHERE period_id = ? AND parent_id IS NULL`+clause+` ORDER BY weight DESC`, periodID, bind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanObjectives(rows)
}

func (b base) UpdateObjectiveProgress(ctx context.Context, id string, progress float64) error {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return ErrMissingTenant
	}
	_, err := b.q().ExecContext(ctx, `UPDATE objectives SET progress=?, updated_at=? WHERE id=?`+clause, progress, time.Now().UTC(), id, bind)
	return err
}

func scanObjectives(rows *sql.Rows) ([]*models.Objective, error) {
	out := make([]*models.Objective, 0)
	for rows.Next() {
		o, err := scanObjective(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func (b base) GetObjectivePeriod(ctx context.Context, id string) (string, error) {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return "", ErrNotFound
	}
	var period string
	err := b.q().QueryRowContext(ctx, `SELECT period_id FROM objectives WHERE id = ?`+clause, id, bind).Scan(&period)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return period, err
}

// checkParentSamePeriod 写入前最后防线：父目标存在时其周期必须等于子目标周期。
// 业务层已校验，此处兜底防止其他调用路径绕过校验写入跨周期关系。
func checkParentSamePeriod(ctx context.Context, b base, parentID *string, childPeriodID string) error {
	if parentID == nil {
		return nil
	}
	parentPeriod, err := b.GetObjectivePeriod(ctx, *parentID)
	if err != nil {
		// 父目标不存在（或缺租户上下文）：交由外键/调用方处理，不在此伪造 period。
		if errors.Is(err, repository.ErrNotFound) {
			return repository.ErrInvalidObjectiveParent
		}
		return err
	}
	if parentPeriod != childPeriodID {
		return repository.ErrCrossPeriodParent
	}
	return nil
}

func scanObjective(s scanner) (*models.Objective, error) {
	o := &models.Objective{}
	var (
		parentID  sql.NullString
		teamID    sql.NullString
		createdAt string
		updatedAt string
	)
	if err := s.Scan(&o.ID, &o.PeriodID, &parentID, &o.OwnerID, &teamID, &o.Title, &o.Description,
		&o.Weight, &o.Status, &o.Progress, &createdAt, &updatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if parentID.Valid {
		pid := parentID.String // 拷贝，避免返回栈上 NullString 字段指针
		o.ParentID = &pid
	}
	if teamID.Valid {
		tid := teamID.String
		o.TeamID = &tid
	}
	o.CreatedAt = parseTime(createdAt)
	o.UpdatedAt = parseTime(updatedAt)
	return o, nil
}
