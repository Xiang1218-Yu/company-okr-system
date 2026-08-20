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
	sqliterepo "company-okr-system/internal/repository/sqlite"
	"company-okr-system/internal/tenantctx"
)

// TestConcurrentReviewSubmissionsUnderLoad stresses the real (un-instrumented)
// repository: many self and manager submissions race on the same objective.
// Regardless of interleaving, the final row must keep the last valid score on
// each side and a final score recomputed from both — never losing a side.
//
// The single-connection pool serializes the transactions, so each submitReview
// reads the row as committed by the previous submitter and only overwrites its
// own column; this is the property that prevents a lost update.
func TestConcurrentReviewSubmissionsUnderLoad(t *testing.T) {
	db, err := sqliterepo.Open(filepath.Join(t.TempDir(), "okr.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()
	baseRepo := sqliterepo.New(db)
	ctx := context.Background()
	orgID := idutil.NewID()
	if err := baseRepo.CreateOrganization(tenantctx.WithSystem(ctx), &models.Organization{ID: orgID, Name: "Load Co", Domain: "load.test", CreatedAt: time.Now()}); err != nil {
		t.Fatalf("create org: %v", err)
	}
	orgCtx := tenantctx.WithOrg(ctx, orgID)
	ownerID := idutil.NewID()
	if err := baseRepo.CreateUser(orgCtx, &models.User{ID: ownerID, Email: "owner@load.test", PasswordHash: "hash", Name: "Owner", Role: models.RoleAdmin, OrgID: orgID, CreatedAt: time.Now()}); err != nil {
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

	svc := NewReviewService(baseRepo, discardReviewAudit{})

	const rounds = 40
	var wg sync.WaitGroup
	wg.Add(rounds * 2)
	start := make(chan struct{})
	for i := 0; i < rounds; i++ {
		score := 1 + i%10
		func(score int) {
			go func() {
				defer wg.Done()
				<-start
				_ = must1(svc.SubmitSelf(orgCtx, SelfReviewInput{ObjectiveID: objectiveID, Score: score, Comment: "self"}, ownerID))
			}()
		}(score)
		func(score int) {
			go func() {
				defer wg.Done()
				<-start
				_ = must1(svc.SubmitManager(orgCtx, ManagerReviewInput{ObjectiveID: objectiveID, Score: score, Comment: "mgr"}, ownerID))
			}()
		}(score)
	}
	close(start)
	wg.Wait()

	review, err := baseRepo.GetByObjective(orgCtx, objectiveID)
	if err != nil {
		t.Fatalf("get merged review: %v", err)
	}
	if review.SelfScore == nil || *review.SelfScore < 1 || *review.SelfScore > 10 {
		t.Fatalf("self review was lost: %+v", review)
	}
	if review.ManagerScore == nil || *review.ManagerScore < 1 || *review.ManagerScore > 10 {
		t.Fatalf("manager review was lost: %+v", review)
	}
	if review.SelfComment != "self" {
		t.Fatalf("self comment was lost: %+v", review)
	}
	if review.ManagerComment != "mgr" {
		t.Fatalf("manager comment was lost: %+v", review)
	}
	// Final score must equal the formula applied to the two surviving scores.
	want := float64(*review.SelfScore)*0.3 + float64(*review.ManagerScore)*0.7
	if review.FinalScore == nil || math.Abs(*review.FinalScore-want) > 0.0001 {
		t.Fatalf("final score = %v, want %v", review.FinalScore, want)
	}
}

func must1(_ *models.Review, err error) error { return err }
