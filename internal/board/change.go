package board

import (
	"fmt"
	"slices"
)

// Move says how a result compares with the last one from the same test.
type Move string

// The ways a result can move.
const (
	MoveNone     Move = ""         // The first version, or nothing to compare.
	MoveBetter   Move = "better"   // Improved.
	MoveWorse    Move = "worse"    // Got worse.
	MoveSame     Move = "same"     // Did not move.
	MoveOffScale Move = "offscale" // Nothing earlier was tested on the same thing.
)

// Change is a move, the words for it, and the index of the experiment it is measured from.
type Change struct {
	Move Move
	Text string
	From int
}

// ChangeAt compares one measure of the experiment at index i with the last earlier one tested on the same thing.
// Counts out of the same total compare as counts, and counts out of different totals as shares.
func (b *Board) ChangeAt(i int, measure string) Change {
	now := b.Experiments[i].Results[measure]
	if now == nil {
		return Change{From: -1}
	}
	earlier := false
	for j := i - 1; j >= 0; j-- {
		before := b.Experiments[j].Results[measure]
		if before == nil {
			continue
		}
		earlier = true
		if b.Experiments[j].Setup != b.Experiments[i].Setup {
			continue
		}
		return compare(*before, *now, j)
	}
	if !earlier {
		return Change{From: -1}
	}
	return Change{Move: MoveOffScale, Text: "a new test, so nothing earlier compares", From: -1}
}

// AgainstBeat compares one measure of the experiment at index i with the one to beat.
// An experiment tested on something else is compared with the last earlier one that shares its test.
func (b *Board) AgainstBeat(i int, measure string) Change {
	e := b.Experiments[i]
	j := slices.Index(b.Experiments, b.Experiment(b.Beat))
	if j == i || e.Results[measure] == nil {
		return Change{From: -1}
	}
	if j >= 0 && b.Experiments[j].Setup == e.Setup && b.Experiments[j].Results[measure] != nil {
		return compare(*b.Experiments[j].Results[measure], *e.Results[measure], j)
	}
	return b.ChangeAt(i, measure)
}

// compare names the experiment it measures from by its number on the page, which counts from 1.
func compare(before, now Count, from int) Change {
	n := from + 1
	step, up, down := now.Got-before.Got, "more than", "fewer than"
	if now.Total != before.Total {
		step, up, down = now.Percent()-before.Percent(), "points up from", "points down from"
	}
	switch {
	case step > 0:
		return Change{Move: MoveBetter, Text: fmt.Sprintf("%d %s version %d", step, up, n), From: from}
	case step < 0:
		return Change{Move: MoveWorse, Text: fmt.Sprintf("%d %s version %d", -step, down, n), From: from}
	default:
		return Change{Move: MoveSame, Text: fmt.Sprintf("same as version %d", n), From: from}
	}
}
