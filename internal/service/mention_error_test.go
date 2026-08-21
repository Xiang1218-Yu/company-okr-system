package service

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"company-okr-system/internal/models"
	"company-okr-system/internal/pkg/idutil"
	"company-okr-system/internal/repository"
	"company-okr-system/internal/repository/sqlite"
	"company-okr-system/internal/tenantctx"
)

type failingMemberRepo struct {
	repository.Repository
	err error
}

func (r failingMemberRepo) ListUsers(context.Context) ([]*models.User, error) {
	return nil, r.err
}

// TestResolveMentionsPropagatesMemberLookupError verifies that Create does not
// turn a member lookup failure into a successful comment response.
func TestResolveMentionsPropagatesMemberLookupError(t *testing.T) {
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "okr.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	base := sqlite.New(db)
	ctx := context.Background()
	orgID := idutil.NewID()
	if err := base.CreateOrganization(tenantctx.WithSystem(ctx), &models.Organization{ID: orgID, Name: "O", CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	orgCtx := tenantctx.WithOrg(ctx, orgID)
	actorID := idutil.NewID()
	if err := base.CreateUser(orgCtx, &models.User{ID: actorID, Email: "actor@example.com", Name: "Actor", Role: models.RoleMember, OrgID: orgID, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	lookupErr := errors.New("member lookup unavailable")
	repo := failingMemberRepo{Repository: base, err: lookupErr}
	cs := NewCommentService(repo, NewAuditAdapter(base), &captureNotifier{})
	_, err = cs.Create(orgCtx, CommentInput{TargetType: "objective", TargetID: "target", Content: "@member please review"}, actorID)
	if !errors.Is(err, lookupErr) {
		t.Fatalf("member lookup error was swallowed: %v", err)
	}
}
