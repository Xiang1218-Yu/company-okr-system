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

func TestSetCurrentRejectsMissingPeriodWithoutClearingCurrent(t *testing.T) {
	db, err := sqliterepo.Open(filepath.Join(t.TempDir(), "okr.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()
	repo := sqliterepo.New(db)
	ctx := context.Background()
	orgID := idutil.NewID()
	if err := repo.CreateOrganization(tenantctx.WithSystem(ctx), &models.Organization{ID: orgID, Name: "Periods Co", Domain: "periods.test", CreatedAt: time.Now()}); err != nil {
		t.Fatalf("create org: %v", err)
	}
	orgCtx := tenantctx.WithOrg(ctx, orgID)
	currentID := idutil.NewID()
	if err := repo.CreatePeriod(orgCtx, &models.Period{ID: currentID, Name: "Q3", StartDate: time.Now(), EndDate: time.Now().AddDate(0, 3, 0), IsCurrent: true, Status: "active", CreatedAt: time.Now()}); err != nil {
		t.Fatalf("create current period: %v", err)
	}

	svc := NewPeriodService(repo, discardPeriodAudit{})
	missingID := idutil.NewID()
	if err := svc.SetCurrent(orgCtx, missingID); err == nil {
		t.Fatalf("missing period %s was accepted as current", missingID)
	}
	current, err := repo.GetCurrentPeriod(orgCtx)
	if err != nil {
		t.Fatalf("missing target cleared current period: %v", err)
	}
	if current.ID != currentID {
		t.Fatalf("current period changed to %s, want %s", current.ID, currentID)
	}
}

type discardPeriodAudit struct{}

func (discardPeriodAudit) Record(context.Context, string, string, string, string, string) {}
