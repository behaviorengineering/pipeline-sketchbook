package site

import (
	"testing"

	"github.com/behaviorengineering/pipeline-sketchbook/internal/board"
)

// TestTreeKeepsEachBranchTogether lays out two branches with two boards each, beside a stack of planned boards.
func TestTreeKeepsEachBranchTogether(t *testing.T) {
	leads := func(ids ...string) (out []board.Link) {
		for _, id := range ids {
			out = append(out, board.Link{Board: id, Why: "why"})
		}
		return out
	}
	m := &board.Mission{Boards: []*board.Board{
		{ID: "root", LeadsTo: leads("tea", "coffee", "milk", "sugar")},
		{ID: "tea", LeadsTo: leads("tea-one", "tea-two")},
		{ID: "coffee", LeadsTo: leads("coffee-one", "coffee-two")},
		{ID: "milk", Status: board.StatusPlanned},
		{ID: "sugar", Status: board.StatusPlanned},
		{ID: "tea-one"},
		{ID: "coffee-one"},
		{ID: "tea-two"},
		{ID: "coffee-two"},
	}}
	at := newTree(m).spots
	for _, p := range []string{"tea", "coffee"} {
		if got, want := at[p].x, (at[p+"-one"].x+at[p+"-two"].x)/2; got != want {
			t.Errorf("%s is at %d, want %d, over the middle of its boards", p, got, want)
		}
	}
	if at["coffee-one"].x-at["tea-two"].x-cardWidth < gapBranch {
		t.Error("the two branches need more air between them than boards of one branch")
	}
	if at["milk"].x != at["sugar"].x || at["milk"].y >= at["sugar"].y {
		t.Error("planned boards with nothing below them should be stacked")
	}
	if tr := newTree(m); tr.middle != at["root"].x+cardWidth/2 {
		t.Error("the tree should start at the middle of its first board")
	}
	if root := at["root"]; root.y != 0 || at["tea"].y != cardHeight+gapDown {
		t.Error("each step should sit one row below the last")
	}
}
