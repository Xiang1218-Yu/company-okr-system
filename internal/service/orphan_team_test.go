package service

import (
	"company-okr-system/internal/models"
	"testing"
)

func TestBuildTeamTreeKeepsOrphanAsRoot(t *testing.T) {
	pid := "missing"
	all := []*models.Team{{ID: "child", ParentID: &pid, Name: "child", Type: "team"}}
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("orphan team panicked: %v", r)
		}
	}()
	roots := buildTeamTree(all)
	if len(roots) != 1 {
		t.Fatalf("orphan was lost: %d", len(roots))
	}
}
