package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"company-okr-system/internal/models"
)

// --- Comment ---

func (b base) CreateComment(ctx context.Context, m *models.Comment) error {
	org := orgFromCtx(ctx)
	if org == "" {
		return ErrMissingTenant
	}
	_, err := b.q().ExecContext(ctx, `
INSERT INTO comments (id, target_type, target_id, user_id, content, parent_id, org_id, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		m.ID, string(m.TargetType), m.TargetID, m.UserID, m.Content, m.ParentID, org, m.CreatedAt.UTC())
	return err
}

func (b base) ListComments(ctx context.Context, targetType models.CommentTarget, targetID string) ([]*models.Comment, error) {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return []*models.Comment{}, nil
	}
	rows, err := b.q().QueryContext(ctx, `
SELECT id, target_type, target_id, user_id, content, parent_id, created_at
FROM comments WHERE target_type = ? AND target_id = ?`+clause+` ORDER BY created_at`, string(targetType), targetID, bind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*models.Comment, 0)
	for rows.Next() {
		c := &models.Comment{}
		var parentID sql.NullString
		var targetTypeStr, createdAt string
		if err := rows.Scan(&c.ID, &targetTypeStr, &c.TargetID, &c.UserID, &c.Content, &parentID, &createdAt); err != nil {
			return nil, err
		}
		c.TargetType = models.CommentTarget(targetTypeStr)
		if parentID.Valid {
			pid := parentID.String // 拷贝，避免栈上 NullString 字段指针失效
			c.ParentID = &pid
		}
		c.CreatedAt = parseTime(createdAt)
		out = append(out, c)
	}
	return out, rows.Err()
}

// --- Like ---

func (b base) CreateLike(ctx context.Context, m *models.Like) error {
	org := orgFromCtx(ctx)
	if org == "" {
		return ErrMissingTenant
	}
	_, err := b.q().ExecContext(ctx, `
INSERT OR IGNORE INTO likes (id, target_type, target_id, user_id, org_id, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		m.ID, m.TargetType, m.TargetID, m.UserID, org, m.CreatedAt.UTC())
	return err
}

func (b base) DeleteLike(ctx context.Context, targetType, targetID, userID string) error {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return ErrMissingTenant
	}
	_, err := b.q().ExecContext(ctx, `DELETE FROM likes WHERE target_type=? AND target_id=? AND user_id=?`+clause, targetType, targetID, userID, bind)
	return err
}

func (b base) ExistsLike(ctx context.Context, targetType, targetID, userID string) (bool, error) {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return false, nil
	}
	var c int
	err := b.q().QueryRowContext(ctx, `SELECT COUNT(*) FROM likes WHERE target_type=? AND target_id=? AND user_id=?`+clause, targetType, targetID, userID, bind).Scan(&c)
	if err != nil {
		return false, err
	}
	return c > 0, nil
}

func (b base) CountLikes(ctx context.Context, targetType, targetID string) (int64, error) {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return 0, nil
	}
	var c int64
	err := b.q().QueryRowContext(ctx, `SELECT COUNT(*) FROM likes WHERE target_type=? AND target_id=?`+clause, targetType, targetID, bind).Scan(&c)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return 0, err
	}
	return c, nil
}
