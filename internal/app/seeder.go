package app

import (
	"context"
	"time"

	"company-okr-system/internal/models"
	"company-okr-system/internal/pkg/authutil"
	"company-okr-system/internal/pkg/idutil"
	"company-okr-system/internal/repository"
	"company-okr-system/internal/tenantctx"
)

// Seeder 首次启动时植入种子数据：组织、团队、管理员、默认周期。
type Seeder struct {
	repo repository.Repository
}

func NewSeeder(repo repository.Repository) *Seeder { return &Seeder{repo: repo} }

// SeedIfEmpty 当无用户时植入示例数据。单一职责：初始化演示数据。
func (s *Seeder) SeedIfEmpty(ctx context.Context) error {
	// 空探针必须 System 旁路——ListUsers 已 org-scoped，否则无 org 返回空导致每次启动重复播种。
	users, err := s.repo.ListUsers(tenantctx.WithSystem(ctx))
	if err != nil {
		return err
	}
	if len(users) > 0 {
		return nil // 已有数据，跳过
	}
	// 植入全程注入租户上下文，使 team/user/period 正确写入 org_id。
	hash, err := authutil.HashPassword("admin123")
	if err != nil {
		return err
	}
	orgID := idutil.NewID()
	ctx = tenantctx.WithOrg(ctx, orgID)
	if err := s.repo.CreateOrganization(ctx, &models.Organization{
		ID: orgID, Name: "Acme 公司", Domain: "acme.com", CreatedBy: "", CreatedAt: time.Now(),
	}); err != nil {
		return err
	}
	deptID := idutil.NewID()
	if err := s.repo.CreateTeam(ctx, &models.Team{
		ID: deptID, OrgID: orgID, Name: "研发部", Type: "department",
	}); err != nil {
		return err
	}
	teamID := idutil.NewID()
	if err := s.repo.CreateTeam(ctx, &models.Team{
		ID: teamID, OrgID: orgID, ParentID: &deptID, Name: "基础架构团队", Type: "team",
	}); err != nil {
		return err
	}
	adminID := idutil.NewID()
	if err := s.repo.CreateUser(ctx, &models.User{
		ID: adminID, Email: "admin@acme.com", PasswordHash: hash,
		Name: "管理员", Role: models.RoleAdmin, OrgID: orgID, TeamID: &teamID,
		Department: "研发部", CreatedAt: time.Now(),
	}); err != nil {
		return err
	}
	// 默认当前周期
	periodID := idutil.NewID()
	if err := s.repo.WithinTx(ctx, func(r repository.Repository) error {
		if err := r.CreatePeriod(ctx, &models.Period{
			ID: periodID, Name: "Q3 2026",
			StartDate: time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC),
			EndDate:   time.Date(2026, 9, 30, 0, 0, 0, 0, time.UTC),
			IsCurrent: true, Status: "active", CreatedAt: time.Now(),
		}); err != nil {
			return err
		}
		return r.SetCurrentPeriod(ctx, periodID)
	}); err != nil {
		return err
	}
	return nil
}

// GetAdmin 返回种子管理员（用于测试）。未找到返回 repository.ErrNotFound。
func (s *Seeder) GetAdmin(ctx context.Context) (*models.User, error) {
	u, err := s.repo.GetUserByEmail(ctx, "admin@acme.com")
	if err != nil {
		return nil, err
	}
	return u, nil
}
