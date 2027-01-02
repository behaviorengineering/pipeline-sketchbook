package board

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// How long the words on the map may be, so its titles stay quiet and its links stay short.
const (
	longestShort   = 28
	longestOutcome = 80
	longestAnswer  = 24
)

// The two conditions that go together: a table that says which model ran also says how many times it read.
const (
	conditionModel  = "Model"
	conditionPasses = "Passes over each piece"
)

// nothing finds a change that tells the reader nothing.
var nothing = regexp.MustCompile(`(?i)^\s*(nothing|none|no changes?)\b`)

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

// words checks the short texts that a page shows large, or in little room.
func (c *checker) words(b *Board, at func(string) string) {
	c.need(b.Short != "" && utf8.RuneCountInString(b.Short) <= longestShort,
		at(fmt.Sprintf("needs short, its name in at most %d characters, for links and the map", longestShort)))
	c.need(utf8.RuneCountInString(b.Answer) <= longestAnswer && (b.Answer == "" || len(b.Experiments) > 0),
		at(fmt.Sprintf("answer is at most %d characters, and only a board with experiments has one", longestAnswer)))
	c.need(utf8.RuneCountInString(b.Outcome) <= longestOutcome && !strings.HasSuffix(b.Outcome, "?"),
		at(fmt.Sprintf("outcome is an answer, not a question, in at most %d characters", longestOutcome)))
}

func (c *checker) board(b *Board) {
	at := func(s string) string { return "board " + b.ID + ": " + s }
	c.need(b.ID != "" && b.Title != "" && b.Question != "", at("needs an id, a title and a question"))
	c.need(name.MatchString(b.ID), at("an id uses only small letters, digits and hyphens"))
	c.words(b, at)
	c.need(slices.Contains([]Status{StatusDone, StatusTesting, StatusParked, StatusPlanned}, b.Status),
		at("status is done, testing, parked or planned"))
	c.need(b.Parent == "" || c.mission.Board(b.Parent) != nil && b.Parent != b.ID, at("parent names no other board: "+b.Parent))
	if p := c.mission.Board(b.Parent); p != nil {
		c.need(slices.ContainsFunc(p.LeadsTo, func(l Link) bool { return l.Board == b.ID }),
			at("its parent does not lead to it, so the map would not show it there: add it to the leads_to of "+b.Parent))
	}
	for _, l := range b.LeadsTo {
		c.need(c.mission.Board(l.Board) != nil, at("leads_to names no board: "+l.Board))
		c.need(l.Why != "", at("leads_to needs a why"))
	}
	c.need(b.PassMark == nil || b.PassMark.Percent > 0 && b.PassMark.Percent <= 100 && b.PassMark.SetBy != "",
		at("pass_mark needs a percent from 1 to 100 and who set it"))
	if b.Table != "" {
		c.need(strings.HasSuffix(b.Table, ".html"), at("table names a web page that ends in .html: "+b.Table))
		if c.inRecord("table", b.Table, at) && len(b.Experiments) > 1 {
			c.benchmark(b, at)
		}
	}
	if b.Status == StatusPlanned {
		return
	}
	c.need(b.Outcome != "", at("needs outcome, what its tests showed in a few words"))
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
	c.repeats(b)
	if b.Table == "" {
		c.columns(b, at)
	}
}

// columns checks what a board's own table needs: one version to beat, and the oldest version first in the file.
func (c *checker) columns(b *Board, at func(string) string) {
	c.need(b.Beat != "" || len(b.Experiments) < 2, at("needs beat, the id of the experiment the next one has to beat"))
	c.need(len(b.Conditions) > 0 || len(b.Experiments) < 2, at("needs conditions, such as the model and the passes over each piece"))
	c.need(!slices.Contains(b.Conditions, conditionModel) || slices.Contains(b.Conditions, conditionPasses),
		at("says which model ran, so it needs the condition "+conditionPasses+" too"))
	c.price(b, at)
	c.sameKind(b, at)
	for i, e := range b.Experiments {
		if i > 0 {
			before := b.Experiments[i-1]
			c.need(!e.Start.Before(before.Start), at(fmt.Sprintf("lists %s after %s, which ran later: put the oldest first", e.ID, before.ID)))
		}
	}
}

// repeats checks that a test run again names the version it repeats, and runs it the same way.
func (c *checker) repeats(b *Board) {
	for i, e := range b.Experiments {
		at := func(s string) string { return fmt.Sprintf("board %s, experiment %s: %s", b.ID, e.ID, s) }
		c.need(!nothing.MatchString(e.Changed), at("says nothing changed. Name the experiment it runs again in repeats instead"))
		if e.Repeats == "" {
			continue
		}
		c.need(e.Changed == "", at("has both changed and repeats. Keep one"))
		of := slices.Index(b.Experiments, b.Experiment(e.Repeats))
		if of < 0 || of >= i {
			c.need(false, at("repeats names no earlier experiment: "+e.Repeats))
			continue
		}
		first := b.Experiments[of]
		c.need(first.Setup == e.Setup && maps.Equal(first.Conditions, e.Conditions),
			at("does not run "+e.Repeats+" again, because its setup or conditions differ"))
	}
}

func (c *checker) experiment(b *Board, e *Experiment, measures map[string]bool) {
	at := func(s string) string { return fmt.Sprintf("board %s, experiment %s: %s", b.ID, e.ID, s) }
	c.need(name.MatchString(e.ID), at("an id uses only small letters, digits and hyphens"))
	c.need(e.Name != "" && (e.Changed != "" || e.Repeats != "") && e.Setup != "" && e.Learned != "",
		at("needs a name, what changed, what it was tested on, and what we learned"))
	c.need(slices.Contains([]Verdict{VerdictStart, VerdictSupported, VerdictNotSupported, VerdictUnclear}, e.Verdict),
		at("verdict is start, supported, not supported or unclear"))
	if e.Verdict != VerdictStart {
		c.need(e.Hypothesis != "", at("needs a hypothesis"))
		c.need(e.Written == "before" || e.Written == "after", at("hypothesis_written is before or after"))
	}
	for _, k := range b.Conditions {
		c.need(e.Conditions[k] != "", at("does not say its condition: "+k))
	}
	for k := range e.Conditions {
		c.need(slices.Contains(b.Conditions, k), at("has a condition the board doesn't name: "+k))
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
func (c *checker) inRecord(what, path string, at func(string) string) bool {
	if !filepath.IsLocal(path) {
		c.need(false, at(what+" sits inside the record: "+path))
		return false
	}
	f, err := os.OpenInRoot(c.record, path)
	c.need(err == nil, at(what+" is missing, or links out of the record: "+path))
	if err == nil {
		_ = f.Close()
	}
	return err == nil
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
