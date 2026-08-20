package sqlite

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"company-okr-system/internal/models"
	"company-okr-system/internal/pkg/authutil"
	"company-okr-system/internal/pkg/idutil"
	"company-okr-system/internal/tenantctx"
)

// copyFile 复制文件用于迁移幂等测试。
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

// seedOrgAndUser 建组织+部门+用户，返回 orgID。System ctx 下建组织，再用 WithOrg 建 team/user。
func seedOrgAndUser(ctx context.Context, r *repo, domain, userEmail string) (orgID, userID string) {
	orgID = idutil.NewID()
	_ = r.CreateOrganization(tenantctx.WithSystem(ctx), &models.Organization{
		ID: orgID, Name: domain, Domain: domain, CreatedAt: time.Now(),
	})
	octx := tenantctx.WithOrg(ctx, orgID)
	teamID := idutil.NewID()
	_ = r.CreateTeam(octx, &models.Team{ID: teamID, OrgID: orgID, Name: "Team " + domain, Type: "team"})
	hash, _ := authutil.HashPassword("pw")
	userID = idutil.NewID()
	_ = r.CreateUser(octx, &models.User{
		ID: userID, Email: userEmail, PasswordHash: hash, Name: userEmail, Role: models.RoleMember,
		OrgID: orgID, TeamID: &teamID, CreatedAt: time.Now(),
	})
	return orgID, userID
}

func TestMultiTenantIsolation(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "okr.db")
	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	r := New(db).(*repo)
	ctx := context.Background()

	// 两组织
	orgA, userA := seedOrgAndUser(ctx, r, "acme.com", "a@acme.com")
	orgB, userB := seedOrgAndUser(ctx, r, "globex.com", "b@globex.com")
	if orgA == orgB {
		t.Fatal("org ids collide")
	}

	// 各建一个周期+目标
	mkPeriodObj := func(orgID, userID string) (periodID, objID string) {
		octx := tenantctx.WithOrg(ctx, orgID)
		periodID = idutil.NewID()
		if err := r.CreatePeriod(octx, &models.Period{
			ID: periodID, Name: "Q3", StartDate: time.Now(), EndDate: time.Now().AddDate(0, 3, 0),
			IsCurrent: true, Status: "active", CreatedAt: time.Now(),
		}); err != nil {
			t.Fatalf("create period: %v", err)
		}
		objID = idutil.NewID()
		if err := r.CreateObjective(octx, &models.Objective{
			ID: objID, PeriodID: periodID, OwnerID: userID, Title: "O-" + orgID[:4],
			Weight: 1, Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now(),
		}); err != nil {
			t.Fatalf("create objective: %v", err)
		}
		return
	}
	_, objA := mkPeriodObj(orgA, userA)
	_, objB := mkPeriodObj(orgB, userB)

	actx := tenantctx.WithOrg(ctx, orgA)
	bctx := tenantctx.WithOrg(ctx, orgB)

	// 1) A 看不到 B 的目标（by id）
	if _, err := r.GetObjective(actx, objB); err == nil {
		t.Fatal("A should NOT see B's objective (cross-tenant leak)")
	}
	// 2) B 看不到 A 的目标
	if _, err := r.GetObjective(bctx, objA); err == nil {
		t.Fatal("B should NOT see A's objective (cross-tenant leak)")
	}
	// 3) A 能看到自己的目标
	if o, err := r.GetObjective(actx, objA); err != nil || o.ID != objA {
		t.Fatalf("A should see own objective: %v %v", o, err)
	}

	// 4) ListUsers 按 org 隔离
	usersA, _ := r.ListUsers(actx)
	if len(usersA) != 1 || usersA[0].OrgID != orgA {
		t.Fatalf("ListUsers(A) should be 1 user of org A, got %+v", usersA)
	}

	// 5) GetOrganizationByDomain 全局发现租户
	if o, err := r.GetOrganizationByDomain(ctx, "ACME.COM"); err != nil || o.ID != orgA {
		t.Fatalf("GetOrganizationByDomain acme.com: %v %v", o, err)
	}

	// 6) SetCurrentPeriod 不应清零别租户当前周期：B 唯一当前周期 perB。
	perB := idutil.NewID()
	if err := r.CreatePeriod(bctx, &models.Period{
		ID: perB, Name: "Q4-B", StartDate: time.Now(), EndDate: time.Now().AddDate(0, 3, 0),
		IsCurrent: true, Status: "active", CreatedAt: time.Now(),
	}); err != nil {
		t.Fatalf("create period B2: %v", err)
	}
	// 让 perB 成为 B 的唯一当前周期（清除 mkPeriodObj 中 B 的首个 current）
	if err := r.SetCurrentPeriod(bctx, perB); err != nil {
		t.Fatalf("SetCurrentPeriod B: %v", err)
	}
	// A 重新置顶其当前周期；B 的 perB 应保持 current
	curA, _ := r.GetCurrentPeriod(actx)
	if err := r.SetCurrentPeriod(actx, curA.ID); err != nil {
		t.Fatalf("SetCurrentPeriod A: %v", err)
	}
	curB, err := r.GetCurrentPeriod(bctx)
	if err != nil || curB.ID != perB {
		t.Fatalf("SetCurrentPeriod(A) cleared B's current period: got %+v err=%v (expected %s)", curB, err, perB)
	}
}

