package service

import (
	"company-okr-system/internal/models"
	"company-okr-system/internal/repository"
	"context"
	"errors"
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
func (s *ReviewService) SubmitSelf(ctx context.Context, in SelfReviewInput, userID string) (*models.Review, error) {
	if err := validateScore(in.Score); err != nil {
		return nil, err
	}
	var review *models.Review
	err := s.repo.WithinTx(ctx, func(r repository.Repository) error {
		var err error
		review, err = r.UpdateSelfReview(ctx, in.ObjectiveID, in.Score, in.Comment)
		return err
	})
	if err != nil {
		return nil, err
	}
	s.audit.Record(ctx, userID, "update", "review", review.ID, "self_review")
	return review, nil
}

// SubmitManager 提交上级评分。
func (s *ReviewService) SubmitManager(ctx context.Context, in ManagerReviewInput, userID string) (*models.Review, error) {
	if err := validateScore(in.Score); err != nil {
		return nil, err
	}
	var review *models.Review
	err := s.repo.WithinTx(ctx, func(r repository.Repository) error {
		var err error
		review, err = r.UpdateManagerReview(ctx, in.ObjectiveID, in.Score, in.Comment)
		return err
	})
	if err != nil {
		return nil, err
	}
	s.audit.Record(ctx, userID, "update", "review", review.ID, "manager_review")
	return review, nil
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
