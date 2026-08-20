package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"company-okr-system/internal/models"
	"company-okr-system/internal/pkg/idutil"
	"company-okr-system/internal/pkg/okrutil"
	"company-okr-system/internal/repository"
)

type KeyResultService struct {
	repo     repository.Repository
	audit    AuditRecorder
	notifier Notifier
	perms    PermissionChecker
}

func NewKeyResultService(repo repository.Repository, audit AuditRecorder, notifier Notifier, perms PermissionChecker) *KeyResultService {
	if notifier == nil {
		notifier = NoopNotifier{}
	}
	return &KeyResultService{repo: repo, audit: audit, notifier: notifier, perms: perms}
}

// canManageObjective 细粒度所有权校验（针对 KR 的父目标）。perms 为 nil 时放行。
func (s *KeyResultService) canManageObjective(ctx context.Context, o *models.Objective, actorUserID string) error {
	if s.perms == nil {
		return nil
	}
	if s.perms.CanManageObjective(ctx, actorUserID, o) {
		return nil
	}
	return ErrPermissionDenied
}

// KRInput 创建/更新 KR 入参。
type KRInput struct {
	ObjectiveID  string
	Title        string
	InitialValue float64
	CurrentValue float64
	TargetValue  float64
	Weight       int
	Unit         string
}

func (in *KRInput) Validate() error {
	if len([]rune(in.Title)) == 0 {
		return errors.New("kr title required")
	}
	if len([]rune(in.Title)) > 30 {
		return errors.New("kr title must be ≤30 chars")
	}
	if in.Weight < 1 || in.Weight > 100 {
		return errors.New("weight must be 1-100")
	}
	if in.ObjectiveID == "" {
		return errors.New("objective_id required")
	}
	return nil
}

