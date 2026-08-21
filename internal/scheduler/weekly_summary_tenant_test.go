package scheduler

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"company-okr-system/internal/models"
	"company-okr-system/internal/repository/sqlite"
	"company-okr-system/internal/tenantctx"
	"go.uber.org/zap"
)

type organizationRecordingNotifier struct {
	orgIDs []string
}

func (n *organizationRecordingNotifier) NotifyKRUpdate(context.Context, string, float64) {}
func (n *organizationRecordingNotifier) NotifyComment(context.Context, string, string, string, string, string) {
}
func (n *organizationRecordingNotifier) NotifyLike(context.Context, string, string, string) {}
func (n *organizationRecordingNotifier) SendWeeklySummary(ctx context.Context, _ string) {
	orgID, _ := tenantctx.OrgFrom(ctx)
	n.orgIDs = append(n.orgIDs, orgID)
}

// TestWeeklySummaryNotificationsRetainOrganizationContext ensures each aggregated
// organization summary retains its tenant context when handed to the notifier.
func TestWeeklySummaryNotificationsRetainOrganizationContext(t *testing.T) {
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "okr.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := sqlite.New(db)
	ctx := tenantctx.WithSystem(context.Background())
	now := time.Now()
	for _, org := range []*models.Organization{
		{ID: "org-a", Name: "Org A", Domain: "a.example", CreatedAt: now},
		{ID: "org-b", Name: "Org B", Domain: "b.example", CreatedAt: now.Add(time.Second)},
	} {
		if err := repo.CreateOrganization(ctx, org); err != nil {
			t.Fatal(err)
		}
	}

	notifier := &organizationRecordingNotifier{}
	New(zap.NewNop()).sendWeeklySummaries(context.Background(), repo, notifier)
	if len(notifier.orgIDs) != 2 {
		t.Fatalf("weekly summary notifications = %v, want one per organization", notifier.orgIDs)
	}
	seen := make(map[string]int, len(notifier.orgIDs))
	for _, orgID := range notifier.orgIDs {
		seen[orgID]++
	}
	if seen["org-a"] != 1 || seen["org-b"] != 1 {
		t.Fatalf("weekly summaries lost or mixed organization context: %v", notifier.orgIDs)
	}
}
