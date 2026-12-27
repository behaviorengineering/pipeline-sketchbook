package board

import "fmt"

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
		c := compare(*before, *now)
		c.From = j
		if j != i-1 {
			c.Text += ", against " + b.Experiments[j].Name
		}
		return c
	}
	if !earlier {
		return Change{From: -1}
	}
	return Change{Move: MoveOffScale, Text: "a new test, so nothing earlier compares", From: -1}
}

func compare(before, now Count) Change {
	step, up, down := now.Got-before.Got, "more", "fewer"
	if now.Total != before.Total {
		step, up, down = now.Percent()-before.Percent(), "points up", "points down"
	}
	switch {
	case step > 0:
		return Change{Move: MoveBetter, Text: fmt.Sprintf("%d %s", step, up)}
	case step < 0:
		return Change{Move: MoveWorse, Text: fmt.Sprintf("%d %s", -step, down)}
	default:
		return Change{Move: MoveSame, Text: "no change"}
	}
}
