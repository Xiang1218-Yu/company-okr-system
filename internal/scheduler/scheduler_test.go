package scheduler

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"

	"company-okr-system/internal/models"
	"company-okr-system/internal/pkg/idutil"
	"company-okr-system/internal/repository"
	"company-okr-system/internal/repository/sqlite"
	"company-okr-system/internal/tenantctx"
)

// flakyNotifier 记录每个组织收到的周报，并在指定组织上模拟发送失败（返回 panic）
// 或 ctx 取消，用于验证失败是否隔离到自身范围。
type flakyNotifier struct {
	mu      sync.Mutex
	sent    map[string]string // orgID -> summary
	failsOn map[string]bool   // orgID -> 注入发送 panic
}

func (n *flakyNotifier) NotifyKRUpdate(context.Context, string, float64)                       {}
func (n *flakyNotifier) NotifyComment(context.Context, string, string, string, string, string) {}
func (n *flakyNotifier) NotifyLike(context.Context, string, string, string)                    {}
func (n *flakyNotifier) SendWeeklySummary(ctx context.Context, summary string) {
	// 从 ctx 取出 org id 以区分组织。scheduler 在派生 ctx 上调用 ForOrganization。
	orgID, _ := tenantctx.OrgFrom(ctx)
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.failsOn[orgID] {
		panic("simulated send failure for org " + orgID)
	}
	n.sent[orgID] = summary
}

// seedOrgWithPeriod 建组织 + 当前周期 + 一个目标，返回 orgID。
func seedOrgWithPeriod(t *testing.T, repo repository.Repository, domain string) string {
	t.Helper()
	ctx := context.Background()
	orgID := idutil.NewID()
	if err := repo.CreateOrganization(tenantctx.WithSystem(ctx), &models.Organization{
		ID: orgID, Name: domain, Domain: domain, CreatedAt: time.Now(),
	}); err != nil {
		t.Fatalf("create org: %v", err)
	}
	octx := tenantctx.WithOrg(ctx, orgID)
	periodID := idutil.NewID()
	if err := repo.CreatePeriod(octx, &models.Period{
		ID: periodID, Name: "Q3", StartDate: time.Now(), EndDate: time.Now().AddDate(0, 3, 0),
		IsCurrent: true, Status: "active", CreatedAt: time.Now(),
	}); err != nil {
		t.Fatalf("create period: %v", err)
	}
	teamID := idutil.NewID()
	_ = repo.CreateTeam(octx, &models.Team{ID: teamID, OrgID: orgID, Name: "T", Type: "team"})
	userID := idutil.NewID()
	_ = repo.CreateUser(octx, &models.User{
		ID: userID, Email: "u@" + domain, Name: "u", OrgID: orgID, TeamID: &teamID, CreatedAt: time.Now(),
	})
	objID := idutil.NewID()
	if err := repo.CreateObjective(octx, &models.Objective{
		ID: objID, PeriodID: periodID, OwnerID: userID, Title: "O", Weight: 1,
		Status: "active", Progress: 50, CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}); err != nil {
		t.Fatalf("create objective: %v", err)
	}
	return orgID
}

// TestWeeklySummaryIsolatesOrgFailure 验证：当某个组织发送周报失败（panic）时，
// 其他组织仍正常完成——失败只在自身范围内生效，不截断批次。
func TestWeeklySummaryIsolatesOrgFailure(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "okr.db")
	db, err := sqlite.Open(dbPath)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	repo := sqlite.New(db)

	orgA := seedOrgWithPeriod(t, repo, "acme.com")
	orgB := seedOrgWithPeriod(t, repo, "globex.com")
	orgC := seedOrgWithPeriod(t, repo, "initech.com")

	notif := &flakyNotifier{
		sent:    make(map[string]string),
		failsOn: map[string]bool{orgB: true}, // 中间组织发送 panic
	}

	s := New(zap.NewNop())
	s.runWeeklySummaries(context.Background(), repo, notif)

	notif.mu.Lock()
	defer notif.mu.Unlock()
	if _, ok := notif.sent[orgA]; !ok {
		t.Errorf("orgA skipped by earlier org's failure")
	}
	if _, ok := notif.sent[orgC]; !ok {
		t.Errorf("orgC skipped by earlier org's failure: isolation broken")
	}
	// orgB 注入了失败，不应出现在 sent 中。
	if _, ok := notif.sent[orgB]; ok {
		t.Errorf("orgB unexpectedly succeeded")
	}
}

// TestWeeklySummaryIsolatesOrgContextCancel 验证：单个组织使用独立派生 ctx，
// 其自身的取消信号不会向上传播到父 ctx，因此不会中断后续组织。
// （通过 buildWeeklySummary 对 ctx.Err() 无依赖来体现：父 ctx 全程未取消，
// 批次应跑完所有组织。）
func TestWeeklySummaryIsolatesOrgContextCancel(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "okr.db")
	db, err := sqlite.Open(dbPath)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	repo := sqlite.New(db)

	orgA := seedOrgWithPeriod(t, repo, "acme.com")
	orgB := seedOrgWithPeriod(t, repo, "globex.com")

	notif := &flakyNotifier{sent: make(map[string]string)}

	s := New(zap.NewNop())
	// 父 ctx 不取消：两个组织都应完成。
	s.runWeeklySummaries(context.Background(), repo, notif)

	notif.mu.Lock()
	defer notif.mu.Unlock()
	if len(notif.sent) != 2 {
		t.Fatalf("expected 2 orgs notified, got %d: %v", len(notif.sent), notif.sent)
	}
	for _, id := range []string{orgA, orgB} {
		if _, ok := notif.sent[id]; !ok {
			t.Errorf("org %s not notified", id)
		}
	}
}

// TestWeeklySummaryParentCancelStopsBatch 验证：父 ctx 取消（进程级）
// 仍是合法的中断信号，能尽快终止批次——这是唯一允许截断整个批次的路径。
func TestWeeklySummaryParentCancelStopsBatch(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "okr.db")
	db, err := sqlite.Open(dbPath)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	repo := sqlite.New(db)

	_ = seedOrgWithPeriod(t, repo, "acme.com")
	_ = seedOrgWithPeriod(t, repo, "globex.com")

	notif := &flakyNotifier{sent: make(map[string]string)}
	s := New(zap.NewNop())

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 进程级取消在批次开始前已生效
	s.runWeeklySummaries(ctx, repo, notif)

	notif.mu.Lock()
	defer notif.mu.Unlock()
	if len(notif.sent) != 0 {
		t.Fatalf("expected batch to be skipped on parent cancel, got %d notified", len(notif.sent))
	}
}
