// Package board reads a mission's boards, checks them against the mission's own record, and works out what changed.
package board

import (
	"fmt"
	"path/filepath"
	"slices"
	"time"
)

// Verdict says what an experiment showed about its hypothesis.
type Verdict string

// The verdicts an experiment can have.
const (
	VerdictStart        Verdict = "start"
	VerdictSupported    Verdict = "supported"
	VerdictNotSupported Verdict = "not supported"
	VerdictUnclear      Verdict = "unclear"
)

// Status says where a board stands.
type Status string

// The states a board can be in.
const (
	StatusDone    Status = "done"
	StatusTesting Status = "testing"
	StatusParked  Status = "parked"
	StatusPlanned Status = "planned"
)

// Mission is one goal and the boards that work towards it.
type Mission struct {
	ID         string   `yaml:"id"`
	Title      string   `yaml:"title"`
	Goal       string   `yaml:"goal"`
	Summary    string   `yaml:"summary"`
	ScoreBoard string   `yaml:"score_board"` // The board whose first measure is the mission's own score.
	Record     string   `yaml:"record"`      // The folder that holds the log, the runs and the evidence.
	Log        string   `yaml:"log"`         // A run-mission log, inside the record.
	Runs       string   `yaml:"runs"`        // A record-benchmark register, inside the record.
	Boards     []*Board `yaml:"-"`
	Events     []Event  `yaml:"-"`
}

// Board is one question, and the experiments that tried to answer it, oldest version first.
type Board struct {
	ID          string        `yaml:"id"`
	Title       string        `yaml:"title"`
	Short       string        `yaml:"short"`   // The board in two or three words, for links and the map.
	Outcome     string        `yaml:"outcome"` // What the tests showed, in a few words, for the map.
	Question    string        `yaml:"question"`
	Because     string        `yaml:"because"` // Why it was run. Without it, the page uses the finding on the arrow that leads here.
	Answer      string        `yaml:"answer"`  // The question's answer in a word or a few, which the page shows largest.
	Status      Status        `yaml:"status"`
	Parent      string        `yaml:"parent"`
	Lesson      string        `yaml:"lesson"`
	LeadsTo     []Link        `yaml:"leads_to"`
	PassMark    *PassMark     `yaml:"pass_mark"`
	Beat        string        `yaml:"beat"` // The experiment the next one has to beat.
	Measures    []Measure     `yaml:"measures"`
	Conditions  []string      `yaml:"conditions"` // What every experiment says about how it ran, such as the model and the passes.
	Experiments []*Experiment `yaml:"experiments"`
	Price       string        `yaml:"price"`    // What each price pays for, such as the whole run.
	NoPrice     string        `yaml:"no_price"` // Why the board gives no price.
	Limits      []string      `yaml:"limits"`
	Table       string        `yaml:"table"` // A web page inside the record that holds the full benchmark table.
}

// Link says which board a lesson led to, and why.
type Link struct {
	Board string `yaml:"board"`
	Why   string `yaml:"why"`
}

// PassMark is the share of the first measure that counts as good enough.
type PassMark struct {
	Percent int    `yaml:"percent"`
	SetBy   string `yaml:"set_by"`
}

// Measure is one count: how many were right out of a total, and what the rest are called.
type Measure struct {
	ID   string `yaml:"id"`
	Hit  string `yaml:"hit"`
	Miss string `yaml:"miss"`
}

// Experiment is one column: what we thought, what we changed, what happened and what we decided.
type Experiment struct {
	ID         string            `yaml:"id"`
	Name       string            `yaml:"name"`
	Hypothesis string            `yaml:"hypothesis"`
	Written    string            `yaml:"hypothesis_written"` // "before" the run, or "after" it.
	Changed    string            `yaml:"changed"`
	Repeats    string            `yaml:"repeats"`    // The earlier experiment this one runs again, in place of changed.
	Setup      string            `yaml:"setup"`      // What it was tested on. Results compare only inside one setup.
	Conditions map[string]string `yaml:"conditions"` // One answer for each condition the board names.
	Price      string            `yaml:"price"`      // What this experiment cost, for the thing the board prices.
	Results    map[string]*Count `yaml:"results"`
	Verdict    Verdict           `yaml:"verdict"`
	Learned    string            `yaml:"learned"`
	Decision   string            `yaml:"decision"`
	LogIDs     []int             `yaml:"log"`
	RunIDs     []string          `yaml:"runs"`
	Evidence   []string          `yaml:"evidence"`
	When       string            `yaml:"when"` // Only for an experiment with no log event and no run.

	Start time.Time `yaml:"-"`
	End   time.Time `yaml:"-"`
}

// Count is a number out of its total.
type Count struct {
	Got, Total int
}

// Percent is the share, rounded to a whole number.
func (c Count) Percent() int { return (200*c.Got + c.Total) / (2 * c.Total) }

// Event is one dated entry in the mission's log.
type Event struct {
	ID       int
	At       time.Time
	Kind     string
	Title    string
	Note     string
	DateOnly bool
	Run      string // The run this entry stands for, when the mission keeps no log.
}

// Board finds a board by id.
func (m *Mission) Board(id string) *Board {
	for _, b := range m.Boards {
		if b.ID == id {
			return b
		}
	}
	return nil
}

// Children lists the boards that sit inside another.
func (m *Mission) Children(id string) []*Board {
	var out []*Board
	for _, b := range m.Boards {
		if b.Parent == id {
			out = append(out, b)
		}
	}
	return out
}

// Latest is the newest experiment by date that has the board's first measure.
func (b *Board) Latest() *Experiment {
	var latest *Experiment
	for _, e := range b.Experiments {
		if len(b.Measures) == 0 || e.Results[b.Measures[0].ID] == nil {
			continue
		}
		if latest == nil || !e.Start.Before(latest.Start) {
			latest = e
		}
	}
	return latest
}

// ChangedAt says what the experiment at index i changed. A repeat names the version it runs again, by its number on the page.
func (b *Board) ChangedAt(i int) string {
	e := b.Experiments[i]
	if e.Repeats == "" {
		return e.Changed
	}
	of := slices.Index(b.Experiments, b.Experiment(e.Repeats)) + 1
	return fmt.Sprintf("Version %d run again, with nothing changed, to see if its result holds", of)
}

// Experiment finds an experiment by id.
func (b *Board) Experiment(id string) *Experiment {
	for _, e := range b.Experiments {
		if e.ID == id {
			return e
		}
	}
	return nil
}

// RecordDir is the folder the mission's record sits in, for a mission loaded from dir.
func (m *Mission) RecordDir(dir string) string {
	if filepath.IsAbs(m.Record) {
		return m.Record
	}
	return filepath.Join(dir, m.Record)
}
