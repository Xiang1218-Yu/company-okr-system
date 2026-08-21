package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"company-okr-system/internal/models"
	"company-okr-system/internal/tenantctx"
)

// --- Team ---

func (b base) CreateTeam(ctx context.Context, m *models.Team) error {
	_, err := b.q().ExecContext(ctx, `
INSERT INTO teams (id, org_id, parent_id, name, type) VALUES (?, ?, ?, ?, ?)`,
		m.ID, m.OrgID, m.ParentID, m.Name, m.Type)
	return err
}

func (b base) GetTeam(ctx context.Context, id string) (*models.Team, error) {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return nil, ErrNotFound
	}
	row := b.q().QueryRowContext(ctx, `
SELECT id, org_id, parent_id, name, type FROM teams WHERE id = ?`+clause, id, bind)
	m := &models.Team{}
	var parentID sql.NullString
	if err := row.Scan(&m.ID, &m.OrgID, &parentID, &m.Name, &m.Type); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if parentID.Valid {
		pid := parentID.String // 拷贝，避免 NullString 地址复用导致指针串值
		m.ParentID = &pid
	}
	return m, nil
}

func (b base) ListTeamsByParent(ctx context.Context, parentID string) ([]*models.Team, error) {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return []*models.Team{}, nil
	}
	rows, err := b.q().QueryContext(ctx, `SELECT id, org_id, parent_id, name, type FROM teams WHERE parent_id = ?`+clause+` ORDER BY name`, parentID, bind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*models.Team, 0)
	for rows.Next() {
		m := &models.Team{}
		var pid sql.NullString
		if err := rows.Scan(&m.ID, &m.OrgID, &pid, &m.Name, &m.Type); err != nil {
			return nil, err
		}
		if pid.Valid {
			x := pid.String
			m.ParentID = &x
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (b base) ListTeams(ctx context.Context) ([]*models.Team, error) {
	clause, bind, ok := orgClause(ctx)
	if !ok {
		return []*models.Team{}, nil
	}
	rows, err := b.q().QueryContext(ctx, `SELECT id, org_id, parent_id, name, type FROM teams WHERE 1=1`+clause+` ORDER BY name`, bind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*models.Team, 0)
	for rows.Next() {
		m := &models.Team{}
		var parentID sql.NullString
		if err := rows.Scan(&m.ID, &m.OrgID, &parentID, &m.Name, &m.Type); err != nil {
			return nil, err
		}
		if parentID.Valid {
			pid := parentID.String // 拷贝，避免 NullString 地址复用导致指针串值
			m.ParentID = &pid
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// --- Organization ---

func (b base) CreateOrganization(ctx context.Context, m *models.Organization) error {
	_, err := b.q().ExecContext(ctx, `
INSERT INTO organizations (id, name, domain, created_by, created_at) VALUES (?, ?, ?, ?, ?)`,
		m.ID, m.Name, m.Domain, m.CreatedBy, m.CreatedAt.UTC())
	return err
}

// scanOrg 扫描 organizations 单行（domain/created_by 可空）。
func scanOrg(s scanner) (*models.Organization, error) {
	m := &models.Organization{}
	var domain, createdBy sql.NullString
	var createdAt string
	if err := s.Scan(&m.ID, &m.Name, &domain, &createdBy, &createdAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	m.Domain = domain.String
	m.CreatedBy = createdBy.String
	m.CreatedAt = parseTime(createdAt)
	return m, nil
}

// ListOrganizations org-scoped：仅返回当前租户组织。
func (b base) ListOrganizations(ctx context.Context) ([]*models.Organization, error) {
	org, has := tenantctx.OrgFrom(ctx)
	if !has || tenantctx.IsSystem(ctx) {
		// 非 System 且无 org：fail-closed 返回空；System 走 ListAllOrganizations。
		if !tenantctx.IsSystem(ctx) {
			return []*models.Organization{}, nil
		}
	}
	if !tenantctx.IsSystem(ctx) {
		row := b.q().QueryRowContext(ctx, `SELECT id, name, domain, created_by, created_at FROM organizations WHERE id = ?`, org)
		o, err := scanOrg(row)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				return []*models.Organization{}, nil
			}
			return nil, err
		}
		return []*models.Organization{o}, nil
	}
	return b.ListAllOrganizations(ctx)
}

// ListAllOrganizations System 旁路：返回全部组织（调度器遍历租户用）。
func (b base) ListAllOrganizations(ctx context.Context) ([]*models.Organization, error) {
	rows, err := b.q().QueryContext(ctx, `SELECT id, name, domain, created_by, created_at FROM organizations ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*models.Organization, 0)
	for rows.Next() {
		o, err := scanOrg(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func (b base) GetOrganizationByID(ctx context.Context, id string) (*models.Organization, error) {
	row := b.q().QueryRowContext(ctx, `SELECT id, name, domain, created_by, created_at FROM organizations WHERE id = ?`, id)
	return scanOrg(row)
}

// GetOrganizationByDomain 全局按邮箱域名发现租户（登录/注册路径，不按 ctx 过滤）。
func (b base) GetOrganizationByDomain(ctx context.Context, domain string) (*models.Organization, error) {
	row := b.q().QueryRowContext(ctx, `SELECT id, name, domain, created_by, created_at FROM organizations WHERE domain IS NOT NULL AND LOWER(domain) = LOWER(?) LIMIT 1`, domain)
	return scanOrg(row)
}
