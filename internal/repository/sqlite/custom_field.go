package sqlite

import (
	"context"
)

// custom_field.go — Objective 自定义字段（自由键值）持久化。org_id 做租户隔离。

// SetFields 整表替换某目标的全部自定义字段（delete+insert）。空 map 清空该目标所有字段。
// 依赖 DB SetMaxOpenConns(1) 的串行写保证 delete+insert 间无并发；多字段写应包在 service 层 WithinTx 内。
func (b base) SetFields(ctx context.Context, objectiveID string, fields map[string]string) error {
	org := orgFromCtx(ctx)
	if org == "" {
		return ErrMissingTenant
	}
	if _, err := b.q().ExecContext(ctx,
		`DELETE FROM objective_custom_fields WHERE objective_id = ? AND org_id = ?`, objectiveID, org); err != nil {
		return err
	}
	for k, v := range fields {
		if k == "" {
			continue
		}
		if _, err := b.q().ExecContext(ctx, `
INSERT INTO objective_custom_fields (id, objective_id, org_id, field_key, field_value, created_at)
VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP)`,
			newID(), objectiveID, org, k, v); err != nil {
			return err
		}
	}
	return nil
}

// ListFields 返回某目标的自定义字段（field_key→value，重复 key 后写覆盖）。
func (b base) ListFields(ctx context.Context, objectiveID string) (map[string]string, error) {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return map[string]string{}, nil
	}
	rows, err := b.q().QueryContext(ctx,
		`SELECT field_key, field_value FROM objective_custom_fields WHERE objective_id = ?`+clause+` ORDER BY created_at`, objectiveID, bind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}

// DeleteFields 删除某目标的全部自定义字段。
func (b base) DeleteFields(ctx context.Context, objectiveID string) error {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return ErrMissingTenant
	}
	_, err := b.q().ExecContext(ctx, `DELETE FROM objective_custom_fields WHERE objective_id = ?`+clause, objectiveID, bind)
	return err
}
