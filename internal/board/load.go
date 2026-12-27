package board

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/behaviorengineering/pipeline-sketchbook/internal/errs"
)

const missionFile = "mission.yaml"

// UnmarshalYAML reads a count written as [16, 23].
func (c *Count) UnmarshalYAML(node *yaml.Node) error {
	var pair []int
	if err := node.Decode(&pair); err != nil {
		return errs.Wrap(err, errs.CodeInvalid, "board.Count", fmt.Sprintf("line %d: a result is written as [right, total]", node.Line))
	}
	if len(pair) != 2 {
		return errs.New(errs.CodeInvalid, "board.Count", fmt.Sprintf("line %d: a result needs its total, as [right, total]", node.Line))
	}
	c.Got, c.Total = pair[0], pair[1]
	return nil
}

// Load reads the boards in dir and checks them against the mission's record.
func Load(dir string) (*Mission, error) {
	const op = "board.Load"
	m := &Mission{}
	if err := readYAML(filepath.Join(dir, missionFile), m); err != nil {
		return nil, err
	}
	paths, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
	if err != nil {
		return nil, errs.Wrap(err, errs.CodeInternal, op, "list "+dir)
	}
	sort.Strings(paths)
	for _, path := range paths {
		if filepath.Base(path) == missionFile {
			continue
		}
		b := &Board{}
		if err := readYAML(path, b); err != nil {
			return nil, err
		}
		m.Boards = append(m.Boards, b)
	}
	record := m.RecordDir(dir)
	runs, err := readRecord(m, record)
	if err != nil {
		return nil, err
	}
	if problems := check(m, record, runs); len(problems) > 0 {
		return nil, errs.New(errs.CodeInvalid, op, dir+":\n  - "+strings.Join(problems, "\n  - "))
	}
	return m, nil
}

func readYAML(path string, into any) error {
	const op = "board.readYAML"
	data, err := os.ReadFile(path) //nolint:gosec // The operator names the folders to read.
	if err != nil {
		return errs.Wrap(err, errs.CodeUnavailable, op, "read board file")
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(into); err != nil {
		return errs.Wrap(err, errs.CodeInvalid, op, path)
	}
	return nil
}

// readRecord fills the mission's events and returns when each run started.
func readRecord(m *Mission, record string) (map[string]stamp, error) {
	runs := map[string]stamp{}
	if m.Runs != "" {
		err := eachLine(filepath.Join(record, m.Runs), func(line []byte) error {
			var r struct {
				ID    string `json:"id"`
				RanAt string `json:"ran_at"`
			}
			if err := json.Unmarshal(line, &r); err != nil {
				return errs.Wrap(err, errs.CodeInvalid, "board.runs", "read a run")
			}
			at := parseTime(r.RanAt)
			runs[r.ID] = at
			if m.Log == "" {
				m.Events = append(m.Events, Event{At: at.Time, DateOnly: at.dateOnly, Kind: "run", Title: "Run " + r.ID, Run: r.ID})
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	if m.Log != "" {
		if err := readLog(m, filepath.Join(record, m.Log)); err != nil {
			return nil, err
		}
	}
	sort.SliceStable(m.Events, func(i, j int) bool { return m.Events[i].At.Before(m.Events[j].At) })
	return runs, nil
}

func readLog(m *Mission, path string) error {
	return eachLine(path, func(line []byte) error {
		var e struct {
			ID                                              int
			At, Occurred, Kind, Title, Note, Decision, What string
			Milestone                                       string
		}
		if err := json.Unmarshal(line, &e); err != nil {
			return errs.Wrap(err, errs.CodeInvalid, "board.log", "read a log entry")
		}
		when := e.Occurred
		if when == "" {
			when = e.At
		}
		at := parseTime(when)
		m.Events = append(m.Events, Event{
			ID: e.ID, At: at.Time, DateOnly: at.dateOnly, Kind: e.Kind, Note: e.Note,
			Title: firstOf(e.Title, words(e.Decision), e.Milestone, e.What, e.Kind),
		})
		return nil
	})
}

func eachLine(path string, use func([]byte) error) (err error) {
	const op = "board.eachLine"
	f, err := os.Open(path) //nolint:gosec // The operator names the folders to read.
	if err != nil {
		return errs.Wrap(err, errs.CodeUnavailable, op, "open record")
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = errs.Wrap(cerr, errs.CodeUnavailable, op, "close "+path)
		}
	}()
	r := bufio.NewReader(f)
	for n := 1; ; n++ {
		line, readErr := r.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 {
			if useErr := use(line); useErr != nil {
				return errs.Wrap(useErr, errs.CodeInvalid, op, fmt.Sprintf("%s line %d", path, n))
			}
		}
		if readErr == io.EOF {
			return nil
		}
		if readErr != nil {
			return errs.Wrap(readErr, errs.CodeUnavailable, op, "read "+path)
		}
	}
}

type stamp struct {
	time.Time
	dateOnly bool
}

// parseTime reads the date forms the records use. A form it does not know gives a zero time, which check reports.
func parseTime(s string) stamp {
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05-0700", "2006-01-02T15:04:05", "2006-01-02T15:04"} {
		if t, err := time.Parse(layout, s); err == nil {
			return stamp{Time: t}
		}
	}
	if t, err := time.Parse(time.DateOnly, s); err == nil {
		return stamp{Time: t, dateOnly: true}
	}
	return stamp{}
}

// words turns a decision's file name into a title: 05-why-lanes-die becomes "Why lanes die".
func words(slug string) string {
	if len(slug) > 3 && slug[2] == '-' && slug[0] >= '0' && slug[0] <= '9' {
		slug = slug[3:]
		slug = strings.ReplaceAll(slug, "-", " ")
	}
	if slug == "" {
		return ""
	}
	return strings.ToUpper(slug[:1]) + slug[1:]
}

func firstOf(options ...string) string {
	for _, o := range options {
		if o != "" {
			return o
		}
	}
	return ""
}
