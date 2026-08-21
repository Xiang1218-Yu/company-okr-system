package service

import (
	"context"
	"errors"
	"time"

	"company-okr-system/internal/models"
	"company-okr-system/internal/pkg/idutil"
	"company-okr-system/internal/repository"
)

// OrgService 组织与团队管理（公司→部门→团队）。
type OrgService struct {
	repo  repository.Repository
	audit AuditRecorder
}

func NewOrgService(repo repository.Repository, audit AuditRecorder) *OrgService {
	return &OrgService{repo: repo, audit: audit}
}

// TeamInput 创建团队入参。
type TeamInput struct {
	OrgID    string
	ParentID *string
	Name     string
	Type     string // company / department / team
}

func (in *TeamInput) Validate() error {
	if in.Name == "" {
		return errors.New("team name required")
	}
	if in.OrgID == "" {
		return errors.New("org_id required")
	}
	switch in.Type {
	case "company", "department", "team":
	default:
		return errors.New("invalid team type")
	}
	return nil
}

func (s *OrgService) CreateTeam(ctx context.Context, in TeamInput, actorUserID string) (*models.Team, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	t := &models.Team{
		ID:       idutil.NewID(),
		OrgID:    in.OrgID,
		ParentID: in.ParentID,
		Name:     in.Name,
		Type:     in.Type,
	}
	if err := s.repo.CreateTeam(ctx, t); err != nil {
		return nil, err
	}
	s.audit.Record(ctx, actorUserID, "create", "team", t.ID, t.Name)
	return t, nil
}

func (s *OrgService) ListTeams(ctx context.Context) ([]*models.Team, error) {
	return s.repo.ListTeams(ctx)
}

func (s *OrgService) GetTeam(ctx context.Context, id string) (*models.Team, error) {
	t, err := s.repo.GetTeam(ctx, id)
	if err != nil {
		return nil, mapNotFound(err)
	}
	return t, nil
}

// OrgInput 创建组织入参。
type OrgInput struct {
	Name   string
	Domain string
}

func (s *OrgService) CreateOrganization(ctx context.Context, in OrgInput, actorUserID string) (*models.Organization, error) {
	if in.Name == "" {
		return nil, errors.New("org name required")
	}
	o := &models.Organization{
		ID:        idutil.NewID(),
		Name:      in.Name,
		Domain:    in.Domain,
		CreatedBy: actorUserID,
		CreatedAt: time.Now(),
	}
	if err := s.repo.CreateOrganization(ctx, o); err != nil {
		return nil, err
	}
	s.audit.Record(ctx, actorUserID, "create", "organization", o.ID, o.Name)
	return o, nil
}

func (s *OrgService) ListOrganizations(ctx context.Context) ([]*models.Organization, error) {
	return s.repo.ListOrganizations(ctx)
}

// ListUsers 返回全部用户（供前端筛选下拉与 @提及回查）。
func (s *OrgService) ListUsers(ctx context.Context) ([]*models.User, error) {
	return s.repo.ListUsers(ctx)
}

// TeamNode 团队树节点（公司→部门→团队，按 ParentID 组装）。
type TeamNode struct {
	*models.Team
	Children []*TeamNode `json:"children"`
}

// BuildTeamTree 构建全部团队的组织树。
func (s *OrgService) BuildTeamTree(ctx context.Context) ([]*TeamNode, error) {
	all, err := s.repo.ListTeams(ctx)
	if err != nil {
		return nil, err
	}
	return buildTeamTree(all), nil
}

// buildTeamTree 在内存中按 ParentID 组装团队树。
//
// 容忍脏数据：teams.parent_id 无外键约束，删除父团队后历史子团队会暂时成为
// 孤儿（ParentID 指向不存在的结果）。此时父节点解析必然落空，必须把孤儿作为
// 根节点挂载，而不是对 nil 父节点解引用——否则单条脏数据就会 panic，让整个
// /teams/tree 请求失败。该函数纯局部状态、无共享可变数据，并发调用结果确定一致。
func buildTeamTree(all []*models.Team) []*TeamNode {
	nodes := make(map[string]*TeamNode, len(all))
	for _, t := range all {
		nodes[t.ID] = &TeamNode{Team: t, Children: []*TeamNode{}}
	}
	var roots []*TeamNode
	for _, t := range all {
		node := nodes[t.ID]
		// 无父节点：顶级，作为根挂载。
		if t.ParentID == nil {
			roots = append(roots, node)
			continue
		}
		// 自引用脏数据（自身挂在自身下）：作为根，避免自循环。
		if *t.ParentID == t.ID {
			roots = append(roots, node)
			continue
		}
		parent, ok := nodes[*t.ParentID]
		if !ok {
			// 父团队不在结果集（已删除/跨租户/历史孤儿）：作为根保留，保留其 ParentID 原值。
			roots = append(roots, node)
			continue
		}
		parent.Children = append(parent.Children, node)
	}
	return roots
}

// CollectSubtree 返回 teamID 自身及其全部后代子团队 ID 集合（含 teamID 自身）。
// 供部门看板递归子团队过滤复用。
func CollectSubtree(teamID string, all []*models.Team) []string {
	byParent := make(map[string][]*models.Team)
	for _, t := range all {
		if t.ParentID != nil {
			byParent[*t.ParentID] = append(byParent[*t.ParentID], t)
		}
	}
	set := map[string]struct{}{teamID: {}}
	queue := []string{teamID}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, child := range byParent[cur] {
			if _, ok := set[child.ID]; !ok {
				set[child.ID] = struct{}{}
				queue = append(queue, child.ID)
			}
		}
	}
	out := make([]string, 0, len(set))
	for id := range set {
		out = append(out, id)
	}
	return out
}
