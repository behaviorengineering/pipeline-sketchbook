package site

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/behaviorengineering/pipeline-sketchbook/internal/board"
)

// The sizes of the mission map, in pixels.
const (
	cardWidth  = 244
	cardHeight = 324
	gapAcross  = 20
	gapBranch  = 64 // Between boards that came from different ones, so each branch reads as its own.
	gapDown    = 54
)

type mapView struct {
	Width, Height int
	Left, Right   int // How far the map reaches on each side of where it starts.
	Cards         []card
	Arrows        []arrow
}

type card struct {
	Board   *board.Board
	X, Y    int
	Above   string // The board this one is drawn under.
	Whys    []string
	Spark   *chart
	Result  string
	Answer  string // The first sentence of the lesson, for the story of the route.
	Verdict tally
}

type arrow struct{ From, To, Path string }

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
	t := newTree(m)
	width, height := t.size()
	v := mapView{Width: width, Height: height, Left: t.middle, Right: width - t.middle}
	whys := map[string][]string{}
	for _, b := range m.Boards {
		for _, l := range b.LeadsTo {
			whys[l.Board] = append(whys[l.Board], l.Why)
			v.Arrows = append(v.Arrows, arrow{From: b.ID, To: l.Board, Path: t.path(b.ID, l.Board)})
		}
	}
	for _, b := range m.Boards {
		at := t.spots[b.ID]
		c := card{Board: b, X: at.x, Y: at.y, Above: t.above[b.ID], Whys: whys[b.ID], Verdict: tallyOf(b)}
		if len(b.Experiments) > 0 {
			c.Answer, _ = answerOf(b)
			f := frame{left: 6, column: (cardWidth - 42) / len(b.Experiments), top: 12, plot: 40, bottom: 12}
			s := drawChart(b, b.Measures[0], b.PassMark, f)
			c.Spark = &s
			if e := b.Latest(); e != nil {
				r := e.Results[b.Measures[0].ID]
				c.Result = fmt.Sprintf("%s: %d of %d", b.Measures[0].Hit, r.Got, r.Total)
			}
		}
		v.Cards = append(v.Cards, c)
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

// boardView is one board: its answer, then every version side by side.
type boardView struct {
	Mission     *board.Mission
	Board       *board.Board
	Way         trail
	Near        near
	Children    []*board.Board
	Because     string // Why the board was run.
	First, Rest string // The board's lesson, with its first sentence apart.
	Setup       string // What every version was tested on, when it is the same for all.
	Columns     []column
	Rows        []resultRow
	Files       []string
	Width       int
}

// column is one version. A board shows the newest first, and each keeps its number, which counts from the oldest.
type column struct {
	*board.Experiment
	Number int
	Beat   bool // The version the next one has to beat.
	Change string
}

func columnsOf(b *board.Board) []column {
	var out []column
	for i, e := range slices.Backward(b.Experiments) {
		out = append(out, column{Experiment: e, Number: i + 1, Beat: e.ID == b.Beat, Change: b.ChangedAt(i)})
	}
	return out
}

type resultRow struct {
	Measure board.Measure
	Cells   []cell
}

type cell struct {
	Count  *board.Count
	Change board.Change
	Beat   bool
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

// The sizes of a board's columns. Four versions fit beside the list of siblings on a laptop.
const (
	labelWidth  = 200
	columnWidth = 232
)

// firstStop ends a sentence, with the bold that closes on it.
var firstStop = regexp.MustCompile(`\.(?:\*\*)? `)

// answerOf splits a board's lesson after its first sentence, which is the answer.
func answerOf(b *board.Board) (first, rest string) {
	if end := firstStop.FindStringIndex(b.Lesson); end != nil {
		return strings.TrimSpace(b.Lesson[:end[1]]), b.Lesson[end[1]:]
	}
	return b.Lesson, ""
}

func viewBoard(m *board.Mission, b *board.Board) boardView {
	v := boardView{
		Mission: m, Board: b, Way: wayTo(m, m.Board(b.Parent), b.Short), Near: nearTo(m, b), Children: m.Children(b.ID),
		Columns: columnsOf(b),
		Width:   labelWidth + columnWidth*len(b.Experiments),
	}
	v.Because = m.WhyRun(b)
	v.First, v.Rest = answerOf(b)
	for _, ms := range b.Measures {
		v.Rows = append(v.Rows, resultsOf(b, ms))
	}
	for i, e := range b.Experiments {
		if i == 0 {
			v.Setup = e.Setup
		} else if v.Setup != e.Setup {
			v.Setup = ""
		}
		for _, path := range e.Evidence {
			if !slices.Contains(v.Files, path) {
				v.Files = append(v.Files, path)
			}
		}
	}
	return v
}

func resultsOf(b *board.Board, ms board.Measure) resultRow {
	row := resultRow{Measure: ms}
	for i, e := range slices.Backward(b.Experiments) {
		row.Cells = append(row.Cells, cell{Count: e.Results[ms.ID], Change: b.AgainstBeat(i, ms.ID), Beat: e.ID == b.Beat})
	}
	return row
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
