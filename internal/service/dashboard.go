package service

import (
	"context"

	"company-okr-system/internal/models"
	"company-okr-system/internal/pkg/okrutil"
	"company-okr-system/internal/repository"
)

// DashboardService 看板与可视化聚合视图。
type DashboardService struct {
	repo repository.Repository
}

func NewDashboardService(repo repository.Repository) *DashboardService {
	return &DashboardService{repo: repo}
}

// DashboardItem 看板条目：目标 + 负责人 + 进度 + 颜色。
type DashboardItem struct {
	*models.Objective
	OwnerName string `json:"owner_name"`
	Color     string `json:"color"`
	KRCount   int    `json:"kr_count"`
}

// CompanyDashboard 公司级看板：当前周期所有目标，按进度染色。
func (s *DashboardService) CompanyDashboard(ctx context.Context, periodID string) ([]DashboardItem, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	objs, err := s.repo.ListObjectives(ctx, periodID)
	if err != nil {
		return nil, err
	}
	return s.enrich(ctx, objs)
}

// DepartmentDashboard 部门级看板：某团队（含全部子团队）下所有目标。
func (s *DashboardService) DepartmentDashboard(ctx context.Context, periodID, teamID string) ([]DashboardItem, error) {
	objs, err := s.repo.ListObjectives(ctx, periodID)
	if err != nil {
		return nil, err
	}
	// 取全部团队，递归收集 teamID 及其后代子团队 id 集合。
	teams, err := s.repo.ListTeams(ctx)
	if err != nil {
		return nil, err
	}
	subset := make(map[string]struct{})
	for _, id := range CollectSubtree(teamID, teams) {
		subset[id] = struct{}{}
	}
	var filtered []*models.Objective
	for _, o := range objs {
		if o.TeamID != nil {
			if _, ok := subset[*o.TeamID]; ok {
				filtered = append(filtered, o)
			}
		}
	}
	return s.enrich(ctx, filtered)
}

// MyDashboard 个人看板：某用户负责的目标。
func (s *DashboardService) MyDashboard(ctx context.Context, periodID, userID string) ([]DashboardItem, error) {
	objs, err := s.repo.ListObjectives(ctx, periodID)
	if err != nil {
		return nil, err
	}
	var mine []*models.Objective
	for _, o := range objs {
		if o.OwnerID == userID {
			mine = append(mine, o)
		}
	}
	return s.enrich(ctx, mine)
}

// enrich 补充数据（负责人名、KR 数）。贯通取消：逐行检查 ctx，客户端断开后立即返回 ctx.Err()。
func (s *DashboardService) enrich(ctx context.Context, objs []*models.Objective) ([]DashboardItem, error) {
	nameCache := make(map[string]string)
	items := make([]DashboardItem, 0, len(objs))
	for _, o := range objs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		name, ok := nameCache[o.OwnerID]
		if !ok {
			if u, err := s.repo.GetUserByID(ctx, o.OwnerID); err == nil {
				name = u.Name
			}
			nameCache[o.OwnerID] = name
		}
		krCount := 0
		if krs, err := s.repo.ListByObjective(ctx, o.ID); err == nil {
			krCount = len(krs)
		}
		items = append(items, DashboardItem{
			Objective: o,
			OwnerName: name,
			Color:     okrutil.ProgressColor(o.Progress),
			KRCount:   krCount,
		})
	}
	return items, nil
}