func TestCustomFieldsRoundTrip(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "okr.db")
	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	r := New(db).(*repo)
	ctx := context.Background()

	orgA, userA := seedOrgAndUser(ctx, r, "acme.com", "a@acme.com")
	actx := tenantctx.WithOrg(ctx, orgA)
	periodID := idutil.NewID()
	_ = r.CreatePeriod(actx, &models.Period{
		ID: periodID, Name: "Q3", StartDate: time.Now(), EndDate: time.Now().AddDate(0, 3, 0),
		IsCurrent: true, Status: "active", CreatedAt: time.Now(),
	})
	objID := idutil.NewID()
	_ = r.CreateObjective(actx, &models.Objective{
		ID: objID, PeriodID: periodID, OwnerID: userA, Title: "O", Weight: 1, Status: "active",
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	})

	// 写字段
	if err := r.SetFields(actx, objID, map[string]string{"priority": "p0", "bucket": "infra"}); err != nil {
		t.Fatalf("SetFields: %v", err)
	}
	got, err := r.ListFields(actx, objID)
	if err != nil {
		t.Fatalf("ListFields: %v", err)
	}
	if got["priority"] != "p0" || got["bucket"] != "infra" {
		t.Fatalf("fields mismatch: %+v", got)
	}

	// 整表替换：priority 更新、bucket 清空
	if err := r.SetFields(actx, objID, map[string]string{"priority": "p1"}); err != nil {
		t.Fatalf("SetFields replace: %v", err)
	}
	got, _ = r.ListFields(actx, objID)
	if got["priority"] != "p1" {
		t.Fatalf("replace priority mismatch: %+v", got)
	}
	if _, ok := got["bucket"]; ok {
		t.Fatalf("replace should clear bucket: %+v", got)
	}

	// 跨租户：B 看不到 A 的字段
	orgB, _ := seedOrgAndUser(ctx, r, "globex.com", "b@globex.com")
	bctx := tenantctx.WithOrg(ctx, orgB)
	leak, err := r.ListFields(bctx, objID)
	if err != nil {
		t.Fatalf("ListFields cross-tenant err: %v", err)
	}
	if len(leak) != 0 {
		t.Fatalf("cross-tenant field leak: %+v", leak)
	}

	// 空租户上下文：ListFields fail-closed 返回空（不泄露）
	noleak, _ := r.ListFields(ctx, objID)
	if len(noleak) != 0 {
		t.Fatalf("no-ctx field leak: %+v", noleak)
	}
}

// TestBackfillExistingDB 验证迁移幂等：复制已有 data/okr.db 再 Open，旧行 org_id 非空。
func TestBackfillExistingDB(t *testing.T) {
	src := filepath.Join("..", "..", "..", "data", "okr.db")
	dst := filepath.Join(t.TempDir(), "okr.db")
	if err := copyFile(src, dst); err != nil {
		t.Skipf("no seed db to test backfill: %v", err)
	}
	db, err := Open(dst)
	if err != nil {
		t.Fatalf("open existing: %v", err)
	}
	defer db.Close()
	r := New(db).(*repo)
	ctx := tenantctx.WithSystem(context.Background())
	users, err := r.ListUsers(ctx)
	if err != nil {
		t.Fatalf("ListUsers system: %v", err)
	}
	for _, u := range users {
		if u.OrgID == "" {
			t.Fatalf("user %s has empty org_id after backfill", u.Email)
		}
	}
	orgs, _ := r.ListAllOrganizations(ctx)
	if len(orgs) == 0 {
		t.Fatal("expected seed org")
	}
}
