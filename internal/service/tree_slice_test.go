package service

import (
	"company-okr-system/internal/models"
	"testing"
)

func TestObjectiveParentsDoNotShareChildrenBacking(t *testing.T) {
	p1, p2 := &models.Objective{ID: "p1"}, &models.Objective{ID: "p2"}
	p1id, p2id := p1.ID, p2.ID
	c1, c2 := &models.Objective{ID: "c1", ParentID: &p1id}, &models.Objective{ID: "c2", ParentID: &p2id}
	nodes := map[string]*ObjectiveNode{"p1": {Objective: p1, Children: []*ObjectiveNode{}}, "p2": {Objective: p2, Children: []*ObjectiveNode{}}, "c1": {Objective: c1}, "c2": {Objective: c2}}
	wireObjectiveChildren(nodes, []*models.Objective{p1, p2, c1, c2})
	if len(nodes["p1"].Children) != 1 || nodes["p1"].Children[0].Objective.ID != "c1" {
		t.Fatalf("sibling branch contaminated: %#v", nodes["p1"].Children)
	}
}
