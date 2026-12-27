package site

import (
	"fmt"
	"slices"
	"time"

	"github.com/behaviorengineering/pipeline-sketchbook/internal/board"
)

// The sizes of the mission map, in pixels.
const (
	cardWidth  = 244
	cardHeight = 324
	gapAcross  = 20
	gapDown    = 54
)

type mapView struct {
	Width, Height int
	Cards         []card
	Arrows        []arrow
}

type card struct {
	Board   *board.Board
	X, Y    int
	Whys    []string
	Spark   *chart
	Result  string
	Verdict tally
}

type arrow struct{ Path string }

// tally counts how a board's experiments came out.
type tally struct{ Supported, NotSupported, Unclear, Start int }

// Tested is how many experiments had a hypothesis.
func (t tally) Tested() int { return t.Supported + t.NotSupported + t.Unclear }

func (t tally) plus(o tally) tally {
	return tally{t.Supported + o.Supported, t.NotSupported + o.NotSupported, t.Unclear + o.Unclear, t.Start + o.Start}
}

func tallyOf(b *board.Board) tally {
	var t tally
	for _, e := range b.Experiments {
		switch e.Verdict {
		case board.VerdictSupported:
			t.Supported++
		case board.VerdictNotSupported:
			t.NotSupported++
		case board.VerdictUnclear:
			t.Unclear++
		case board.VerdictStart:
			t.Start++
		}
	}
	return t
}

func drawMap(m *board.Mission) mapView {
	layers, _ := m.Layers()
	widest := 0
	for _, l := range layers {
		widest = max(widest, len(l))
	}
	v := mapView{
		Width:  widest*(cardWidth+gapAcross) - gapAcross,
		Height: len(layers)*(cardHeight+gapDown) - gapDown,
	}
	whys := map[string][]string{}
	for _, b := range m.Boards {
		for _, l := range b.LeadsTo {
			whys[l.Board] = append(whys[l.Board], l.Why)
		}
	}
	at := map[string]card{}
	for row, l := range layers {
		indent := (v.Width - (len(l)*(cardWidth+gapAcross) - gapAcross)) / 2
		for i, b := range l {
			c := card{Board: b, X: indent + i*(cardWidth+gapAcross), Y: row * (cardHeight + gapDown), Whys: whys[b.ID], Verdict: tallyOf(b)}
			if len(b.Experiments) > 0 {
				f := frame{left: 6, column: (cardWidth - 42) / len(b.Experiments), top: 12, plot: 40, bottom: 12}
				s := drawChart(b, b.Measures[0], b.PassMark, f)
				c.Spark = &s
				if e := b.Latest(); e != nil {
					r := e.Results[b.Measures[0].ID]
					c.Result = fmt.Sprintf("Latest: %d of %d", r.Got, r.Total)
				}
			}
			at[b.ID] = c
			v.Cards = append(v.Cards, c)
		}
	}
	for _, b := range m.Boards {
		for _, l := range b.LeadsTo {
			from, to := at[b.ID], at[l.Board]
			x1, y1 := from.X+cardWidth/2, from.Y+cardHeight
			x2, y2 := to.X+cardWidth/2, to.Y-7
			bend := gapDown / 2
			v.Arrows = append(v.Arrows, arrow{Path: fmt.Sprintf("M%d %dC%d %d %d %d %d %d", x1, y1, x1, y1+bend, x2, y2-bend, x2, y2)})
		}
	}
	return v
}

// mostDots is the largest total still drawn as dots a reader can count.
const mostDots = 20

// score is the mission's own number, drawn as one dot for each thing counted.
type score struct {
	Board *board.Board
	Exp   *board.Experiment
	Hit   string
	Count board.Count
	Dots  []bool
}

func scoreOf(m *board.Mission) *score {
	b := m.Board(m.ScoreBoard)
	if b == nil || b.Latest() == nil {
		return nil
	}
	e := b.Latest()
	r := e.Results[b.Measures[0].ID]
	s := &score{Board: b, Exp: e, Hit: b.Measures[0].Hit, Count: *r}
	if r.Total <= mostDots {
		for i := range r.Total {
			s.Dots = append(s.Dots, i < r.Got)
		}
	}
	return s
}

// boardView is one board as a picture: a chart over a column for each experiment.
type boardView struct {
	Mission  *board.Mission
	Board    *board.Board
	Way      trail
	Near     near
	Children []*board.Board
	From     []link
	To       []link
	Charts   []chart
	Rows     []resultRow
	Tally    tally
	Lead     string
	Events   []entry
	Width    int
}

type link struct {
	Board *board.Board
	Why   string
}

type resultRow struct {
	Measure board.Measure
	Cells   []cell
}

type cell struct {
	Count  *board.Count
	Rest   *board.Count
	Change board.Change
}

// entry is a dated event and the experiments that rest on it.
type entry struct {
	board.Event
	Uses []use
}