func (s *KeyResultService) Create(ctx context.Context, in KRInput, actorUserID string) (*models.KeyResult, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	// 校验对父目标的写权限
	o, err := s.repo.GetObjective(ctx, in.ObjectiveID)
	if err != nil {
		return nil, mapNotFound(err)
	}
	if err := s.canManageObjective(ctx, o, actorUserID); err != nil {
		return nil, err
	}
	p := okrutil.ComputeKRProgress(in.InitialValue, in.CurrentValue, in.TargetValue)
	kr := &models.KeyResult{
		ID:           idutil.NewID(),
		ObjectiveID:  in.ObjectiveID,
		Title:        in.Title,
		InitialValue: in.InitialValue,
		CurrentValue: in.CurrentValue,
		TargetValue:  in.TargetValue,
		Weight:       in.Weight,
		Progress:     p,
		Unit:         in.Unit,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if err := s.repo.CreateKeyResult(ctx, kr); err != nil {
		return nil, err
	}
	// 重新聚合父目标进度
	if err := s.reaggregate(ctx, kr.ObjectiveID); err != nil {
		return nil, err
	}
	s.audit.Record(ctx, actorUserID, "create", "key_result", kr.ID, kr.Title)
	return kr, nil
}

func (s *KeyResultService) Update(ctx context.Context, id string, in KRInput, actorUserID string) (*models.KeyResult, error) {
	kr, err := s.repo.GetKeyResult(ctx, id)
	if err != nil {
		return nil, mapNotFound(err)
	}
	// 校验对父目标的写权限
	o, err := s.repo.GetObjective(ctx, kr.ObjectiveID)
	if err != nil {
		return nil, mapNotFound(err)
	}
	if err := s.canManageObjective(ctx, o, actorUserID); err != nil {
		return nil, err
	}
	if in.Title != "" {
		kr.Title = in.Title
	}
	kr.InitialValue = in.InitialValue
	kr.TargetValue = in.TargetValue
	kr.Weight = in.Weight
	kr.Unit = in.Unit
	kr.Progress = okrutil.ComputeKRProgress(kr.InitialValue, kr.CurrentValue, kr.TargetValue)
	kr.UpdatedAt = time.Now()
	if err := s.repo.UpdateKeyResult(ctx, kr); err != nil {
		return nil, err
	}
	if err := s.reaggregate(ctx, kr.ObjectiveID); err != nil {
		return nil, err
	}
	s.audit.Record(ctx, actorUserID, "update", "key_result", kr.ID, "")
	return kr, nil
}

// ProgressUpdate 单条进度更新。
type ProgressUpdate struct {
	Value float64
	Note  string
}

// UpdateProgress 更新 KR 当前值，记录历史，重算进度并通知。
func (s *KeyResultService) UpdateProgress(ctx context.Context, id string, in ProgressUpdate, actorUserID string) (*models.KeyResult, error) {
	kr, err := s.repo.GetKeyResult(ctx, id)
	if err != nil {
		return nil, mapNotFound(err)
	}
	// 校验对父目标的写权限
	o, err := s.repo.GetObjective(ctx, kr.ObjectiveID)
	if err != nil {
		return nil, mapNotFound(err)
	}
	if err := s.canManageObjective(ctx, o, actorUserID); err != nil {
		return nil, err
	}
	kr.CurrentValue = in.Value
	kr.Progress = okrutil.ComputeKRProgress(kr.InitialValue, in.Value, kr.TargetValue)
	kr.UpdatedAt = time.Now()
	if err := s.repo.UpdateKRProgress(ctx, id, in.Value, kr.Progress); err != nil {
		return nil, err
	}
	// 记录更新历史
	_ = s.repo.CreateKRUpdate(ctx, &models.KRUpdate{
		ID:        idutil.NewID(),
		KRID:      id,
		UserID:     actorUserID,
		Value:     in.Value,
		Note:      in.Note,
		CreatedAt: time.Now(),
	})
	// 重算父目标进度
	if err := s.reaggregate(ctx, kr.ObjectiveID); err != nil {
		return nil, err
	}
	// 通知关注者
	s.notifier.NotifyKRUpdate(ctx, id, in.Value)
	s.audit.Record(ctx, actorUserID, "update", "key_result", id, "progress")
	return kr, nil
}

// BatchUpdate 批量更新多个 KR 进度。
// 原子性约束：同一批 KR 的当前值、更新历史、受影响目标及其所有上级目标的聚合进度，
// 必须在同一个事务内一起成功；任一步失败则整体回滚，不留下可见的部分结果。
//
// 流程：
//  1. 事务外预校验：取每个 KR 及其父目标，逐个判权限，收集受影响 objective_id 去重。
//  2. 事务内：更新进度 + 写历史，随后递归重算各受影响目标及其上级目标的聚合进度。
//     任一步出错，事务回滚，KR 值/历史/聚合进度均不落地。
//  3. 事务提交后：汇总审计 + 逐条推送通知（副作用，与持久化一致性无关，放最后）。
func (s *KeyResultService) BatchUpdate(ctx context.Context, updates map[string]ProgressUpdate, actorUserID string) error {
	// 1) 事务外预校验：取每个 KR 及其父目标，逐个判权限，收集受影响 objective_id 去重。
	affected := make(map[string]struct{}, len(updates))
	for krID := range updates {
		kr, err := s.repo.GetKeyResult(ctx, krID)
		if err != nil {
			return mapNotFound(err)
		}
		o, err := s.repo.GetObjective(ctx, kr.ObjectiveID)
		if err != nil {
			return mapNotFound(err)
		}
		if err := s.canManageObjective(ctx, o, actorUserID); err != nil {
			return err
		}
		affected[kr.ObjectiveID] = struct{}{}
	}
	// 2) 事务内：更新进度 + 写历史 + 重算聚合进度（含向上递归）。任一步失败整体回滚。
	if err := s.repo.WithinTx(ctx, func(r repository.Repository) error {
		for krID, up := range updates {
			kr, err := r.GetKeyResult(ctx, krID)
			if err != nil {
				return err
			}
			kr.CurrentValue = up.Value
			kr.Progress = okrutil.ComputeKRProgress(kr.InitialValue, up.Value, kr.TargetValue)
			if err := r.UpdateKRProgress(ctx, krID, up.Value, kr.Progress); err != nil {
				return err
			}
			_ = r.CreateKRUpdate(ctx, &models.KRUpdate{
				ID: idutil.NewID(), KRID: krID, UserID: actorUserID,
				Value: up.Value, Note: up.Note, CreatedAt: time.Now(),
			})
		}
		// 重算受影响目标及其所有上级目标的聚合进度。父目标可能被多条 KR 共享，
		// 用 done 去重避免对同一目标重复重算。
		done := make(map[string]struct{}, len(affected))
		for objID := range affected {
			if err := reaggregateProgress(ctx, r, objID, done); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	// 3) 事务提交后：汇总审计 + 逐条推送通知（仅副作用，失败不影响一致性）。
	s.audit.Record(ctx, actorUserID, "batch_update", "key_result", "", fmt.Sprintf("%d krs", len(updates)))
	for krID, up := range updates {
		s.notifier.NotifyKRUpdate(ctx, krID, up.Value)
	}
	return nil
}

// Delete 删除 KR 并重算父目标进度。
func (s *KeyResultService) Delete(ctx context.Context, id, actorUserID string) error {
	kr, err := s.repo.GetKeyResult(ctx, id)
	if err != nil {
		return mapNotFound(err)
	}
	o, err := s.repo.GetObjective(ctx, kr.ObjectiveID)
	if err != nil {
		return mapNotFound(err)
	}
	if err := s.canManageObjective(ctx, o, actorUserID); err != nil {
		return err
	}
	if err := s.repo.DeleteKeyResult(ctx, id); err != nil {
		return err
	}
	if err := s.reaggregate(ctx, kr.ObjectiveID); err != nil {
		return err
	}
	s.audit.Record(ctx, actorUserID, "delete", "key_result", id, kr.Title)
	return nil
}

// History 返回 KR 进度历史曲线（按天，最近 N 天）。
func (s *KeyResultService) History(ctx context.Context, id string, days int) ([]*models.KRUpdate, error) {
	if days <= 0 {
		days = 30
	}
	since := time.Now().AddDate(0, 0, -days)
	return s.repo.ListByKR(ctx, id, since)
}

// WeeklyPoint 按周聚合的进度点：取该周最后一条更新记录的值。
type WeeklyPoint struct {
	WeekStart time.Time `json:"week_start"`
	Value     float64   `json:"value"`
	Note      string    `json:"note"`
}

// HistoryWeekly 返回 KR 进度按周聚合的历史（最近 N 周，按周一分桶，取该周最后一条记录的值）。
func (s *KeyResultService) HistoryWeekly(ctx context.Context, id string, weeks int) ([]WeeklyPoint, error) {
	if weeks <= 0 {
		weeks = 12
	}
	since := time.Now().AddDate(0, 0, -weeks*7)
	hist, err := s.repo.ListByKR(ctx, id, since)
	if err != nil {
		return nil, err
	}
	// 按周一 0 点分桶；同一周保留最后一条。
	buckets := make(map[int64]WeeklyPoint)
	var order []int64
	mondayOf := func(t time.Time) time.Time {
		// 以本地时间周一为周起点
		wd := int(t.Weekday())
		if wd == 0 { // Sunday
			wd = 7
		}
		return time.Date(t.Year(), t.Month(), t.Day()-wd+1, 0, 0, 0, 0, t.Location())
	}
	for _, h := range hist {
		ws := mondayOf(h.CreatedAt)
		key := ws.Unix()
		if _, ok := buckets[key]; !ok {
			order = append(order, key)
		}
		buckets[key] = WeeklyPoint{WeekStart: ws, Value: h.Value, Note: h.Note}
	}
	// 按时间升序输出
	out := make([]WeeklyPoint, 0, len(order))
	sort.Slice(order, func(i, j int) bool { return order[i] < order[j] })
	for _, k := range order {
		out = append(out, buckets[k])
	}
	return out, nil
}

// ListByObjective 列出某目标的全部 KR。
func (s *KeyResultService) ListByObjective(ctx context.Context, objectiveID string) ([]*models.KeyResult, error) {
	return s.repo.ListByObjective(ctx, objectiveID)
}

// reaggregate 重算父目标进度（向上递归），作用于默认 repository（非事务场景）。
func (s *KeyResultService) reaggregate(ctx context.Context, objectiveID string) error {
	return reaggregateProgress(ctx, s.repo, objectiveID, nil)
}

// reaggregateProgress 重算目标进度并向上递归到顶级目标，所有读写都经 repo 完成。
// 传入事务化 repo 时，聚合随事务一起提交/回滚；done 用于跨目标去重（同一父目标被多条
// KR 共享时只重算一次）。重算用 KR 权重加权，无 KR 返回 0。
func reaggregateProgress(ctx context.Context, repo repository.Repository, objectiveID string, done map[string]struct{}) error {
	if done != nil {
		if _, ok := done[objectiveID]; ok {
			return nil
		}
		done[objectiveID] = struct{}{}
	}
	krs, err := repo.ListByObjective(ctx, objectiveID)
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
	if err := repo.UpdateObjectiveProgress(ctx, objectiveID, p); err != nil {
		return err
	}
	o, err := repo.GetObjective(ctx, objectiveID)
	if err == nil && o.ParentID != nil {
		return reaggregateProgress(ctx, repo, *o.ParentID, done)
	}
	return nil
}
