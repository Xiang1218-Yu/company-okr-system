package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"company-okr-system/internal/models"
)

// --- KeyResult ---

func (b base) CreateKeyResult(ctx context.Context, m *models.KeyResult) error {
	org := orgFromCtx(ctx)
	if org == "" {
		return ErrMissingTenant
	}
	_, err := b.q().ExecContext(ctx, `
INSERT INTO key_results (id, objective_id, title, initial_value, current_value, target_value, weight, progress, unit, org_id, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.ID, m.ObjectiveID, m.Title, m.InitialValue, m.CurrentValue, m.TargetValue,
		m.Weight, m.Progress, m.Unit, org, m.CreatedAt.UTC(), m.UpdatedAt.UTC())
	return err
}

func (b base) GetKeyResult(ctx context.Context, id string) (*models.KeyResult, error) {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return nil, ErrNotFound
	}
	row := b.q().QueryRowContext(ctx, `
SELECT id, objective_id, title, initial_value, current_value, target_value, weight, progress, unit, created_at, updated_at
FROM key_results WHERE id = ?`+clause, id, bind)
	return scanKR(row)
}

func (b base) UpdateKeyResult(ctx context.Context, m *models.KeyResult) error {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return ErrMissingTenant
	}
	_, err := b.q().ExecContext(ctx, `
UPDATE key_results SET title=?, initial_value=?, target_value=?, weight=?, unit=?, updated_at=? WHERE id=?`+clause,
		m.Title, m.InitialValue, m.TargetValue, m.Weight, m.Unit, time.Now().UTC(), m.ID, bind)
	return err
}

func (b base) UpdateKRProgress(ctx context.Context, id string, current, progress float64) error {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return ErrMissingTenant
	}
	_, err := b.q().ExecContext(ctx, `UPDATE key_results SET current_value=?, progress=?, updated_at=? WHERE id=?`+clause,
		current, progress, time.Now().UTC(), id, bind)
	return err
}

func (b base) ListByObjective(ctx context.Context, objectiveID string) ([]*models.KeyResult, error) {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return []*models.KeyResult{}, nil
	}
	rows, err := b.q().QueryContext(ctx, `
SELECT id, objective_id, title, initial_value, current_value, target_value, weight, progress, unit, created_at, updated_at
FROM key_results WHERE objective_id = ?`+clause+` ORDER BY weight DESC`, objectiveID, bind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*models.KeyResult, 0)
	for rows.Next() {
		kr, err := scanKR(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, kr)
	}
	return out, rows.Err()
}

// DeleteKeyResult 删除 KR。kr_updates 经外键 ON DELETE CASCADE 自动清理；comments/likes 按 target_id 无外键，由调用方决定是否联动。
func (b base) DeleteKeyResult(ctx context.Context, id string) error {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return ErrMissingTenant
	}
	_, err := b.q().ExecContext(ctx, `DELETE FROM key_results WHERE id = ?`+clause, id, bind)
	return err
}

func scanKR(s scanner) (*models.KeyResult, error) {
	kr := &models.KeyResult{}
	var (
		unit      sql.NullString
		createdAt string
		updatedAt string
	)
	if err := s.Scan(&kr.ID, &kr.ObjectiveID, &kr.Title, &kr.InitialValue, &kr.CurrentValue,
		&kr.TargetValue, &kr.Weight, &kr.Progress, &unit, &createdAt, &updatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	kr.Unit = unit.String
	kr.CreatedAt = parseTime(createdAt)
	kr.UpdatedAt = parseTime(updatedAt)
	return kr, nil
}

// --- KRUpdate ---

func (b base) CreateKRUpdate(ctx context.Context, m *models.KRUpdate) error {
	org := orgFromCtx(ctx)
	if org == "" {
		return ErrMissingTenant
	}
	result, err := b.q().ExecContext(ctx, `
INSERT INTO kr_updates (id, kr_id, user_id, value, note, org_id, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		m.ID, m.KRID, m.UserID, m.Value, m.Note, org, m.CreatedAt.UTC())
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows != 1 {
		return fmt.Errorf("create KR update: expected one row, got %d", rows)
	}
	return nil
}

func (b base) ListByKR(ctx context.Context, krID string, since time.Time) ([]*models.KRUpdate, error) {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return []*models.KRUpdate{}, nil
	}
	rows, err := b.q().QueryContext(ctx, `
SELECT id, kr_id, user_id, value, note, created_at
FROM kr_updates WHERE kr_id = ? AND created_at >= ?`+clause+` ORDER BY created_at`, krID, since.UTC(), bind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*models.KRUpdate, 0)
	for rows.Next() {
		u := &models.KRUpdate{}
		var note sql.NullString
		var createdAt string
		if err := rows.Scan(&u.ID, &u.KRID, &u.UserID, &u.Value, &note, &createdAt); err != nil {
			return nil, err
		}
		u.Note = note.String
		u.CreatedAt = parseTime(createdAt)
		out = append(out, u)
	}
	return out, rows.Err()
}
