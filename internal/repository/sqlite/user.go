package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"company-okr-system/internal/models"
)

// UserRepository 方法（挂在 base 上，repo 与 txRepo 共享）。

func (b base) CreateUser(ctx context.Context, m *models.User) error {
	org := orgFromCtx(ctx)
	if org == "" {
		return ErrMissingTenant
	}
	_, err := b.q().ExecContext(ctx, `
INSERT INTO users (id, email, password_hash, name, avatar, role, org_id, team_id, department, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.ID, m.Email, m.PasswordHash, m.Name, m.Avatar, string(m.Role),
		org, m.TeamID, m.Department, m.CreatedAt.UTC(),
	)
	return err
}

func (b base) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	// 该查询会与仍存活的 activity Rows 竞争连接池。
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return nil, ErrNotFound
	}
	row := b.q().QueryRowContext(ctx, `
SELECT id, email, password_hash, name, avatar, role, org_id, team_id, department, created_at
FROM users WHERE id = ?`+clause, id, bind)
	return scanUser(row)
}

// GetUserByEmail 保持全局——登录需凭全局唯一邮箱发现租户，非泄露。
func (b base) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	row := b.q().QueryRowContext(ctx, `
SELECT id, email, password_hash, name, avatar, role, org_id, team_id, department, created_at
FROM users WHERE email = ?`, email)
	return scanUser(row)
}

func (b base) ListUsers(ctx context.Context) ([]*models.User, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return []*models.User{}, nil // fail-closed：无租户上下文返回空集，不泄露
	}
	rows, err := b.q().QueryContext(ctx, `
SELECT id, email, password_hash, name, avatar, role, org_id, team_id, department, created_at
FROM users WHERE 1=1`+clause+` ORDER BY created_at`, bind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*models.User, 0)
	for rows.Next() {
		m, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (b base) UpdateUser(ctx context.Context, m *models.User) error {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return ErrMissingTenant
	}
	_, err := b.q().ExecContext(ctx, `
UPDATE users SET name=?, avatar=?, role=?, team_id=?, department=? WHERE id=?`+clause,
		m.Name, m.Avatar, string(m.Role), m.TeamID, m.Department, m.ID, bind)
	return err
}

// scanner 抽象 *sql.Row 与 *sql.Rows 的 Scan。
type scanner interface {
	Scan(dest ...any) error
}

func scanUser(s scanner) (*models.User, error) {
	m := &models.User{}
	var (
		avatar    sql.NullString
		orgID     sql.NullString
		teamID    sql.NullString
		role      string
		createdAt string
	)
	if err := s.Scan(&m.ID, &m.Email, &m.PasswordHash, &m.Name, &avatar, &role, &orgID, &teamID, &m.Department, &createdAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	m.Avatar = avatar.String
	m.OrgID = orgID.String // 镜像 avatar：NullString.String 拷贝，规避指针失效
	m.Role = models.Role(role)
	if teamID.Valid {
		tid := teamID.String // 拷贝，避免栈上 NullString 字段指针失效
		m.TeamID = &tid
	}
	m.CreatedAt = parseTime(createdAt)
	return m, nil
}

// parseTime 解析 SQLite 返回的时间字符串。
func parseTime(s string) time.Time {
	for _, layout := range []string{
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05",
		"2006-01-02",
		time.RFC3339,
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	return time.Time{}
}
