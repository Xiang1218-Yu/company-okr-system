package service

import (
	"company-okr-system/internal/models"
	"company-okr-system/internal/pkg/authutil"
	"company-okr-system/internal/pkg/idutil"
	"company-okr-system/internal/repository"
	"company-okr-system/internal/repository/sqlite"
	"company-okr-system/internal/tenantctx"
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

// setupObjectiveService 构造一个挂载真实 SQLite Repository 的 ObjectiveService 及其前置数据
//（组织、团队、用户、两个不同周期）。返回 ctx 与 service、用户 ID、两个周期 ID。
func setupObjectiveService(t *testing.T) (context.Context, *ObjectiveService, string, string, string) {
	t.Helper()
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "okr.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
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
	return c, NewObjectiveService(r, NewAuditAdapter(r), nil), u, p1, p2
}

func TestCrossPeriodParentRejected(t *testing.T) {
	c, svc, u, p1, p2 := setupObjectiveService(t)
	parent, err := svc.Create(c, ObjectiveInput{PeriodID: p1, OwnerID: u, Title: "P", Weight: 1}, u)
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.Create(c, ObjectiveInput{PeriodID: p2, ParentID: &parent.ID, OwnerID: u, Title: "C", Weight: 1}, u)
	if err == nil {
		t.Fatal("cross-period parent accepted")
	}
	// 必须是明确的跨周期错误，而非笼统的 invalid parent。
	if !errors.Is(err, ErrCrossPeriodParent) {
		t.Fatalf("expected ErrCrossPeriodParent, got %v", err)
	}
	// 非法关系不得落库：跨周期子目标不应出现在 P2 的目标树中。
	tree, err := svc.BuildTree(c, p2)
	if err != nil {
		t.Fatal(err)
	}
	if hasObjectiveInTree(tree, "C") {
		t.Fatalf("cross-period child leaked into period %s tree", p2)
	}
}

// TestSamePeriodParentAccepted 合法同周期父子关系应被保留。
func TestSamePeriodParentAccepted(t *testing.T) {
	c, svc, u, p1, _ := setupObjectiveService(t)
	parent, err := svc.Create(c, ObjectiveInput{PeriodID: p1, OwnerID: u, Title: "P", Weight: 1}, u)
	if err != nil {
		t.Fatal(err)
	}
	child, err := svc.Create(c, ObjectiveInput{PeriodID: p1, ParentID: &parent.ID, OwnerID: u, Title: "C", Weight: 1}, u)
	if err != nil {
		t.Fatalf("same-period parent rejected: %v", err)
	}
	// 子目标应挂在父目标之下。
	tree, err := svc.BuildTree(c, p1)
	if err != nil {
		t.Fatal(err)
	}
	if !hasObjectiveIDInTree(tree, child.ID) {
		t.Fatal("same-period child missing from tree")
	}
	if !hasChild(tree, parent.ID, child.ID) {
		t.Fatal("same-period parent-child link not persisted")
	}
}

// TestCrossPeriodParentRejectedOnUpdate 更新时改挂跨周期父目标也应被拒，且原关系不变。
func TestCrossPeriodParentRejectedOnUpdate(t *testing.T) {
	c, svc, u, p1, p2 := setupObjectiveService(t)
	parent1, err := svc.Create(c, ObjectiveInput{PeriodID: p1, OwnerID: u, Title: "P1", Weight: 1}, u)
	if err != nil {
		t.Fatal(err)
	}
	parent2, err := svc.Create(c, ObjectiveInput{PeriodID: p2, OwnerID: u, Title: "P2", Weight: 1}, u)
	if err != nil {
		t.Fatal(err)
	}
	child, err := svc.Create(c, ObjectiveInput{PeriodID: p1, ParentID: &parent1.ID, OwnerID: u, Title: "C", Weight: 1}, u)
	if err != nil {
		t.Fatal(err)
	}
	// 试图把 P1 下的子目标改挂到 P2 父目标：跨周期，必须拒绝。
	crossParent := parent2.ID
	if _, err := svc.Update(c, child.ID, ObjectiveInput{PeriodID: p1, ParentID: &crossParent, OwnerID: u, Title: "C", Weight: 1}, u); err == nil {
		t.Fatal("cross-period parent accepted on update")
	} else if !errors.Is(err, ErrCrossPeriodParent) {
		t.Fatalf("expected ErrCrossPeriodParent on update, got %v", err)
	}
	// 原合法关系应保持不变。
	got, err := svc.Get(c, child.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ParentID == nil || *got.ParentID != parent1.ID {
		t.Fatalf("child parent overwritten by rejected update: got %v", got.ParentID)
	}
}

// TestRepoLayerRejectsCrossPeriodParent 持久化最后防线：直接调 Repository 写入跨周期父目标应失败。
func TestRepoLayerRejectsCrossPeriodParent(t *testing.T) {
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
	u := idutil.NewID()
	h, _ := authutil.HashPassword("pw")
	if err := r.CreateUser(c, &models.User{ID: u, Email: "b@b", PasswordHash: h, Name: "B", Role: models.RoleAdmin, OrgID: org, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	p1, p2 := idutil.NewID(), idutil.NewID()
	now := time.Now()
	r.CreatePeriod(c, &models.Period{ID: p1, Name: "P1", StartDate: now, EndDate: now.AddDate(0, 1, 0), Status: "active", CreatedAt: now})
	r.CreatePeriod(c, &models.Period{ID: p2, Name: "P2", StartDate: now, EndDate: now.AddDate(0, 2, 0), Status: "active", CreatedAt: now})
	// P1 父目标
	parentID := idutil.NewID()
	if err := r.CreateObjective(c, &models.Objective{ID: parentID, PeriodID: p1, OwnerID: u, Title: "P", Weight: 1, Status: "active", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	// 直接写 P2 子目标并挂 P1 父目标：持久化层应拒绝。
	childID := idutil.NewID()
	err = r.CreateObjective(c, &models.Objective{ID: childID, PeriodID: p2, ParentID: &parentID, OwnerID: u, Title: "C", Weight: 1, Status: "active", CreatedAt: now, UpdatedAt: now})
	if !errors.Is(err, repository.ErrCrossPeriodParent) {
		t.Fatalf("expected repository.ErrCrossPeriodParent, got %v", err)
	}
	// 确认未落库。
	if _, err := r.GetObjective(c, childID); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("cross-period child should not be persisted, got %v", err)
	}
}

func hasObjectiveInTree(nodes []*ObjectiveNode, title string) bool {
	for _, n := range nodes {
		if n.Title == title {
			return true
		}
		if hasObjectiveInTree(n.Children, title) {
			return true
		}
	}
	return false
}

func hasObjectiveIDInTree(nodes []*ObjectiveNode, id string) bool {
	for _, n := range nodes {
		if n.ID == id {
			return true
		}
		if hasObjectiveIDInTree(n.Children, id) {
			return true
		}
	}
	return false
}

func hasChild(nodes []*ObjectiveNode, parentID, childID string) bool {
	for _, n := range nodes {
		if n.ID == parentID {
			for _, c := range n.Children {
				if c.ID == childID {
					return true
				}
			}
		}
		if hasChild(n.Children, parentID, childID) {
			return true
		}
	}
	return false
}

