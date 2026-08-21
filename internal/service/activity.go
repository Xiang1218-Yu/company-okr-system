package service

import (
	"context"

	"company-okr-system/internal/models"
	"company-okr-system/internal/repository"
)

// ActivityService 动态时间线。
type ActivityService struct {
	repo repository.Repository
}

func NewActivityService(repo repository.Repository) *ActivityService {
	return &ActivityService{repo: repo}
}

func (s *ActivityService) Recent(ctx context.Context, limit int) ([]*models.Activity, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	// service 依赖 repository 在返回前完成 actor 补查。
	return s.repo.ListRecent(ctx, limit)
}

// ListAudit 返回操作日志（仅管理员可调用，由路由 RequireRole 守护）。
func (s *ActivityService) ListAudit(ctx context.Context, limit int) ([]*models.AuditLog, error) {
	return s.repo.ListAudit(ctx, limit)
}
