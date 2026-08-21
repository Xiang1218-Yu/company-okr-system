package service

import (
	"context"
	"errors"
	"time"

	"company-okr-system/internal/models"
	"company-okr-system/internal/pkg/idutil"
	"company-okr-system/internal/pkg/okrutil"
	"company-okr-system/internal/repository"
)

type ObjectiveService struct {
	repo  repository.Repository
	audit AuditRecorder
	perms PermissionChecker
}

func NewObjectiveService(repo repository.Repository, audit AuditRecorder, perms PermissionChecker) *ObjectiveService {
	return &ObjectiveService{repo: repo, audit: audit, perms: perms}
}

// ensureCanManage 细粒度所有权校验。perms 为 nil（未注入）时放行，依赖路由级 RequireRole 兜底。
func (s *ObjectiveService) ensureCanManage(ctx context.Context, o *models.Objective, actorUserID string) error {
	if s.perms == nil {
		return nil
	}
	if s.perms.CanManageObjective(ctx, actorUserID, o) {
		return nil
	}
	return ErrPermissionDenied
}

// ObjectiveInput 创建/更新目标的入参。
type ObjectiveInput struct {
	PeriodID     string
	ParentID     *string
	OwnerID      string
	TeamID       *string
	Title        string
	Description  string
	Weight       int
	Status       string
	CustomFields map[string]string // 自定义字段（自由键值，nil/空=清空）
}

// Validate 标题长度（≤50字）与权重。
func (in *ObjectiveInput) Validate() error {
	if len([]rune(in.Title)) == 0 {
		return errors.New("title required")
	}
	if len([]rune(in.Title)) > 50 {
		return errors.New("title must be ≤50 chars")
	}
	if in.Weight < 1 || in.Weight > 100 {
		return errors.New("weight must be 1-100")
	}
	if in.PeriodID == "" || in.OwnerID == "" {
		return errors.New("period_id and owner_id required")
	}
	return nil
}

// validateParent 校验父子关系必须落在同一周期内（跨周期父目标不应持久化）。
//   - parentID 为 nil：顶级目标，放行。
//   - 父目标不存在或不可见（跨租户）：拒绝。
//   - 父目标周期 ≠ 当前目标周期：拒绝。
//
// 自引用防环在调用方（Create/Update）用目标自身 ID 比对处理，不在此处。
func (s *ObjectiveService) validateParent(ctx context.Context, periodID string, parentID *string) error {
	if parentID == nil {
		return nil
	}
	parentPeriod, err := s.repo.GetObjectivePeriod(ctx, *parentID)
	if err != nil {
		return ErrInvalidObjectiveParent
	}
	if parentPeriod != periodID {
		return ErrInvalidObjectiveParent
	}
	return nil
}

