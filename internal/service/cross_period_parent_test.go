package service

import (
	"company-okr-system/internal/models"
	"company-okr-system/internal/pkg/authutil"
	"company-okr-system/internal/pkg/idutil"
	"company-okr-system/internal/repository/sqlite"
	"company-okr-system/internal/tenantctx"
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestCrossPeriodParentRejected(t *testing.T) {
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "okr.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	r := sqlite.New(db)
	ctx := context.Background()
	org := idutil.NewID()
	if err := r.CreateOrganization(tenantctx.WithSystem(ctx), &models.Organization{ID: org, Name: "A", CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	c := tenantctx.WithOrg(ctx, org)
	team := idutil.NewID()
	if err := r.CreateTeam(c, &models.Team{ID: team, OrgID: org, Name: "T", Type: "team"}); err != nil {
		t.Fatal(err)
	}
	u := idutil.NewID()
	h, _ := authutil.HashPassword("pw")
	if err := r.CreateUser(c, &models.User{ID: u, Email: "a@a", PasswordHash: h, Name: "A", Role: models.RoleAdmin, OrgID: org, TeamID: &team, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	p1, p2 := idutil.NewID(), idutil.NewID()
	now := time.Now()
	r.CreatePeriod(c, &models.Period{ID: p1, Name: "P1", StartDate: now, EndDate: now.AddDate(0, 1, 0), Status: "active", CreatedAt: now})
	r.CreatePeriod(c, &models.Period{ID: p2, Name: "P2", StartDate: now, EndDate: now.AddDate(0, 2, 0), Status: "active", CreatedAt: now})
	svc := NewObjectiveService(r, NewAuditAdapter(r), nil)
	parent, err := svc.Create(c, ObjectiveInput{PeriodID: p1, OwnerID: u, Title: "P", Weight: 1}, u)
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.Create(c, ObjectiveInput{PeriodID: p2, ParentID: &parent.ID, OwnerID: u, Title: "C", Weight: 1}, u)
	if err == nil {
		t.Fatal("cross-period parent accepted")
	}
}
