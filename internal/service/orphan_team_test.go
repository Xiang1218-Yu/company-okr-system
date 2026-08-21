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
			if len(roots) == 1 && roots[0].ID != "child" {
				errs <- "orphan root id mismatch"
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
}

// TestBuildTeamTreeOrphanDoesNotBreakValidStructure 校验：正常父子关系在存在孤儿
// 兄弟节点时仍正确组装，且孤儿降级为根、不污染他人子节点。
func TestBuildTeamTreeOrphanDoesNotBreakValidStructure(t *testing.T) {
	missing := "missing-parent"
	all := []*models.Team{
		{ID: "company", Name: "公司", Type: "company"},
		{ID: "dept", ParentID: ptr("company"), Name: "部门", Type: "department"},
		{ID: "orphan", ParentID: ptr(missing), Name: "孤儿", Type: "team"},
		{ID: "team", ParentID: ptr("dept"), Name: "团队", Type: "team"},
	}
	roots := buildTeamTree(all)

	byID := func(nodes []*TeamNode) map[string]*TeamNode {
		m := make(map[string]*TeamNode, len(nodes))
		for _, n := range nodes {
			m[n.ID] = n
		}
		return m
	}
	rootMap := byID(roots)
	if len(roots) != 2 {
		t.Fatalf("expected 2 roots (company + orphan), got %d", len(roots))
	}
	if _, ok := rootMap["orphan"]; !ok {
		t.Fatal("orphan not promoted to root")
	}
	if _, ok := rootMap["company"]; !ok {
		t.Fatal("company root missing")
	}
	company := rootMap["company"]
	if len(company.Children) != 1 || company.Children[0].ID != "dept" {
		t.Fatalf("company->dept link broken: %+v", company.Children)
	}
	dept := company.Children[0]
	if len(dept.Children) != 1 || dept.Children[0].ID != "team" {
		t.Fatalf("dept->team link broken: %+v", dept.Children)
	}
	// 孤儿不应混入任何合法节点的子列表
	for _, r := range roots {
		for _, c := range r.Children {
			if c.ID == "orphan" {
				t.Fatalf("orphan wrongly attached under %s", r.ID)
			}
		}
	}
}

func ptr(s string) *string { return &s }
