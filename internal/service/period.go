package service

import (
	"context"
	"errors"
	"time"

	"company-okr-system/internal/models"
	"company-okr-system/internal/pkg/idutil"
	"company-okr-system/internal/repository"
)

var ErrPeriodOverlap = errors.New("period date range overlaps with existing period")

type PeriodService struct {
	repo  repository.Repository
	audit AuditRecorder
}

func NewPeriodService(repo repository.Repository, audit AuditRecorder) *PeriodService {
	return &PeriodService{repo: repo, audit: audit}
}

type PeriodInput struct {
	Name      string
	StartDate time.Time
	EndDate   time.Time
	Current   bool
	Status    string // 用于 Update；为空时默认 active
}

func (s *PeriodService) Create(ctx context.Context, in PeriodInput) (*models.Period, error) {
	if in.Name == "" {
		return nil, errors.New("period name required")
	}
	if !in.EndDate.After(in.StartDate) {
		return nil, errors.New("end_date must be after start_date")
	}
	p := &models.Period{
		ID:        idutil.NewID(),
		Name:      in.Name,
		StartDate: in.StartDate,
		EndDate:   in.EndDate,
		IsCurrent: in.Current,
		Status:    "active",
		CreatedAt: time.Now(),
	}
	// 若设为当前周期，使用事务保证唯一性。
	if in.Current {
		err := s.repo.WithinTx(ctx, func(r repository.Repository) error {
			if _, err := r.GetCurrentPeriod(ctx); err == nil {
				// 已有当前周期：先创建新周期再切换
			}
			if err := r.CreatePeriod(ctx, p); err != nil {
				return err
			}
			return r.SetCurrentPeriod(ctx, p.ID)
		})
		if err != nil {
			return nil, err
		}
	} else {
		if err := s.repo.CreatePeriod(ctx, p); err != nil {
			return nil, err
		}
	}
	s.audit.Record(ctx, "", "create", "period", p.ID, p.Name)
	return p, nil
}

func (s *PeriodService) List(ctx context.Context) ([]*models.Period, error) {
	return s.repo.ListPeriods(ctx)
}

func (s *PeriodService) Get(ctx context.Context, id string) (*models.Period, error) {
	return s.repo.GetPeriod(ctx, id)
}

func (s *PeriodService) GetCurrent(ctx context.Context) (*models.Period, error) {
	p, err := s.repo.GetCurrentPeriod(ctx)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return p, nil
}

func (s *PeriodService) SetCurrent(ctx context.Context, id string) error {
	err := s.repo.WithinTx(ctx, func(r repository.Repository) error {
		if err := validateCurrentPeriod(ctx, r, id); err != nil {
			return err
		}
		return r.SetCurrentPeriod(ctx, id)
	})
	if err != nil {
		return err
	}
	s.audit.Record(ctx, "", "update", "period", id, "set_current")
	return nil
}

// validateCurrentPeriod 确保切换目标属于当前租户且仍可作为当前周期。
func validateCurrentPeriod(ctx context.Context, repo repository.CurrentPeriodSwitchRepository, id string) error {
	p, err := repo.GetPeriod(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}
	if p.Status != "active" {
		return errors.New("only active periods can be current")
	}
	return nil
}

func (s *PeriodService) Archive(ctx context.Context, id string) error {
	if err := s.repo.ArchivePeriod(ctx, id); err != nil {
		return err
	}
	s.audit.Record(ctx, "", "update", "period", id, "archive")
	return nil
}

// Update 更新周期名称/起止/状态（不切换 is_current）。
func (s *PeriodService) Update(ctx context.Context, id string, in PeriodInput, actorUserID string) (*models.Period, error) {
	if in.Name == "" {
		return nil, errors.New("period name required")
	}
	if !in.EndDate.After(in.StartDate) {
		return nil, errors.New("end_date must be after start_date")
	}
	status := in.Status
	if status == "" {
		status = "active"
	}
	p := &models.Period{
		ID:        id,
		Name:      in.Name,
		StartDate: in.StartDate,
		EndDate:   in.EndDate,
		Status:    status,
	}
	if err := s.repo.UpdatePeriod(ctx, p); err != nil {
		return nil, err
	}
	s.audit.Record(ctx, actorUserID, "update", "period", id, p.Name)
	return p, nil
}

// Delete 删除周期。周期下若有目标则拒绝（外键约束会阻止删除）。
func (s *PeriodService) Delete(ctx context.Context, id, actorUserID string) error {
	n, err := s.repo.CountObjectivesInPeriod(ctx, id)
	if err != nil {
		return err
	}
	if n > 0 {
		return errors.New("period has objectives, cannot delete")
	}
	if err := s.repo.DeletePeriod(ctx, id); err != nil {
		return err
	}
	s.audit.Record(ctx, actorUserID, "delete", "period", id, "")
	return nil
}
