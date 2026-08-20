package service

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"company-okr-system/internal/models"
	"company-okr-system/internal/pkg/authutil"
	"company-okr-system/internal/pkg/idutil"
	"company-okr-system/internal/repository/sqlite"
	"company-okr-system/internal/tenantctx"
)

// captureNotifier 记录 NotifyComment 的 mentionedUserID 列表，供断言 @ 提及是否跨租户。
type captureNotifier struct {
	mentioned []string
}

func (n *captureNotifier) NotifyKRUpdate(context.Context, string, float64)                    {}
func (n *captureNotifier) NotifyComment(ctx context.Context, tt, tid, actor, mentioned, c string) {
	if mentioned != "" {
		n.mentioned = append(n.mentioned, mentioned)
	}
}
func (n *captureNotifier) NotifyLike(context.Context, string, string, string)               {}
func (n *captureNotifier) SendWeeklySummary(context.Context, string)                        {}

// TestMentionTenantIsolation 验证 @ 提及仅解析到同租户用户。
func TestMentionTenantIsolation(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "okr.db")
	db, err := sqlite.Open(dbPath)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	repo := sqlite.New(db)

	ctx := context.Background()
	// 两组织 + 各一名用户（姓名均为 "member" 以测试按名匹配的隔离）
	mkOrgUser := func(domain, email string) (orgID, userID string) {
		orgID = idutil.NewID()
		_ = repo.CreateOrganization(tenantctx.WithSystem(ctx), &models.Organization{ID: orgID, Name: domain, Domain: domain, CreatedAt: time.Now()})
		octx := tenantctx.WithOrg(ctx, orgID)
		teamID := idutil.NewID()
		_ = repo.CreateTeam(octx, &models.Team{ID: teamID, OrgID: orgID, Name: "T", Type: "team"})
		hash, _ := authutil.HashPassword("pw")
		userID = idutil.NewID()
		_ = repo.CreateUser(octx, &models.User{ID: userID, Email: email, PasswordHash: hash, Name: "member", OrgID: orgID, TeamID: &teamID, CreatedAt: time.Now()})
		return
	}
	orgA, userA := mkOrgUser("acme.com", "a@acme.com")
	_, userB := mkOrgUser("globex.com", "b@globex.com")

	// A 的目标
	actx := tenantctx.WithOrg(ctx, orgA)
	periodID := idutil.NewID()
	_ = repo.CreatePeriod(actx, &models.Period{ID: periodID, Name: "Q3", StartDate: time.Now(), EndDate: time.Now().AddDate(0, 3, 0), IsCurrent: true, Status: "active", CreatedAt: time.Now()})
	objID := idutil.NewID()
	_ = repo.CreateObjective(actx, &models.Objective{ID: objID, PeriodID: periodID, OwnerID: userA, Title: "O", Weight: 1, Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now()})

	// A 评论 @member（同名，应只匹配到同租户的 A，不匹配 B）
	notif := &captureNotifier{}
	cs := NewCommentService(repo, NewAuditAdapter(repo), notif)
	_, err = cs.Create(actx, CommentInput{TargetType: "objective", TargetID: objID, Content: "@member 请关注"}, userA)
	if err != nil {
		t.Fatalf("create comment: %v", err)
	}
	for _, m := range notif.mentioned {
		if m == userB {
			t.Fatalf("@mention leaked to cross-tenant user %s", userB)
		}
		if m != userA {
			t.Fatalf("@mention resolved to unexpected user %s", m)
		}
	}
	if len(notif.mentioned) != 1 {
		t.Fatalf("expected 1 same-tenant mention, got %d: %v", len(notif.mentioned), notif.mentioned)
	}
}
