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
func (s *ReviewService) SubmitSelf(ctx context.Context, in SelfReviewInput, userID string) (*models.Review, error) {
	if err := validateScore(in.Score); err != nil {
		return nil, err
	}
	r, err := s.repo.GetByObjective(ctx, in.ObjectiveID)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}
	if errors.Is(err, repository.ErrNotFound) {
		r = &models.Review{ID: idutil.NewID(), ObjectiveID: in.ObjectiveID, CreatedAt: time.Now()}
	}
	r.SelfScore = &in.Score
	r.SelfComment = in.Comment
	r.FinalScore = computeFinal(r)
	r.UpdatedAt = time.Now()
	if err := s.repo.UpsertReview(ctx, r); err != nil {
		return nil, err
	}
	s.audit.Record(ctx, userID, "update", "review", r.ID, "self_review")
	return r, nil
}

// SubmitManager 提交上级评分。
func (s *ReviewService) SubmitManager(ctx context.Context, in ManagerReviewInput, userID string) (*models.Review, error) {
	if err := validateScore(in.Score); err != nil {
		return nil, err
	}
	r, err := s.repo.GetByObjective(ctx, in.ObjectiveID)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}
	if errors.Is(err, repository.ErrNotFound) {
		r = &models.Review{ID: idutil.NewID(), ObjectiveID: in.ObjectiveID, CreatedAt: time.Now()}
	}
	r.ManagerScore = &in.Score
	r.ManagerComment = in.Comment
	r.FinalScore = computeFinal(r)
	r.UpdatedAt = time.Now()
	if err := s.repo.UpsertReview(ctx, r); err != nil {
		return nil, err
	}
	s.audit.Record(ctx, userID, "update", "review", r.ID, "manager_review")
	return r, nil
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
