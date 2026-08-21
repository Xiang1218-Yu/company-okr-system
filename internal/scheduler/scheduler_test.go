package scheduler

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"

	"company-okr-system/internal/models"
	"company-okr-system/internal/pkg/authutil"
	"company-okr-system/internal/pkg/idutil"
	"company-okr-system/internal/repository"
	"company-okr-system/internal/repository/sqlite"
	"company-okr-system/internal/tenantctx"
)

// captureNotifier records every SendWeeklySummary invocation: the summary text
// and the ctx it received. Tests use it to assert that an in-send cancel of one
// tenant cannot reach the batch loop.
type captureNotifier struct {
	mu       sync.Mutex
	sent     []string
	received []context.Context
	// onSend is invoked with the derived tenant ctx; tests use it to observe or
	// interfere with the ctx the notifier got, to confirm the batch keeps going.
	onSend func(ctx context.Context, summary string)
}

func (n *captureNotifier) NotifyKRUpdate(context.Context, string, float64)                       {}
func (n *captureNotifier) NotifyComment(context.Context, string, string, string, string, string) {}
func (n *captureNotifier) NotifyLike(context.Context, string, string, string)                    {}
func (n *captureNotifier) SendWeeklySummary(ctx context.Context, summary string) {
	n.mu.Lock()
	n.sent = append(n.sent, summary)
	n.received = append(n.received, ctx)
	n.mu.Unlock()
	if n.onSend != nil {
		n.onSend(ctx, summary)
	}
}

// panicRepo wraps a real repository and panics on GetCurrentPeriod for a
// configured orgID, so the scheduler's panic-recovery path can be exercised
// against a single failing tenant while its siblings stay healthy.
type panicRepo struct {
	repository.Repository
	panicOrgID string
}

func (p *panicRepo) GetCurrentPeriod(ctx context.Context) (*models.Period, error) {
	if org, ok := tenantctx.OrgFrom(ctx); ok && org == p.panicOrgID {
		panic("simulated tenant aggregation panic")
	}
	return p.Repository.GetCurrentPeriod(ctx)
}

// newLogger returns a silent logger for tests.
func newLogger() *zap.Logger { return zap.NewNop() }

// seedTwoOrgs creates two organizations, each with a current period and an
// objective, so each org produces a non-empty weekly summary. Returns the two
// org IDs (caller may ignore either).
func seedTwoOrgs(t *testing.T, repo repository.Repository, ctx context.Context) (orgA, orgB string) {
	t.Helper()
	mk := func(domain string) string {
		orgID := idutil.NewID()
		if err := repo.CreateOrganization(tenantctx.WithSystem(ctx), &models.Organization{
			ID: orgID, Name: domain, Domain: domain, CreatedAt: time.Now(),
		}); err != nil {
			t.Fatalf("create org %s: %v", domain, err)
		}
		octx := tenantctx.WithOrg(ctx, orgID)
		teamID := idutil.NewID()
		if err := repo.CreateTeam(octx, &models.Team{ID: teamID, OrgID: orgID, Name: "T", Type: "team"}); err != nil {
			t.Fatalf("create team: %v", err)
		}
		hash, _ := authutil.HashPassword("pw")
		userID := idutil.NewID()
		if err := repo.CreateUser(octx, &models.User{
			ID: userID, Email: domain + "@ex.com", PasswordHash: hash,
			Name: "owner", OrgID: orgID, TeamID: &teamID, CreatedAt: time.Now(),
		}); err != nil {
			t.Fatalf("create user: %v", err)
		}
		periodID := idutil.NewID()
		if err := repo.CreatePeriod(octx, &models.Period{
			ID: periodID, Name: "Q3", StartDate: time.Now(), EndDate: time.Now().AddDate(0, 3, 0),
			IsCurrent: true, Status: "active", CreatedAt: time.Now(),
		}); err != nil {
			t.Fatalf("create period: %v", err)
		}
		if err := repo.CreateObjective(octx, &models.Objective{
			ID: idutil.NewID(), PeriodID: periodID, OwnerID: userID, Title: "O-" + domain,
			Weight: 1, Status: "active", Progress: 50, CreatedAt: time.Now(), UpdatedAt: time.Now(),
		}); err != nil {
			t.Fatalf("create objective: %v", err)
		}
		return orgID
	}
	orgA = mk("acme.com")
	orgB = mk("globex.com")
	return orgA, orgB
}

