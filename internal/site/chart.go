package site

import (
	"fmt"

	"github.com/behaviorengineering/pipeline-sketchbook/internal/board"
)

// chart is one measure drawn left to right, one point per experiment.
type chart struct {
	Hit           string
	Width, Height int
	PassY         float64
	PassLabel     string
	Points        []point
	Lines         []line
}

type point struct {
	X, Y    float64
	Verdict board.Verdict
	Title   string
}

type line struct {
	X1, Y1, X2, Y2 float64
	Move           board.Move
	Far            bool // Joins two experiments that do not sit side by side.
}

// frame is the space a chart is drawn in.
type frame struct {
	left, column, top, plot, bottom int
}

func (f frame) y(c board.Count) float64 {
	return float64(f.top) + float64(f.plot)*(1-float64(c.Got)/float64(c.Total))
}

func drawChart(b *board.Board, m board.Measure, pass *board.PassMark, f frame) chart {
	c := chart{
		Hit:    m.Hit,
		Width:  f.left + f.column*len(b.Experiments),
		Height: f.top + f.plot + f.bottom,
	}
	if pass != nil {
		c.PassY = f.y(board.Count{Got: pass.Percent, Total: 100})
		c.PassLabel = fmt.Sprintf("pass mark %d%%", pass.Percent)
	}
	x := func(i int) float64 { return float64(f.left) + float64(f.column)*(float64(i)+0.5) }
	for i, e := range b.Experiments {
		r := e.Results[m.ID]
		if r == nil {
			continue
		}
		p := point{
			X: x(i), Y: f.y(*r), Verdict: e.Verdict,
			Title: fmt.Sprintf("%s: %d of %d %s", e.Name, r.Got, r.Total, m.Hit),
		}
		c.Points = append(c.Points, p)
		if ch := b.ChangeAt(i, m.ID); ch.From >= 0 {
			c.Lines = append(c.Lines, line{
				X1: x(ch.From), Y1: f.y(*b.Experiments[ch.From].Results[m.ID]), X2: p.X, Y2: p.Y,
				Move: ch.Move, Far: ch.From != i-1,
			})
		}
	}
	return c
}

func mark(v board.Verdict) string {
	switch v {
	case board.VerdictSupported:
		return "✓"
	case board.VerdictNotSupported:
		return "✕"
	case board.VerdictUnclear:
		return "?"
	case board.VerdictStart:
		return "•"
	}
	return ""
}
