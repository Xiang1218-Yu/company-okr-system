package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"company-okr-system/internal/models"
)

// --- Review ---

// UpsertReview 按 (objective_id, org_id) upsert；已存在则更新自评或上级评分部分。
func (b base) UpsertReview(ctx context.Context, m *models.Review) error {
	org := orgFromCtx(ctx)
	if org == "" {
		return ErrMissingTenant
	}
	clause := " AND org_id = ?"
	var existingID string
	err := b.q().QueryRowContext(ctx, `SELECT id FROM reviews WHERE objective_id = ?`+clause, m.ObjectiveID, org).Scan(&existingID)
	switch {
	case err == nil:
		m.ID = existingID
		_, err := b.q().ExecContext(ctx, `
UPDATE reviews SET self_score=?, self_comment=?, manager_score=?, manager_comment=?, final_score=?, updated_at=CURRENT_TIMESTAMP
WHERE id = ?`+clause,
			m.SelfScore, m.SelfComment, m.ManagerScore, m.ManagerComment, m.FinalScore, m.ID, org)
		return err
	case errors.Is(err, sql.ErrNoRows):
		if m.ID == "" {
			m.ID = newID()
		}
		_, err := b.q().ExecContext(ctx, `
INSERT INTO reviews (id, objective_id, self_score, self_comment, manager_score, manager_comment, final_score, org_id, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			m.ID, m.ObjectiveID, m.SelfScore, m.SelfComment, m.ManagerScore, m.ManagerComment,
			m.FinalScore, org, m.CreatedAt.UTC(), m.UpdatedAt.UTC())
		return err
	default:
		return err
	}
}

// UpdateSelfReview 仅更新自评字段，并以数据库中当前的上级评分计算合并后的最终分。
func (b base) UpdateSelfReview(ctx context.Context, objectiveID string, score int, comment string) (*models.Review, error) {
	org := orgFromCtx(ctx)
	if org == "" {
		return nil, ErrMissingTenant
	}
	result, err := b.q().ExecContext(ctx, `
UPDATE reviews
SET self_score=?, self_comment=?,
    final_score=? * 0.3 + COALESCE(manager_score, 0) * 0.7,
    updated_at=CURRENT_TIMESTAMP
WHERE objective_id=? AND org_id=?`, score, comment, score, objectiveID, org)
	if err != nil {
		return nil, err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if rows == 0 {
		if _, err := b.q().ExecContext(ctx, `
INSERT INTO reviews (id, objective_id, self_score, self_comment, final_score, org_id, created_at, updated_at)
VALUES (?, ?, ?, ?, ? * 0.3, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
			newID(), objectiveID, score, comment, score, org); err != nil {
			return nil, err
		}
	}
	if rows > 1 {
		return nil, errors.New("multiple reviews found for objective")
	}
	return b.GetByObjective(ctx, objectiveID)
}

// UpdateManagerReview 仅更新上级评分字段，并以数据库中当前的自评分计算合并后的最终分。
func (b base) UpdateManagerReview(ctx context.Context, objectiveID string, score int, comment string) (*models.Review, error) {
	org := orgFromCtx(ctx)
	if org == "" {
		return nil, ErrMissingTenant
	}
	result, err := b.q().ExecContext(ctx, `
UPDATE reviews
SET manager_score=?, manager_comment=?,
    final_score=COALESCE(self_score, 0) * 0.3 + ? * 0.7,
    updated_at=CURRENT_TIMESTAMP
WHERE objective_id=? AND org_id=?`, score, comment, score, objectiveID, org)
	if err != nil {
		return nil, err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if rows == 0 {
		if _, err := b.q().ExecContext(ctx, `
INSERT INTO reviews (id, objective_id, manager_score, manager_comment, final_score, org_id, created_at, updated_at)
VALUES (?, ?, ?, ?, ? * 0.7, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
			newID(), objectiveID, score, comment, score, org); err != nil {
			return nil, err
		}
	}
	if rows > 1 {
		return nil, errors.New("multiple reviews found for objective")
	}
	return b.GetByObjective(ctx, objectiveID)
}

func (b base) GetReview(ctx context.Context, id string) (*models.Review, error) {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return nil, ErrNotFound
	}
	row := b.q().QueryRowContext(ctx, `
SELECT id, objective_id, self_score, self_comment, manager_score, manager_comment, final_score, created_at, updated_at
FROM reviews WHERE id = ?`+clause, id, bind)
	return scanReview(row)
}

func (b base) GetByObjective(ctx context.Context, objectiveID string) (*models.Review, error) {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return nil, ErrNotFound
	}
	row := b.q().QueryRowContext(ctx, `
SELECT id, objective_id, self_score, self_comment, manager_score, manager_comment, final_score, created_at, updated_at
FROM reviews WHERE objective_id = ?`+clause, objectiveID, bind)
	return scanReview(row)
}

func (b base) ListByPeriod(ctx context.Context, periodID string) ([]*models.Review, error) {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return []*models.Review{}, nil
	}
	rows, err := b.q().QueryContext(ctx, `
SELECT r.id, r.objective_id, r.self_score, r.self_comment, r.manager_score, r.manager_comment, r.final_score, r.created_at, r.updated_at
FROM reviews r JOIN objectives o ON r.objective_id = o.id
WHERE o.period_id = ?`+clause+` ORDER BY r.created_at`, periodID, bind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*models.Review, 0)
	for rows.Next() {
		r, err := scanReview(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func scanReview(s scanner) (*models.Review, error) {
	r := &models.Review{}
	var (
		selfScore, mgrScore                           sql.NullInt64
		finalScore                                    sql.NullFloat64
		selfComment, mgrComment, createdAt, updatedAt sql.NullString
	)
	if err := s.Scan(&r.ID, &r.ObjectiveID, &selfScore, &selfComment, &mgrScore, &mgrComment, &finalScore, &createdAt, &updatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if selfScore.Valid {
		v := int(selfScore.Int64)
		r.SelfScore = &v
	}
	if mgrScore.Valid {
		v := int(mgrScore.Int64)
		r.ManagerScore = &v
	}
	if finalScore.Valid {
		v := finalScore.Float64
		r.FinalScore = &v
	}
	r.SelfComment = selfComment.String
	r.ManagerComment = mgrComment.String
	r.CreatedAt = parseTime(createdAt.String)
	r.UpdatedAt = parseTime(updatedAt.String)
	return r, nil
}
