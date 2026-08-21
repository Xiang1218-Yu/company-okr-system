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

// TestDepartmentDashboardTenantIsolation 验证补齐后代遍历后仍严格维持租户边界：
// 递归展开子树只作用于当前租户的团队（ListTeams 已按 org 过滤），
// A 的部门看板不得聚合 B 的任意层级团队/目标，即便 B 拥有同样深度的后代树。
func TestDepartmentDashboardTenantIsolation(t *testing.T) {
	db, e := sqlite.Open(filepath.Join(t.TempDir(), "okr.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	r := sqlite.New(db)
	ctx := context.Background()

	// 两组织各建一棵 root→child→grand 后代树，结构与命名相同以排除按名混淆。
	mkOrgTree := func(domain string) (orgID, rootID, grandID, userID, periodID string) {
		orgID = idutil.NewID()
		if e = r.CreateOrganization(tenantctx.WithSystem(ctx), &models.Organization{ID: orgID, Name: domain, CreatedAt: time.Now()}); e != nil {
			t.Fatal(e)
		}
		c := tenantctx.WithOrg(ctx, orgID)
		rootID, grandID = idutil.NewID(), idutil.NewID()
		childID := idutil.NewID()
		r.CreateTeam(c, &models.Team{ID: rootID, OrgID: orgID, Name: "Root", Type: "department"})
		r.CreateTeam(c, &models.Team{ID: childID, OrgID: orgID, ParentID: &rootID, Name: "Child", Type: "team"})
		r.CreateTeam(c, &models.Team{ID: grandID, OrgID: orgID, ParentID: &childID, Name: "Grand", Type: "team"})
		userID = idutil.NewID()
		r.CreateUser(c, &models.User{ID: userID, Email: "u@" + domain, Name: "U", Role: models.RoleAdmin, OrgID: orgID, CreatedAt: time.Now()})
		periodID = idutil.NewID()
		r.CreatePeriod(c, &models.Period{ID: periodID, Name: "P", StartDate: time.Now(), EndDate: time.Now().AddDate(0, 1, 0), Status: "active", CreatedAt: time.Now()})
		r.CreateObjective(c, &models.Objective{ID: idutil.NewID(), PeriodID: periodID, OwnerID: userID, TeamID: &grandID, Title: "grand", Weight: 1, Status: "active", CreatedAt: time.Now()})
		return
	}
	orgA, rootA, _, userA, perA := mkOrgTree("acme.com")
	orgB, rootB, _, userB, perB := mkOrgTree("globex.com")

	// A 的部门看板只应见 A 自己的孙团队目标（1 条），不得聚合 B 的后代树。
	items, e := NewDashboardService(r).DepartmentDashboard(tenantctx.WithOrg(ctx, orgA), perA, rootA)
	if e != nil {
		t.Fatal(e)
	}
	if len(items) != 1 {
		t.Fatalf("A dashboard expected 1 own objective, got %d (cross-tenant aggregate leak?)", len(items))
	}
	if items[0].OwnerID == userB {
		t.Fatalf("A dashboard aggregated B's objective: owner=%s", userB)
	}

	// 对称：B 看不到 A 的目标。
	itemsB, e := NewDashboardService(r).DepartmentDashboard(tenantctx.WithOrg(ctx, orgB), perB, rootB)
	if e != nil {
		t.Fatal(e)
	}
	if len(itemsB) != 1 || itemsB[0].OwnerID == userA {
		t.Fatalf("B dashboard cross-tenant leak: items=%d first=%+v", len(itemsB), itemsB)
	}

	// 无租户上下文 fail-closed：不泄露任意租户的后代目标。
	noleak, e := NewDashboardService(r).DepartmentDashboard(ctx, perA, rootA)
	if e != nil {
		t.Fatal(e)
	}
	if len(noleak) != 0 {
		t.Fatalf("no-tenant-context dashboard leaked: %d items", len(noleak))
	}
}

