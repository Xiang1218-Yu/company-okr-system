package service

import (
	"fmt"
	"reflect"
	"sort"
	"sync"
	"testing"

	"company-okr-system/internal/models"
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

func ptr[T any](v T) *T { return &v }

// childIDs 收集一个节点直接子节点（按 ID 排序，保证断言稳定）。
func childIDs(n *TeamNode) []string {
	out := make([]string, 0, len(n.Children))
	for _, c := range n.Children {
		out = append(out, c.ID)
	}
	sort.Strings(out)
	return out
}

// rootIDs 收集所有根节点 ID（按 ID 排序）。
func rootIDs(roots []*TeamNode) []string {
	out := make([]string, 0, len(roots))
	for _, r := range roots {
		out = append(out, r.ID)
	}
	sort.Strings(out)
	return out
}

// TestBuildTeamTreeStructure 验证正常层级 + 多个历史孤儿挂根 + 自引用脏数据均可用，
// 且孤儿保留原 ParentID 不被改写。
func TestBuildTeamTreeStructure(t *testing.T) {
	missing1 := "deleted-parent-1"
	missing2 := "deleted-parent-2"
	selfRef := "self-ref"
	top := "top"
	mid := "mid"
	leaf := "leaf"

	all := []*models.Team{
		{ID: top, Name: "top", Type: "company"},
		{ID: mid, ParentID: ptr(top), Name: "mid", Type: "department"},
		{ID: leaf, ParentID: ptr(mid), Name: "leaf", Type: "team"},
		{ID: "orphan1", ParentID: ptr(missing1), Name: "o1", Type: "department"},
		{ID: "orphan2", ParentID: ptr(missing2), Name: "o2", Type: "team"},
		{ID: selfRef, ParentID: ptr(selfRef), Name: "self", Type: "team"},
	}
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("dirty data panicked: %v", r)
		}
	}()

	roots := buildTeamTree(all)

	// 顶级 + 两个历史孤儿 + 自引用，共 4 个根（已排序）。
	wantRoots := []string{"orphan1", "orphan2", "self-ref", top}
	if got := rootIDs(roots); !reflect.DeepEqual(got, wantRoots) {
		t.Fatalf("roots = %v, want %v", got, wantRoots)
	}
	// 孤儿保留原 ParentID（归属信息不丢）。
	var o1 *TeamNode
	for _, r := range roots {
		if r.ID == "orphan1" {
			o1 = r
		}
	}
	if o1 == nil || o1.ParentID == nil || *o1.ParentID != missing1 {
		t.Fatalf("orphan ParentID not preserved: %+v", o1)
	}
	// 正常层级仍然正确组装：top → mid → leaf。
	var topNode *TeamNode
	for _, r := range roots {
		if r.ID == top {
			topNode = r
		}
	}
	if got := childIDs(topNode); !reflect.DeepEqual(got, []string{mid}) {
		t.Fatalf("top children = %v, want [mid]", got)
	}
}

// TestBuildTeamTreeConcurrentStable 并发调用下，相同输入必须始终产出相同结构，
// 且不 panic。覆盖“并发访问下不会出现不稳定结果”。
func TestBuildTeamTreeConcurrentStable(t *testing.T) {
	missing := "ghost"
	all := []*models.Team{
		{ID: "root", Name: "r", Type: "company"},
		{ID: "a", ParentID: ptr("root"), Name: "a", Type: "department"},
		{ID: "b", ParentID: ptr("root"), Name: "b", Type: "department"},
		{ID: "c", ParentID: ptr(missing), Name: "c", Type: "team"}, // 孤儿
		{ID: "d", ParentID: ptr("a"), Name: "d", Type: "team"},
	}
	// 基线结果。
	baseline := buildTeamTree(all)
	baselineRoots := rootIDs(baseline)
	wantTopChildren := childIDs(nodeByID(baseline, "root"))

	var wg sync.WaitGroup
	errs := make(chan string, 16)
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() {
				if r := recover(); r != nil {
					errs <- fmt.Sprintf("panicked: %v", r)
				}
			}()
			roots := buildTeamTree(all)
			if got := rootIDs(roots); !reflect.DeepEqual(got, baselineRoots) {
				errs <- fmt.Sprintf("roots unstable: %v", got)
				return
			}
			if got := childIDs(nodeByID(roots, "root")); !reflect.DeepEqual(got, wantTopChildren) {
				errs <- fmt.Sprintf("children unstable: %v", got)
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
}

func nodeByID(roots []*TeamNode, id string) *TeamNode {
	for _, r := range roots {
		if r.ID == id {
			return r
		}
		for _, c := range r.Children {
			if c.ID == id {
				return c
			}
		}
	}
	return nil
}
