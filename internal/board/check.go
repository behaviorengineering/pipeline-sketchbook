package board

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// name is what an id may look like, because ids become file names and links.
var name = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// checker gathers every problem in a mission, so one run shows them all.
type checker struct {
	mission  *Mission
	record   string
	runs     map[string]stamp
	events   map[int]Event
	problems []string
}

func check(m *Mission, record string, runs map[string]stamp) []string {
	c := &checker{mission: m, record: record, runs: runs, events: map[int]Event{}}
	for _, e := range m.Events {
		c.events[e.ID] = e
	}
	c.need(m.ID != "" && m.Title != "" && m.Goal != "", "mission.yaml needs an id, a title and a goal")
	c.need(name.MatchString(m.ID) && m.ID != "index", "the mission's id uses only small letters, digits and hyphens, and is not index: "+m.ID)
	c.need(len(m.Boards) > 0, "the mission has no boards")
	c.need(m.ScoreBoard == "" || m.Board(m.ScoreBoard) != nil, "score_board names no board: "+m.ScoreBoard)
	seen := map[string]bool{}
	for _, b := range m.Boards {
		c.need(!seen[b.ID], "two boards share the id "+b.ID)
		seen[b.ID] = true
		c.board(b)
	}
	if len(c.problems) == 0 {
		_, loop := m.Layers()
		c.need(loop == "", "the boards lead in a circle through "+loop)
	}
	return c.problems
}

func (c *checker) need(ok bool, problem string) {
	if !ok {
		c.problems = append(c.problems, problem)
	}
}

func (c *checker) board(b *Board) {
	at := func(s string) string { return "board " + b.ID + ": " + s }
	c.need(b.ID != "" && b.Title != "" && b.Question != "", at("needs an id, a title and a question"))
	c.need(name.MatchString(b.ID), at("an id uses only small letters, digits and hyphens"))
	c.need(slices.Contains([]Status{StatusDone, StatusTesting, StatusParked, StatusPlanned}, b.Status),
		at("status is done, testing, parked or planned"))
	c.need(b.Parent == "" || c.mission.Board(b.Parent) != nil && b.Parent != b.ID, at("parent names no other board: "+b.Parent))
	for _, l := range b.LeadsTo {
		c.need(c.mission.Board(l.Board) != nil, at("leads_to names no board: "+l.Board))
		c.need(l.Why != "", at("leads_to needs a why"))
	}
	c.need(b.PassMark == nil || b.PassMark.Percent > 0 && b.PassMark.Percent <= 100 && b.PassMark.SetBy != "",
		at("pass_mark needs a percent from 1 to 100 and who set it"))
	if b.Table != "" {
		c.need(strings.HasSuffix(b.Table, ".html"), at("table names a web page that ends in .html: "+b.Table))
		c.inRecord("table", b.Table, at)
	}
	if b.Status == StatusPlanned {
		return
	}
	c.need(b.Lesson != "", at("needs a lesson, even if it is what we don't know yet"))
	c.need(len(b.Measures) > 0 && len(b.Experiments) > 0, at("needs a measure and an experiment"))
	c.need(len(b.Limits) > 0, at("needs its limits"))
	c.need(b.Beat == "" || b.Experiment(b.Beat) != nil, at("beat names no experiment: "+b.Beat))
	measures := map[string]bool{}
	for _, m := range b.Measures {
		c.need(m.ID != "" && m.Hit != "" && m.Miss != "", at("a measure needs an id, a hit name and a miss name"))
		measures[m.ID] = true
	}
	seen := map[string]bool{}
	for _, e := range b.Experiments {
		c.need(!seen[e.ID], at("two experiments share the id "+e.ID))
		seen[e.ID] = true
		c.experiment(b, e, measures)
	}
}

func (c *checker) experiment(b *Board, e *Experiment, measures map[string]bool) {
	at := func(s string) string { return fmt.Sprintf("board %s, experiment %s: %s", b.ID, e.ID, s) }
	c.need(name.MatchString(e.ID), at("an id uses only small letters, digits and hyphens"))
	c.need(e.Name != "" && e.Changed != "" && e.Setup != "" && e.Learned != "",
		at("needs a name, what changed, what it was tested on, and what we learned"))
	c.need(slices.Contains([]Verdict{VerdictStart, VerdictSupported, VerdictNotSupported, VerdictUnclear}, e.Verdict),
		at("verdict is start, supported, not supported or unclear"))
	if e.Verdict != VerdictStart {
		c.need(e.Hypothesis != "", at("needs a hypothesis"))
		c.need(e.Written == "before" || e.Written == "after", at("hypothesis_written is before or after"))
	}
	c.need(len(e.Results) > 0, at("has no result"))
	for id, r := range e.Results {
		c.need(measures[id], at("has a result for a measure the board doesn't have: "+id))
		c.need(r != nil && r.Total > 0 && r.Got >= 0 && r.Got <= r.Total, at("result "+id+" is not a count out of a total"))
	}
	for _, path := range e.Evidence {
		c.inRecord("evidence", path, at)
	}
	c.times(e, at)
}

// inRecord refuses a path that is missing or that leaves the record.
func (c *checker) inRecord(what, path string, at func(string) string) {
	if !filepath.IsLocal(path) {
		c.need(false, at(what+" sits inside the record: "+path))
		return
	}
	f, err := os.OpenInRoot(c.record, path)
	c.need(err == nil, at(what+" is missing, or links out of the record: "+path))
	if err == nil {
		_ = f.Close()
	}
}

// times dates an experiment from its own log entries and runs, so nobody types a date that the record contradicts.
func (c *checker) times(e *Experiment, at func(string) string) {
	var stamps []stamp
	for _, id := range e.LogIDs {
		ev, ok := c.events[id]
		c.need(ok, at(fmt.Sprintf("the log has no entry %d", id)))
		stamps = append(stamps, stamp{Time: ev.At})
	}
	for _, id := range e.RunIDs {
		s, ok := c.runs[id]
		c.need(ok, at("runs has no entry "+id))
		stamps = append(stamps, s)
	}
	if e.When != "" {
		c.need(len(stamps) == 0, at("has both a when and a record to date it from; drop the when"))
		stamps = append(stamps, parseTime(e.When))
	}
	for _, s := range stamps {
		if s.IsZero() {
			continue
		}
		if e.Start.IsZero() || s.Before(e.Start) {
			e.Start = s.Time
		}
		if s.After(e.End) {
			e.End = s.Time
		}
	}
	c.need(!e.Start.IsZero(), at("has no date: name its log entries or runs, or give a when"))
}
