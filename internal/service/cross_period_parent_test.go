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

	// 1) Create：跨周期父目标必须被拒。
	if _, err := svc.Create(c, ObjectiveInput{PeriodID: p2, ParentID: &parent.ID, OwnerID: u, Title: "C", Weight: 1}, u); err == nil {
		t.Fatal("cross-period parent accepted")
	}

	// 2) Create：同周期父子关系应正常建立（合法路径不可被误伤）。
	child, err := svc.Create(c, ObjectiveInput{PeriodID: p1, ParentID: &parent.ID, OwnerID: u, Title: "OK", Weight: 1}, u)
	if err != nil {
		t.Fatalf("same-period parent rejected: %v", err)
	}
	if child.ParentID == nil || *child.ParentID != parent.ID {
		t.Fatalf("same-period parent not persisted: %+v", child)
	}

	// 3) Update：将同周期子目标的父改为另一周期的父目标，必须被拒。
	if _, err := svc.Update(c, child.ID, ObjectiveInput{PeriodID: p1, ParentID: &parent.ID, OwnerID: u, Title: "OK", Weight: 1, Status: "active"}, u); err != nil {
		t.Fatalf("update keeping same-period parent failed: %v", err)
	}
	otherParent, err := svc.Create(c, ObjectiveInput{PeriodID: p2, OwnerID: u, Title: "P2-root", Weight: 1}, u)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Update(c, child.ID, ObjectiveInput{PeriodID: p1, ParentID: &otherParent.ID, OwnerID: u, Title: "OK", Weight: 1, Status: "active"}, u); err == nil {
		t.Fatal("update to cross-period parent accepted")
	}

	// 4) Update：自引用（把自己当父）必须被拒。
	self := child.ID
	if _, err := svc.Update(c, child.ID, ObjectiveInput{PeriodID: p1, ParentID: &self, OwnerID: u, Title: "OK", Weight: 1, Status: "active"}, u); err == nil {
		t.Fatal("self-parent accepted")
	}

	// 5) 仓储层兜底：绕过服务层直接 CreateObjective 写跨周期父目标，仍被拒。
	leak := &models.Objective{ID: idutil.NewID(), PeriodID: p2, ParentID: &parent.ID, OwnerID: u, Title: "leak", Weight: 1, Status: "active", CreatedAt: now, UpdatedAt: now}
	if err := r.CreateObjective(c, leak); err == nil {
		t.Fatal("repo accepted cross-period parent directly")
	}
	// 同周期直写应通过。
	direct := &models.Objective{ID: idutil.NewID(), PeriodID: p1, ParentID: &parent.ID, OwnerID: u, Title: "direct", Weight: 1, Status: "active", CreatedAt: now, UpdatedAt: now}
	if err := r.CreateObjective(c, direct); err != nil {
		t.Fatalf("repo rejected same-period parent directly: %v", err)
	}
}