type use struct {
	Board *board.Board
	Exp   *board.Experiment
}

// The sizes of a board's columns, shared by its charts and its table.
const (
	labelWidth  = 190
	columnWidth = 262
)

func viewBoard(m *board.Mission, b *board.Board) boardView {
	v := boardView{
		Mission: m, Board: b, Way: wayTo(m, m.Board(b.Parent), b.Title, ""), Near: nearTo(m, b), Children: m.Children(b.ID), Tally: tallyOf(b),
		Width: labelWidth + columnWidth*len(b.Experiments),
	}
	for _, other := range m.Boards {
		for _, l := range other.LeadsTo {
			if l.Board == b.ID {
				v.From = append(v.From, link{other, l.Why})
			}
		}
	}
	for _, l := range b.LeadsTo {
		v.To = append(v.To, link{m.Board(l.Board), l.Why})
	}
	for i, ms := range b.Measures {
		pass := b.PassMark
		if i > 0 {
			pass = nil // The pass mark belongs to the first measure.
		}
		v.Charts = append(v.Charts, drawChart(b, ms, pass, frame{left: labelWidth, column: columnWidth, top: 44, plot: 130, bottom: 26}))
		v.Rows = append(v.Rows, resultsOf(b, ms))
	}
	v.Lead = lead(b, v.Tally)
	for _, en := range timeline(m) {
		if slices.ContainsFunc(en.Uses, func(u use) bool { return u.Board == b }) {
			v.Events = append(v.Events, en)
		}
	}
	return v
}

func resultsOf(b *board.Board, ms board.Measure) resultRow {
	row := resultRow{Measure: ms}
	for i, e := range b.Experiments {
		c := cell{Count: e.Results[ms.ID], Change: b.ChangeAt(i, ms.ID)}
		if c.Count != nil {
			rest := c.Count.Rest()
			c.Rest = &rest
		}
		row.Cells = append(row.Cells, c)
	}
	return row
}

// lead says the board's main result in one sentence, from the numbers.
func lead(b *board.Board, t tally) string {
	e := b.Latest()
	if e == nil {
		return "No experiment has run on this board yet."
	}
	ms := b.Measures[0]
	now := e.Results[ms.ID]
	s := fmt.Sprintf("%s: %d of %d on the latest test, “%s”.", ms.Hit, now.Got, now.Total, e.Name)
	if b.PassMark != nil {
		word := "short of"
		if now.Got*100 >= b.PassMark.Percent*now.Total {
			word = "over"
		}
		s += fmt.Sprintf(" That is %s the pass mark of %d%%.", word, b.PassMark.Percent)
	}
	return s + fmt.Sprintf(" Ideas tested: %d. Worked: %d. Did not: %d. Unclear: %d.", t.Tested(), t.Supported, t.NotSupported, t.Unclear)
}

// timeline pairs every dated event with the experiments that cite it.
func timeline(m *board.Mission) []entry {
	byLog, byRun := map[int][]use{}, map[string][]use{}
	for _, b := range m.Boards {
		for _, e := range b.Experiments {
			for _, id := range e.LogIDs {
				byLog[id] = append(byLog[id], use{b, e})
			}
			for _, id := range e.RunIDs {
				byRun[id] = append(byRun[id], use{b, e})
			}
		}
	}
	out := make([]entry, 0, len(m.Events))
	for _, ev := range m.Events {
		en := entry{Event: ev}
		if ev.Run != "" {
			en.Uses = byRun[ev.Run]
		} else {
			en.Uses = byLog[ev.ID]
		}
		out = append(out, en)
	}
	return out
}

// day is one date on the mission's timeline.
type day struct {
	Date    string
	Entries []entry
}

// days groups the entries worth a reader's time: tests, decisions, and changes of plan.
func days(entries []entry) []day {
	var out []day
	for _, e := range entries {
		switch e.Kind {
		case "stop", "run", "branch", "decision.closed", "milestone.reached", "objective.met":
		default:
			continue
		}
		d := e.At.Format("Monday 2 January 2006")
		if len(out) == 0 || out[len(out)-1].Date != d {
			out = append(out, day{Date: d})
		}
		out[len(out)-1].Entries = append(out[len(out)-1].Entries, e)
	}
	return out
}

func when(e *board.Experiment) string {
	const layout = "2 Jan 2006"
	from, to := e.Start.Format(layout), e.End.Format(layout)
	if from == to {
		return from
	}
	return from + " to " + to
}

func clock(e board.Event) string {
	if e.DateOnly || e.At.Equal(e.At.Truncate(24*time.Hour)) {
		return ""
	}
	return e.At.Format("15:04")
}

func kindWord(kind string) string {
	switch kind {
	case "stop", "run":
		return "Test or step"
	case "decision.closed":
		return "Decision"
	case "branch":
		return "Change of plan"
	case "milestone.reached":
		return "Milestone"
	case "objective.met":
		return "Goal met"
	default:
		return kind
	}
}
