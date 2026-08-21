package service

import (
	"company-okr-system/internal/models"
	"testing"
)

// TestObjectiveTreeNoSiblingContamination 锁定目标树：每个子目标只挂在真实父目标下，
// 兄弟分支互不串子节点，且悬空父引用（父不在集合内）晋升为根。
func TestObjectiveTreeNoSiblingContamination(t *testing.T) {
	pid1, pid2, pidOrphan := "p1", "p2", "missing"
	c1 := &models.Objective{ID: "c1", ParentID: &pid1}
	c2 := &models.Objective{ID: "c2", ParentID: &pid2}
	c3 := &models.Objective{ID: "c3", ParentID: &pid1}
	orphan := &models.Objective{ID: "orphan", ParentID: &pidOrphan}
	p1 := &models.Objective{ID: "p1"}
	p2 := &models.Objective{ID: "p2"}
	all := []*models.Objective{p1, p2, c1, c2, c3, orphan}

	nodes := make(map[string]*ObjectiveNode, len(all))
	for _, o := range all {
		nodes[o.ID] = &ObjectiveNode{Objective: o, Children: []*ObjectiveNode{}}
	}
	roots := wireObjectiveChildren(nodes, all)

	want := map[string][]string{"p1": {"c1", "c3"}, "p2": {"c2"}, "orphan": nil}
	for id, wantKids := range want {
		got := nodeIDs(nodes[id].Children)
		if !sameSet(got, wantKids) {
			t.Errorf("node %s children = %v, want %v", id, got, wantKids)
		}
	}

	// 悬空父引用晋升为根。
	if !contains(rootIDs(roots), "orphan") {
		t.Errorf("orphan should be promoted to root, roots = %v", rootIDs(roots))
	}
	// 根集合应恰好为 {p1, p2, orphan}。
	if !sameSet(rootIDs(roots), []string{"p1", "p2", "orphan"}) {
		t.Errorf("roots = %v, want [p1 p2 orphan]", rootIDs(roots))
	}
}

func nodeIDs(ns []*ObjectiveNode) []string {
	out := make([]string, 0, len(ns))
	for _, n := range ns {
		out = append(out, n.Objective.ID)
	}
	return out
}

func rootIDs(roots []*ObjectiveNode) []string { return nodeIDs(roots) }

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func sameSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	m := make(map[string]struct{}, len(a))
	for _, x := range a {
		m[x] = struct{}{}
	}
	for _, x := range b {
		if _, ok := m[x]; !ok {
			return false
		}
	}
	return true
}