func (s *ObjectiveService) Create(ctx context.Context, in ObjectiveInput, actorUserID string) (*models.Objective, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if err := s.validateParent(ctx, in.PeriodID, in.ParentID); err != nil {
		return nil, err
	}
	status := in.Status
	if status == "" {
		status = "active"
	}
	o := &models.Objective{
		ID:          idutil.NewID(),
		PeriodID:    in.PeriodID,
		ParentID:    in.ParentID,
		OwnerID:     in.OwnerID,
		TeamID:      in.TeamID,
		Title:       in.Title,
		Description: in.Description,
		Weight:      in.Weight,
		Status:      status,
		Progress:    0,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	// 原子写目标+自定义字段。失败回滚，避免目标已建但字段未写的半成品。
	if err := s.repo.WithinTx(ctx, func(r repository.Repository) error {
		if err := r.CreateObjective(ctx, o); err != nil {
			return err
		}
		return r.SetFields(ctx, o.ID, in.CustomFields)
	}); err != nil {
		return nil, mapObjectiveErr(err)
	}
	s.audit.Record(ctx, actorUserID, "create", "objective", o.ID, o.Title)
	return o, nil
}

func (s *ObjectiveService) Get(ctx context.Context, id string) (*models.Objective, error) {
	o, err := s.repo.GetObjective(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return o, nil
}

// GetWithFields 返回目标及其自定义字段（供 GET /objectives/:id）。
func (s *ObjectiveService) GetWithFields(ctx context.Context, id string) (*ObjectiveView, error) {
	o, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	fields, err := s.repo.ListFields(ctx, id)
	if err != nil {
		return nil, err
	}
	return &ObjectiveView{Objective: o, CustomFields: fields}, nil
}

// ListFields 返回目标自定义字段（供 handler/tree 按需加载）。
func (s *ObjectiveService) ListFields(ctx context.Context, id string) (map[string]string, error) {
	return s.repo.ListFields(ctx, id)
}

func (s *ObjectiveService) Update(ctx context.Context, id string, in ObjectiveInput, actorUserID string) (*models.Objective, error) {
	o, err := s.repo.GetObjective(ctx, id)
	if err != nil {
		return nil, mapNotFound(err)
	}
	if err := s.ensureCanManage(ctx, o, actorUserID); err != nil {
		return nil, err
	}
	// 自引用（把自己当父）防环：period 不可变，等价把自身设为同周期父目标，拒绝。
	if in.ParentID != nil && *in.ParentID == id {
		return nil, ErrInvalidObjectiveParent
	}
	// 周期不可变：按目标所属周期校验新父目标，确保仍同周期（跨周期父关系不可持久化）。
	if err := s.validateParent(ctx, o.PeriodID, in.ParentID); err != nil {
		return nil, err
	}
	if in.Title != "" {
		if len([]rune(in.Title)) > 50 {
			return nil, errors.New("title must be ≤50 chars")
		}
		o.Title = in.Title
	}
	o.Description = in.Description
	o.Weight = in.Weight
	o.Status = in.Status
	o.ParentID = in.ParentID
	o.OwnerID = in.OwnerID
	o.TeamID = in.TeamID
	o.UpdatedAt = time.Now()
	// 原子更新目标+替换自定义字段。
	if err := s.repo.WithinTx(ctx, func(r repository.Repository) error {
		if err := r.UpdateObjective(ctx, o); err != nil {
			return err
		}
		return r.SetFields(ctx, o.ID, in.CustomFields)
	}); err != nil {
		return nil, mapObjectiveErr(err)
	}
	s.audit.Record(ctx, actorUserID, "update", "objective", o.ID, "")
	return o, nil
}

func (s *ObjectiveService) Delete(ctx context.Context, id, actorUserID string) error {
	// 先取目标用于权限判定与审计上下文（否则无对象可授权）。
	o, err := s.repo.GetObjective(ctx, id)
	if err != nil {
		return mapNotFound(err)
	}
	if err := s.ensureCanManage(ctx, o, actorUserID); err != nil {
		return err
	}
	if err := s.repo.DeleteObjective(ctx, id); err != nil {
		return err
	}
	s.audit.Record(ctx, actorUserID, "delete", "objective", id, "")
	return nil
}

// ObjectiveFilter 目标筛选条件。空串字段表示不限制。
type ObjectiveFilter struct {
	OwnerID string
	TeamID  string
	Status  string
}

// List 按周期列出目标，支持按负责人/团队/状态筛选（内存过滤，数据量小）。
func (s *ObjectiveService) List(ctx context.Context, periodID string, filter ObjectiveFilter) ([]*models.Objective, error) {
	objs, err := s.repo.ListObjectives(ctx, periodID)
	if err != nil {
		return nil, err
	}
	out := make([]*models.Objective, 0, len(objs))
	for _, o := range objs {
		if filter.OwnerID != "" && o.OwnerID != filter.OwnerID {
			continue
		}
		if filter.TeamID != "" && (o.TeamID == nil || *o.TeamID != filter.TeamID) {
			continue
		}
		if filter.Status != "" && o.Status != filter.Status {
			continue
		}
		out = append(out, o)
	}
	return out, nil
}

// ObjectiveNode 目标树节点（含 KR、子目标、自定义字段）。
type ObjectiveNode struct {
	*models.Objective
	OwnerName    string              `json:"owner_name"`
	CustomFields map[string]string   `json:"custom_fields,omitempty"`
	KRs          []*models.KeyResult `json:"key_results"`
	Children     []*ObjectiveNode    `json:"children"`
}

// ObjectiveView 目标+自定义字段的响应视图（供 GET 单条/列表）。
type ObjectiveView struct {
	*models.Objective
	CustomFields map[string]string `json:"custom_fields,omitempty"`
}

// BuildTree 构建某周期的目标对齐树（缩进层级）。
func (s *ObjectiveService) BuildTree(ctx context.Context, periodID string) ([]*ObjectiveNode, error) {
	all, err := s.repo.ListObjectives(ctx, periodID)
	if err != nil {
		return nil, err
	}
	// 预加载每个目标的 KR 与自定义字段
	krMap := make(map[string][]*models.KeyResult)
	fieldMap := make(map[string]map[string]string)
	for _, o := range all {
		krs, err := s.repo.ListByObjective(ctx, o.ID)
		if err != nil {
			return nil, err
		}
		krMap[o.ID] = krs
		fields, err := s.repo.ListFields(ctx, o.ID)
		if err != nil {
			return nil, err
		}
		fieldMap[o.ID] = fields
	}
	// 用户名缓存
	nameCache := make(map[string]string)
	getName := func(uid string) string {
		if n, ok := nameCache[uid]; ok {
			return n
		}
		if u, err := s.repo.GetUserByID(ctx, uid); err == nil {
			nameCache[uid] = u.Name
			return u.Name
		}
		return ""
	}

	nodes := make(map[string]*ObjectiveNode)
	for _, o := range all {
		nodes[o.ID] = &ObjectiveNode{
			Objective:    o,
			OwnerName:    getName(o.OwnerID),
			CustomFields: fieldMap[o.ID],
			KRs:          krMap[o.ID],
			Children:     []*ObjectiveNode{},
		}
	}
	var roots []*ObjectiveNode
	for _, o := range all {
		node := nodes[o.ID]
		if o.ParentID != nil {
			if parent, ok := nodes[*o.ParentID]; ok {
				parent.Children = append(parent.Children, node)
				continue
			}
		}
		roots = append(roots, node)
	}
	return roots, nil
}

// ListWithFields 按周期列出目标并附带自定义字段（供 GET /objectives）。
func (s *ObjectiveService) ListWithFields(ctx context.Context, periodID string, filter ObjectiveFilter) ([]*ObjectiveView, error) {
	objs, err := s.List(ctx, periodID, filter)
	if err != nil {
		return nil, err
	}
	out := make([]*ObjectiveView, 0, len(objs))
	for _, o := range objs {
		fields, err := s.repo.ListFields(ctx, o.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, &ObjectiveView{Objective: o, CustomFields: fields})
	}
	return out, nil
}

// ReaggregateProgress 用 KR 加权重新计算目标进度并落库。
func (s *ObjectiveService) ReaggregateProgress(ctx context.Context, objectiveID string) error {
	krs, err := s.repo.ListByObjective(ctx, objectiveID)
	if err != nil {
		return err
	}
	weights := make([]int, 0, len(krs))
	progresses := make([]float64, 0, len(krs))
	for _, kr := range krs {
		weights = append(weights, kr.Weight)
		progresses = append(progresses, kr.Progress)
	}
	p := okrutil.ComputeObjectiveProgress(weights, progresses)
	if err := s.repo.UpdateObjectiveProgress(ctx, objectiveID, p); err != nil {
		return err
	}
	// 向上递归更新父目标
	o, err := s.repo.GetObjective(ctx, objectiveID)
	if err == nil && o.ParentID != nil {
		return s.ReaggregateProgress(ctx, *o.ParentID)
	}
	return nil
}

func mapNotFound(err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return ErrNotFound
	}
	return err
}

// mapObjectiveErr 映射仓储层目标写入错误为领域错误：
//   - ErrCrossPeriodParent（仓储兜底拒绝跨周期父子关系，含父目标不存在/跨租户）→ ErrInvalidObjectiveParent
//
// 让 handler 统一按 ErrInvalidObjectiveParent 返回 400，而非泄漏为 500。
// 注意：当前目标自身不存在不在此处发生（Update 已前置 GetObjective 映射 ErrNotFound）。
func mapObjectiveErr(err error) error {
	if errors.Is(err, repository.ErrCrossPeriodParent) {
		return ErrInvalidObjectiveParent
	}
	return err
}
