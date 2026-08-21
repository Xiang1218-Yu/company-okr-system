package sqlite

import (
	"company-okr-system/internal/models"
	"company-okr-system/internal/pkg/idutil"
	"company-okr-system/internal/tenantctx"
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestListRecentClosesRowsBeforeActorLookup(t *testing.T) {
	db, e := Open(filepath.Join(t.TempDir(), "okr.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	r := New(db)
	ctx := context.Background()
	org := idutil.NewID()
	if e = r.CreateOrganization(tenantctx.WithSystem(ctx), &models.Organization{ID: org, Name: "O", CreatedAt: time.Now()}); e != nil {
		t.Fatal(e)
	}
	c := tenantctx.WithOrg(ctx, org)
	u := idutil.NewID()
	if e = r.CreateUser(c, &models.User{ID: u, Email: "u@a", Name: "U", Role: models.RoleAdmin, OrgID: org, CreatedAt: time.Now()}); e != nil {
		t.Fatal(e)
	}
	if e = r.CreateComment(c, &models.Comment{ID: idutil.NewID(), TargetType: "objective", TargetID: "x", UserID: u, Content: "hi", CreatedAt: time.Now()}); e != nil {
		t.Fatal(e)
	}
	ctx2, cancel := context.WithTimeout(c, 150*time.Millisecond)
	defer cancel()
	if _, e = r.ListRecent(ctx2, 10); e != nil {
		t.Fatalf("recent activity blocked by live rows: %v", e)
	}
}
