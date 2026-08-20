package service

import (
	"context"
	"errors"
	"time"

	"company-okr-system/internal/models"
	"company-okr-system/internal/pkg/idutil"
	"company-okr-system/internal/repository"
)

type ReviewService struct {
	repo  repository.Repository
	audit AuditRecorder
}

func NewReviewService(repo repository.Repository, audit AuditRecorder) *ReviewService {
	return &ReviewService{repo: repo, audit: audit}
}

// SelfReviewInput 自评入参。
type SelfReviewInput struct {
	ObjectiveID string
	Score       int // 1-10
	Comment     string
}

// ManagerReviewInput 上级评分入参。
type ManagerReviewInput struct {
	ObjectiveID string
	Score       int // 1-10
	Comment     string
}

func validateScore(score int) error {
	if score < 1 || score > 10 {
		return errors.New("score must be 1-10")
	}
	return nil
}

// SubmitSelf 提交自评。
//
// 读-改-写全程包在单个事务内：自评与上级评分是同一行两列，若在事务外各自
// 取快照再整行 upsert，并发提交时会用对方提交前的旧快照覆盖整行，丢掉另一
// 方刚写入的分数与评语。事务内读取能拿到上一提交者已写入的数据，合并后再
// 写，保证两类评分都保留；最终分基于两边最新有效评分重算。
func (s *ReviewService) SubmitSelf(ctx context.Context, in SelfReviewInput, userID string) (*models.Review, error) {
	if err := validateScore(in.Score); err != nil {
		return nil, err
	}
	return s.submitReview(ctx, in.ObjectiveID, userID, "self_review", func(r *models.Review) {
		r.SelfScore = &in.Score
		r.SelfComment = in.Comment
	})
}

// SubmitManager 提交上级评分。并发安全说明同 SubmitSelf。
func (s *ReviewService) SubmitManager(ctx context.Context, in ManagerReviewInput, userID string) (*models.Review, error) {
	if err := validateScore(in.Score); err != nil {
		return nil, err
	}
	return s.submitReview(ctx, in.ObjectiveID, userID, "manager_review", func(r *models.Review) {
		r.ManagerScore = &in.Score
		r.ManagerComment = in.Comment
	})
}

// submitReview 在单个事务内完成「读当前行→套用本侧评分→算最终分→写回」。
// 事务使两次并发提交串行化：后提交者在事务内读到先提交者已写入的行，只覆盖
// 自己这一侧的列，另一侧的分数与评语随之保留，最终分由两边最新值重算。
func (s *ReviewService) submitReview(ctx context.Context, objectiveID, userID, auditDetail string, apply func(*models.Review)) (*models.Review, error) {
	var result *models.Review
	if err := s.repo.WithinTx(ctx, func(r repository.Repository) error {
		existing, err := r.GetByObjective(ctx, objectiveID)
		if err != nil && !errors.Is(err, repository.ErrNotFound) {
			return err
		}
		if errors.Is(err, repository.ErrNotFound) {
			existing = &models.Review{ID: idutil.NewID(), ObjectiveID: objectiveID, CreatedAt: time.Now()}
		}
		apply(existing)
		existing.FinalScore = computeFinal(existing)
		existing.UpdatedAt = time.Now()
		if err := r.UpsertReview(ctx, existing); err != nil {
			return err
		}
		result = existing
		return nil
	}); err != nil {
		return nil, err
	}
	s.audit.Record(ctx, userID, "update", "review", result.ID, auditDetail)
	return result, nil
}

// computeFinal 最终得分 = 自评×30% + 上级评分×70%（缺项按 0 计）。
func computeFinal(r *models.Review) *float64 {
	var self, mgr float64
	if r.SelfScore != nil {
		self = float64(*r.SelfScore)
	}
	if r.ManagerScore != nil {
		mgr = float64(*r.ManagerScore)
	}
	final := self*0.3 + mgr*0.7
	return &final
}

// GetByObjective 查询某目标的复盘。
func (s *ReviewService) GetByObjective(ctx context.Context, objectiveID string) (*models.Review, error) {
	r, err := s.repo.GetByObjective(ctx, objectiveID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return r, nil
}

// ListByPeriod 查询某周期复盘汇总。
func (s *ReviewService) ListByPeriod(ctx context.Context, periodID string) ([]*models.Review, error) {
	return s.repo.ListByPeriod(ctx, periodID)
}
