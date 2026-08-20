package service

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"company-okr-system/internal/models"
	"company-okr-system/internal/pkg/idutil"
	sqliterepo "company-okr-system/internal/repository/sqlite"
	"company-okr-system/internal/tenantctx"
)

func TestBatchUpdateRollsBackWhenAggregateFails(t *testing.T) {
	db, err := sqliterepo.Open(filepath.Join(t.TempDir(), "okr.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()
	repo := sqliterepo.New(db)
	ctx := context.Background()
	orgID := idutil.NewID()
	if err := repo.CreateOrganization(tenantctx.WithSystem(ctx), &models.Organization{ID: orgID, Name: "Atomic Co", Domain: "atomic.test", CreatedAt: time.Now()}); err != nil {
		t.Fatalf("create org: %v", err)
	}
	orgCtx := tenantctx.WithOrg(ctx, orgID)
	userID := idutil.NewID()
	if err := repo.CreateUser(orgCtx, &models.User{ID: userID, Email: "owner@atomic.test", PasswordHash: "hash", Name: "Owner", Role: models.RoleAdmin, OrgID: orgID, CreatedAt: time.Now()}); err != nil {
		t.Fatalf("create user: %v", err)
	}
	periodID := idutil.NewID()
	if err := repo.CreatePeriod(orgCtx, &models.Period{ID: periodID, Name: "Q3", StartDate: time.Now(), EndDate: time.Now().AddDate(0, 3, 0), IsCurrent: true, Status: "active", CreatedAt: time.Now()}); err != nil {
		t.Fatalf("create period: %v", err)
	}
	parentID := idutil.NewID()
	childID := idutil.NewID()
	for _, objective := range []*models.Objective{
		{ID: parentID, PeriodID: periodID, OwnerID: userID, Title: "Parent", Weight: 100, Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: childID, PeriodID: periodID, ParentID: &parentID, OwnerID: userID, Title: "Child", Weight: 100, Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now()},
	} {
		if err := repo.CreateObjective(orgCtx, objective); err != nil {
			t.Fatalf("create objective: %v", err)
		}
	}
	firstID, secondID := idutil.NewID(), idutil.NewID()
	for _, kr := range []*models.KeyResult{
		{ID: firstID, ObjectiveID: childID, Title: "Pipeline", InitialValue: 0, CurrentValue: 10, TargetValue: 100, Weight: 50, Progress: 10, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: secondID, ObjectiveID: childID, Title: "Quality", InitialValue: 0, CurrentValue: 20, TargetValue: 100, Weight: 50, Progress: 20, CreatedAt: time.Now(), UpdatedAt: time.Now()},
	} {
		if err := repo.CreateKeyResult(orgCtx, kr); err != nil {
			t.Fatalf("create key result: %v", err)
		}
	}
	if _, err := db.Exec(`CREATE TRIGGER reject_objective_aggregate BEFORE UPDATE OF progress ON objectives BEGIN SELECT RAISE(ABORT, 'forced aggregate failure'); END;`); err != nil {
		t.Fatalf("install trigger: %v", err)
	}

	svc := NewKeyResultService(repo, noopAudit{}, NoopNotifier{}, nil)
	err = svc.BatchUpdate(orgCtx, map[string]ProgressUpdate{
		firstID:  {Value: 60, Note: "pipeline advanced"},
		secondID: {Value: 80, Note: "quality advanced"},
	}, userID)
	if err == nil {
		t.Fatal("expected aggregate failure")
	}

	for id, want := range map[string]float64{firstID: 10, secondID: 20} {
		kr, getErr := repo.GetKeyResult(orgCtx, id)
		if getErr != nil {
			t.Fatalf("get %s: %v", id, getErr)
		}
		if kr.CurrentValue != want {
			t.Fatalf("KR %s kept a partial update: got %v want %v (err=%v)", id, kr.CurrentValue, want, err)
		}
	}
	for name, objectiveID := range map[string]string{"child": childID, "parent": parentID} {
		objective, getErr := repo.GetObjective(orgCtx, objectiveID)
		if getErr != nil {
			t.Fatalf("get %s objective: %v", name, getErr)
		}
		if objective.Progress != 0 {
			t.Fatalf("%s progress changed after failed batch: %v", name, objective.Progress)
		}
	}
	updates, err := repo.ListByKR(orgCtx, firstID, time.Time{})
	if err != nil {
		t.Fatalf("list history: %v", err)
	}
	if len(updates) != 0 {
		t.Fatalf("failed batch wrote %d history records", len(updates))
	}
}

type noopAudit struct{}

func (noopAudit) Record(context.Context, string, string, string, string, string) {}
