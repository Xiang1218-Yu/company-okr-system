package service

import (
	"company-okr-system/internal/models"
	"sync"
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
	var wg sync.WaitGroup
	errs := make(chan string, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			roots := buildTeamTree(all)
			if len(roots) != 1 {
				errs <- "orphan was lost"
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
}
