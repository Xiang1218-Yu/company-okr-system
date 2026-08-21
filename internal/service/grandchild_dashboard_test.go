package service

import (
	"company-okr-system/internal/models"
	"company-okr-system/internal/pkg/idutil"
	"company-okr-system/internal/repository/sqlite"
	"company-okr-system/internal/tenantctx"
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestDepartmentDashboardIncludesGrandchildObjectives(t *testing.T) {
	db, e := sqlite.Open(filepath.Join(t.TempDir(), "okr.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	r := sqlite.New(db)
	ctx := context.Background()
	org := idutil.NewID()
	if e = r.CreateOrganization(tenantctx.WithSystem(ctx), &models.Organization{ID: org, Name: "O", CreatedAt: time.Now()}); e != nil {
		t.Fatal(e)
	}
	c := tenantctx.WithOrg(ctx, org)
	root, child, grand := idutil.NewID(), idutil.NewID(), idutil.NewID()
	r.CreateTeam(c, &models.Team{ID: root, OrgID: org, Name: "R", Type: "department"})
	r.CreateTeam(c, &models.Team{ID: child, OrgID: org, ParentID: &root, Name: "C", Type: "team"})
	r.CreateTeam(c, &models.Team{ID: grand, OrgID: org, ParentID: &child, Name: "G", Type: "team"})
	u := idutil.NewID()
	r.CreateUser(c, &models.User{ID: u, Email: "u@a", Name: "U", Role: models.RoleAdmin, OrgID: org, CreatedAt: time.Now()})
	p := idutil.NewID()
	r.CreatePeriod(c, &models.Period{ID: p, Name: "P", StartDate: time.Now(), EndDate: time.Now().AddDate(0, 1, 0), Status: "active", CreatedAt: time.Now()})
	r.CreateObjective(c, &models.Objective{ID: idutil.NewID(), PeriodID: p, OwnerID: u, TeamID: &grand, Title: "grand", Weight: 1, Status: "active", CreatedAt: time.Now()})
	items, e := NewDashboardService(r).DepartmentDashboard(c, p, root)
	if e != nil {
		t.Fatal(e)
	}
	if len(items) != 1 {
		t.Fatalf("grandchild objective omitted: %d", len(items))
	}
}