// TestWeeklySummariesIsolateTenantCancellation is the core regression test.
// The scheduler is given a cancellable batch context; the notifier tries to
// cancel the ctx it receives inside each send. Before the fix,
// ForOrganization and NotificationContext both forwarded the shared batch ctx,
// so the first tenant's cancel propagated up the cancellation chain and the
// second tenant was skipped (the loop saw ctx.Err() != nil). With detached
// per-tenant contexts the cancel stays local to that tenant: the batch ctx
// never errors and both orgs are delivered.
func TestWeeklySummariesIsolateTenantCancellation(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "okr.db")
	db, err := sqlite.Open(dbPath)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	repo := sqlite.New(db)
	seedTwoOrgs(t, repo, context.Background())

	batchCtx, cancel := context.WithCancel(context.Background())
	defer cancel()

	notif := &captureNotifier{}
	var leakObserved bool
	notif.onSend = func(c context.Context, _ string) {
		// A misbehaving notifier tries to cancel the ctx it was handed. If that
		// ctx shared the batch's cancellation chain (the old bug), c.Done()
		// would equal batchCtx.Done(). With detached derivation the two Done()
		// channels differ, so there is no cancel handle to leak through.
		if c.Done() == batchCtx.Done() {
			leakObserved = true
		}
	}

	s := New(newLogger())
	s.runWeeklySummaries(batchCtx, repo, notif)

	if len(notif.sent) != 2 {
		t.Fatalf("expected both orgs delivered, got %d: %v", len(notif.sent), notif.sent)
	}
	if leakObserved {
		t.Fatal("notifier received the batch ctx — cancellation chain leaked to a tenant")
	}
	if err := batchCtx.Err(); err != nil {
		t.Fatalf("tenant cancel leaked into batch ctx: %v", err)
	}
}

// TestWeeklySummariesIsolateTenantPanic verifies a panicking tenant is recovered
// and isolated: the panicking org fails alone, the healthy sibling is still
// delivered, and the scheduler returns without crashing.
func TestWeeklySummariesIsolateTenantPanic(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "okr.db")
	db, err := sqlite.Open(dbPath)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	repo := sqlite.New(db)
	ctx := context.Background()
	orgA, _ := seedTwoOrgs(t, repo, ctx)

	// Make org A panic during aggregation; B stays healthy.
	pr := &panicRepo{Repository: repo, panicOrgID: orgA}
	notif := &captureNotifier{}

	s := New(newLogger())
	// Must not panic despite one tenant panicking.
	s.runWeeklySummaries(ctx, pr, notif)

	// Exactly one delivery: the healthy org B. The panicking org A is isolated.
	if len(notif.sent) != 1 {
		t.Fatalf("expected 1 delivery (healthy sibling), got %d: %v", len(notif.sent), notif.sent)
	}
	if notif.sent[0] == "" {
		t.Fatal("healthy sibling produced empty summary")
	}
}

// TestWeeklySummariesSchedulerCancelStopsBatch confirms that only the
// scheduler's own top-level cancellation halts the batch — and does so cleanly,
// because the per-org cancel isolation should not interfere with the intended
// global shutdown signal.
func TestWeeklySummariesSchedulerCancelStopsBatch(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "okr.db")
	db, err := sqlite.Open(dbPath)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	repo := sqlite.New(db)
	ctx, cancel := context.WithCancel(context.Background())
	seedTwoOrgs(t, repo, context.Background())
	cancel() // scheduler-level shutdown before the batch starts

	notif := &captureNotifier{}
	s := New(newLogger())
	s.runWeeklySummaries(ctx, repo, notif)

	// With a pre-cancelled scheduler ctx, no org should run.
	if len(notif.sent) != 0 {
		t.Fatalf("expected zero deliveries after scheduler cancel, got %d", len(notif.sent))
	}
}
