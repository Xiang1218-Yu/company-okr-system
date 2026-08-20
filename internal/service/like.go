package service

import (
	"context"
	"time"

	"company-okr-system/internal/models"
	"company-okr-system/internal/pkg/idutil"
	"company-okr-system/internal/repository"
)

// LikeService 点赞业务（KR进度点赞，切换式）。
type LikeService struct {
	repo     repository.Repository
	audit    AuditRecorder
	notifier Notifier
}

func NewLikeService(repo repository.Repository, audit AuditRecorder, notifier Notifier) *LikeService {
	return &LikeService{repo: repo, audit: audit, notifier: notifier}
}

// LikeResult 点赞操作返回：是否处于点赞状态与当前总数。
type LikeResult struct {
	Liked  bool  `json:"liked"`
	Count  int64 `json:"count"`
}

// Toggle 切换点赞状态。已点赞则取消，未点赞则新增。
func (s *LikeService) Toggle(ctx context.Context, targetType, targetID, userID string) (*LikeResult, error) {
	exists, err := s.repo.ExistsLike(ctx, targetType, targetID, userID)
	if err != nil {
		return nil, err
	}
	if exists {
		if err := s.repo.DeleteLike(ctx, targetType, targetID, userID); err != nil {
			return nil, err
		}
	} else {
		if err := s.repo.CreateLike(ctx, &models.Like{
			ID:         idutil.NewID(),
			TargetType: targetType,
			TargetID:   targetID,
			UserID:     userID,
			CreatedAt:  time.Now(),
		}); err != nil {
			return nil, err
		}
		s.audit.Record(ctx, userID, "create", "like", targetID, targetType)
		// 点赞实时推送（仅新增时推送）
		s.notifier.NotifyLike(ctx, targetType, targetID, userID)
	}
	count, err := s.repo.CountLikes(ctx, targetType, targetID)
	if err != nil {
		return nil, err
	}
	return &LikeResult{Liked: !exists, Count: count}, nil
}

// Count 查询点赞数。
func (s *LikeService) Count(ctx context.Context, targetType, targetID string) (int64, error) {
	return s.repo.CountLikes(ctx, targetType, targetID)
}
