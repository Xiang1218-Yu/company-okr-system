package service

import (
	"context"
	"path/filepath"
	"testing"

	"company-okr-system/internal/models"
	"company-okr-system/internal/repository/sqlite"
	"company-okr-system/internal/tenantctx"
)

// TestCreateTeamRejectsForeignOrganization checks that a tenant cannot create a
// team under a different organization by supplying a foreign OrgID.
func TestCreateTeamRejectsForeignOrganization(t *testing.T) {
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "okr.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	repo := sqlite.New(db)
	systemCtx := tenantctx.WithSystem(context.Background())
	for _, org := range []string{"org-a", "org-b"} {
		if err := repo.CreateOrganization(systemCtx, &models.Organization{ID: org, Name: org, Domain: org + ".example"}); err != nil {
			t.Fatal(err)
		}
	}

	ctxA := tenantctx.WithOrg(context.Background(), "org-a")
	svc := NewOrgService(repo, NewAuditAdapter(repo))
	created, err := svc.CreateTeam(ctxA, TeamInput{
		OrgID: "org-b", Name: "foreign team", Type: "team",
	}, "actor-a")
	if err == nil {
		t.Fatalf("foreign organization team was created: %s", created.ID)
	}

	teams, err := repo.ListTeams(tenantctx.WithOrg(context.Background(), "org-b"))
	if err != nil {
		t.Fatal(err)
	}
	if len(teams) != 0 {
		t.Fatalf("foreign organization team persisted despite rejection: %d", len(teams))
	}
}
