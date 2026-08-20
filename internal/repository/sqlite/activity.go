package sqlite

import (
	"context"
	"database/sql"

	"company-okr-system/internal/models"
)

// ListRecent 聚合 kr_updates、comments、likes 形成统一动态时间线。
func (b base) ListRecent(ctx context.Context, limit int) ([]*models.Activity, error) {
	if limit <= 0 {
		limit = 50
	}
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return []*models.Activity{}, nil
	}
	rows, err := b.q().QueryContext(ctx, `
SELECT id, type, user_id, ref_id, summary, created_at FROM (
	SELECT ku.id AS id, 'kr_update' AS type, ku.user_id AS user_id, ku.kr_id AS ref_id,
		('更新KR进度至 ' || ku.value) AS summary, ku.created_at AS created_at
	FROM kr_updates ku WHERE 1=1`+clause+`
	UNION ALL
	SELECT c.id AS id, 'comment' AS type, c.user_id, c.target_id AS ref_id,
		('评论: ' || substr(c.content,1,40)) AS summary, c.created_at
	FROM comments c WHERE 1=1`+clause+`
	UNION ALL
	SELECT l.id AS id, 'like' AS type, l.user_id, l.target_id AS ref_id,
		'点赞KR进度' AS summary, l.created_at
	FROM likes l WHERE 1=1`+clause+`
) ORDER BY created_at DESC LIMIT ?`, bind, bind, bind, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// 收集 user_id 后批量查名——简化起见这里逐条补充 actor_name（小数据量可接受）。
	acts := make([]*models.Activity, 0)
	for rows.Next() {
		a := &models.Activity{}
		var createdAt string
		if err := rows.Scan(&a.ID, &a.Type, &a.UserID, &a.RefID, &a.Summary, &createdAt); err != nil {
			return nil, err
		}
		a.CreatedAt = parseTime(createdAt)
		acts = append(acts, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// 批量补充 actor_name
	for _, a := range acts {
		if u, err := b.GetUserByID(ctx, a.UserID); err == nil {
			a.ActorName = u.Name
		}
	}
	return acts, nil
}

// --- AuditLog ---

func (b base) CreateAudit(ctx context.Context, m *models.AuditLog) error {
	if m.ID == "" {
		m.ID = newID()
	}
	org := orgFromCtx(ctx)
	if org == "" {
		return ErrMissingTenant
	}
	_, err := b.q().ExecContext(ctx, `
INSERT INTO audit_logs (id, user_id, action, resource, resource_id, detail, org_id, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		m.ID, m.UserID, m.Action, m.Resource, m.ResourceID, m.Detail, org, m.CreatedAt.UTC())
	return err
}

func (b base) ListAudit(ctx context.Context, limit int) ([]*models.AuditLog, error) {
	if limit <= 0 {
		limit = 100
	}
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return []*models.AuditLog{}, nil
	}
	rows, err := b.q().QueryContext(ctx, `
SELECT id, user_id, action, resource, resource_id, detail, created_at FROM audit_logs WHERE 1=1`+clause+` ORDER BY created_at DESC LIMIT ?`, bind, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*models.AuditLog, 0)
	for rows.Next() {
		a := &models.AuditLog{}
		var resourceID, detail sql.NullString
		var createdAt string
		if err := rows.Scan(&a.ID, &a.UserID, &a.Action, &a.Resource, &resourceID, &detail, &createdAt); err != nil {
			return nil, err
		}
		a.ResourceID = resourceID.String
		a.Detail = detail.String
		a.CreatedAt = parseTime(createdAt)
		out = append(out, a)
	}
	return out, rows.Err()
}
