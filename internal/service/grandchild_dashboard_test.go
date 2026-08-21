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
	root, child, grand, great := idutil.NewID(), idutil.NewID(), idutil.NewID(), idutil.NewID()
	r.CreateTeam(c, &models.Team{ID: root, OrgID: org, Name: "R", Type: "department"})
	r.CreateTeam(c, &models.Team{ID: child, OrgID: org, ParentID: &root, Name: "C", Type: "team"})
	r.CreateTeam(c, &models.Team{ID: grand, OrgID: org, ParentID: &child, Name: "G", Type: "team"})
	r.CreateTeam(c, &models.Team{ID: great, OrgID: org, ParentID: &grand, Name: "GG", Type: "team"})
	u := idutil.NewID()
	r.CreateUser(c, &models.User{ID: u, Email: "u@a", Name: "U", Role: models.RoleAdmin, OrgID: org, CreatedAt: time.Now()})
	p := idutil.NewID()
	r.CreatePeriod(c, &models.Period{ID: p, Name: "P", StartDate: time.Now(), EndDate: time.Now().AddDate(0, 1, 0), Status: "active", CreatedAt: time.Now()})
	// 后代各层各一个目标：root 自身、child、grand、great-grandchild。
	r.CreateObjective(c, &models.Objective{ID: idutil.NewID(), PeriodID: p, OwnerID: u, TeamID: &root, Title: "root", Weight: 1, Status: "active", CreatedAt: time.Now()})
	r.CreateObjective(c, &models.Objective{ID: idutil.NewID(), PeriodID: p, OwnerID: u, TeamID: &child, Title: "child", Weight: 1, Status: "active", CreatedAt: time.Now()})
	r.CreateObjective(c, &models.Objective{ID: idutil.NewID(), PeriodID: p, OwnerID: u, TeamID: &grand, Title: "grand", Weight: 1, Status: "active", CreatedAt: time.Now()})
	r.CreateObjective(c, &models.Objective{ID: idutil.NewID(), PeriodID: p, OwnerID: u, TeamID: &great, Title: "great", Weight: 1, Status: "active", CreatedAt: time.Now()})
	items, e := NewDashboardService(r).DepartmentDashboard(c, p, root)
	if e != nil {
		t.Fatal(e)
	}
	if len(items) != 4 {
		t.Fatalf("descendant objectives omitted: got %d, want 4 (root+child+grand+great)", len(items))
	}
}

// TestDepartmentDashboardTenantIsolation 验证递归子树展开不会越过组织边界：
// 另一租户的同名团队后代目标不得进入本租户部门看板。
func TestDepartmentDashboardTenantIsolation(t *testing.T) {
	db, e := sqlite.Open(filepath.Join(t.TempDir(), "okr.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	r := sqlite.New(db)
	ctx := context.Background()

	mk := func(name string) (string, context.Context, string, string, string) {
		org := idutil.NewID()
		_ = r.CreateOrganization(tenantctx.WithSystem(ctx), &models.Organization{ID: org, Name: name, CreatedAt: time.Now()})
		octx := tenantctx.WithOrg(ctx, org)
		root, sub := idutil.NewID(), idutil.NewID()
		_ = r.CreateTeam(octx, &models.Team{ID: root, OrgID: org, Name: "Dept", Type: "department"})
		_ = r.CreateTeam(octx, &models.Team{ID: sub, OrgID: org, ParentID: &root, Name: "Sub", Type: "team"})
		u := idutil.NewID()
		_ = r.CreateUser(octx, &models.User{ID: u, Email: name + "@x", Name: name, Role: models.RoleAdmin, OrgID: org, CreatedAt: time.Now()})
		p := idutil.NewID()
		_ = r.CreatePeriod(octx, &models.Period{ID: p, Name: "P", StartDate: time.Now(), EndDate: time.Now().AddDate(0, 1, 0), Status: "active", CreatedAt: time.Now()})
		_ = r.CreateObjective(octx, &models.Objective{ID: idutil.NewID(), PeriodID: p, OwnerID: u, TeamID: &sub, Title: name, Weight: 1, Status: "active", CreatedAt: time.Now()})
		return org, octx, root, sub, p
	}
	orgA, cA, rootA, _, pA := mk("A")
	_, cB, _, subB, pB := mk("B")

	items, e := NewDashboardService(r).DepartmentDashboard(cA, pA, rootA)
	if e != nil {
		t.Fatal(e)
	}
	// A 看板只应有 A 的 1 个目标；B 的同名子团队后代不得渗入。
	if len(items) != 1 {
		t.Fatalf("cross-tenant leak under %s: got %d items, want 1", orgA, len(items))
	}
	// 反向同样不得越界：以 B 团队根查 B 周期，A 目标不可出现。
	bItems, e := NewDashboardService(r).DepartmentDashboard(cB, pB, subB)
	if e != nil {
		t.Fatal(e)
	}
	if len(bItems) != 1 {
		t.Fatalf("reverse cross-tenant leak: got %d items, want 1", len(bItems))
	}
}
