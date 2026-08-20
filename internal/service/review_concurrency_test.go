package service

import (
	"context"
	"math"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"company-okr-system/internal/models"
	"company-okr-system/internal/pkg/idutil"
	"company-okr-system/internal/repository"
	sqliterepo "company-okr-system/internal/repository/sqlite"
	"company-okr-system/internal/tenantctx"
)

func TestConcurrentReviewSubmissionsPreserveBothScores(t *testing.T) {
	db, err := sqliterepo.Open(filepath.Join(t.TempDir(), "okr.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()
	baseRepo := sqliterepo.New(db)
	ctx := context.Background()
	orgID := idutil.NewID()
	if err := baseRepo.CreateOrganization(tenantctx.WithSystem(ctx), &models.Organization{ID: orgID, Name: "Review Co", Domain: "review.test", CreatedAt: time.Now()}); err != nil {
		t.Fatalf("create org: %v", err)
	}
	orgCtx := tenantctx.WithOrg(ctx, orgID)
	ownerID := idutil.NewID()
	if err := baseRepo.CreateUser(orgCtx, &models.User{ID: ownerID, Email: "owner@review.test", PasswordHash: "hash", Name: "Owner", Role: models.RoleAdmin, OrgID: orgID, CreatedAt: time.Now()}); err != nil {
		t.Fatalf("create user: %v", err)
	}
	periodID := idutil.NewID()
	if err := baseRepo.CreatePeriod(orgCtx, &models.Period{ID: periodID, Name: "Q3", StartDate: time.Now(), EndDate: time.Now().AddDate(0, 3, 0), IsCurrent: true, Status: "active", CreatedAt: time.Now()}); err != nil {
		t.Fatalf("create period: %v", err)
	}
	objectiveID := idutil.NewID()
	if err := baseRepo.CreateObjective(orgCtx, &models.Objective{ID: objectiveID, PeriodID: periodID, OwnerID: ownerID, Title: "Ship", Weight: 100, Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now()}); err != nil {
		t.Fatalf("create objective: %v", err)
	}

	repo := &staleSnapshotReviewRepo{
		Repository: baseRepo,
		readDone:   make(chan struct{}, 2),
		release:    make(chan struct{}),
	}
	svc := NewReviewService(repo, discardReviewAudit{})
	start := make(chan struct{})
	var wg sync.WaitGroup
	errCh := make(chan error, 2)
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		_, submitErr := svc.SubmitSelf(orgCtx, SelfReviewInput{ObjectiveID: objectiveID, Score: 6, Comment: "self evidence"}, ownerID)
		errCh <- submitErr
	}()
	go func() {
		defer wg.Done()
		<-start
		_, submitErr := svc.SubmitManager(orgCtx, ManagerReviewInput{ObjectiveID: objectiveID, Score: 8, Comment: "manager evidence"}, ownerID)
		errCh <- submitErr
	}()
	close(start)
	// 含 Bug 的服务会在两次写入前读到同一旧快照；修复后直接进入事务化维度写入。
	// 这里等到两次旧快照均已取得后再放行，未走旧读路径时短暂让出调度后继续。
	go func() {
		deadline := time.NewTimer(100 * time.Millisecond)
		defer deadline.Stop()
		for i := 0; i < 2; i++ {
			select {
			case <-repo.readDone:
			case <-deadline.C:
				close(repo.release)
				return
			}
		}
		close(repo.release)
	}()
	wg.Wait()
	close(errCh)
	for submitErr := range errCh {
		if submitErr != nil {
			t.Fatalf("concurrent submission failed: %v", submitErr)
		}
	}

	review, err := baseRepo.GetByObjective(orgCtx, objectiveID)
	if err != nil {
		t.Fatalf("get merged review: %v", err)
	}
	if review.SelfScore == nil || *review.SelfScore != 6 || review.SelfComment != "self evidence" {
		t.Fatalf("self review was lost: %+v", review)
	}
	if review.ManagerScore == nil || *review.ManagerScore != 8 || review.ManagerComment != "manager evidence" {
		t.Fatalf("manager review was lost: %+v", review)
	}
	if review.FinalScore == nil || math.Abs(*review.FinalScore-7.4) > 0.0001 {
		t.Fatalf("final score = %v, want 7.4", review.FinalScore)
	}
}

type staleSnapshotReviewRepo struct {
	repository.Repository
	readDone chan struct{}
	release  chan struct{}
}

func (r *staleSnapshotReviewRepo) GetByObjective(ctx context.Context, objectiveID string) (*models.Review, error) {
	review, err := r.Repository.GetByObjective(ctx, objectiveID)
	r.readDone <- struct{}{}
	<-r.release
	return review, err
}

type discardReviewAudit struct{}

func (discardReviewAudit) Record(context.Context, string, string, string, string, string) {}
