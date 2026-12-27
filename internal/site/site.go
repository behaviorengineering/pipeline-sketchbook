// Package site draws missions and their boards as web pages.
package site

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/behaviorengineering/pipeline-sketchbook/internal/board"
	"github.com/behaviorengineering/pipeline-sketchbook/internal/errs"
)

//go:embed assets/*
var assets embed.FS

const (
	index       = "index.html"
	htmlType    = "text/html; charset=utf-8"
	textType    = "text/plain; charset=utf-8"
	evidenceDir = "evidence/"
)

// Site reads its sources again each time it draws, so a saved board shows on the next reload.
type Site struct {
	sources []string
	pages   *template.Template
}

// file is one file of a sketchbook, drawn only when someone asks for it.
type file struct {
	kind string
	draw func() ([]byte, error)
}

// New makes a site over folders of boards.
func New(sources []string) (*Site, error) {
	const op = "site.New"
	if len(sources) == 0 {
		return nil, errs.New(errs.CodeInvalid, op, "a sketchbook needs at least one folder of boards")
	}
	funcs := template.FuncMap{
		"mark": mark, "when": when, "clock": clock, "kindWord": kindWord,
		"labelWidth": func() int { return labelWidth }, "columnWidth": func() int { return columnWidth },
	}
	pages, err := template.New("pages").Funcs(funcs).ParseFS(assets, "assets/*.html")
	if err != nil {
		return nil, errs.Wrap(err, errs.CodeInternal, op, "read the page templates")
	}
	return &Site{sources: sources, pages: pages}, nil
}

type loaded struct {
	Mission *board.Mission
	Source  string
	Problem string
	err     error
}

func (s *Site) load() []loaded {
	out := make([]loaded, 0, len(s.sources))
	seen := map[string]string{}
	for _, dir := range s.sources {
		l := loaded{Source: dir}
		l.Mission, l.err = board.Load(dir)
		if l.err == nil && seen[l.Mission.ID] != "" {
			l.Mission, l.err = nil, errs.New(errs.CodeInvalid, "site.load", fmt.Sprintf("%s and %s share a mission id", seen[l.Mission.ID], dir))
		}
		if l.err != nil {
			l.Problem = l.err.Error()
		} else {
			seen[l.Mission.ID] = dir
		}
		out = append(out, l)
	}
	return out
}

// files names every file of the sketchbook. Serving and building both use it, so they cannot differ.
func (s *Site) files(missions []loaded) map[string]file {
	out := map[string]file{
		index:       s.page("home.html", homeRows(missions)),
		"style.css": asset("style.css", "text/css; charset=utf-8"),
		"page.js":   asset("page.js", "text/javascript; charset=utf-8"),
	}
	for _, l := range missions {
		if l.Mission != nil {
			s.addMission(out, l)
		}
	}
	return out
}

func (s *Site) addMission(out map[string]file, l loaded) {
	m := l.Mission
	out[m.ID+".html"] = s.page("mission.html", struct {
		Mission *board.Mission
		Score   *score
		Map     mapView
		Way     trail
	}{m, scoreOf(m), drawMap(m), trail{Steps: []step{{"All missions", index}}, Here: m.Title}})
	out[m.ID+".timeline.html"] = s.page("timeline.html", struct {
		Mission *board.Mission
		Days    []day
		Way     trail
	}{m, days(timeline(m)), wayTo(m, nil, "Timeline", "")})
	record := m.RecordDir(l.Source)
	for _, b := range m.Boards {
		out[m.ID+".board."+b.ID+".html"] = s.page("board.html", viewBoard(m, b))
		if b.Table != "" {
			name := evidenceDir + m.ID + "/" + b.Table
			bar := s.page("tablebar", wayTo(m, b, "Full benchmark table", name))
			out[name] = file{kind: htmlType, draw: func() ([]byte, error) { return readTable(record, b.Table, bar) }}
		}
		for _, e := range b.Experiments {
			for _, path := range e.Evidence {
				// Always plain text, so a browser never runs what an experiment left behind.
				out[evidenceDir+m.ID+"/"+path+".txt"] = file{kind: textType, draw: func() ([]byte, error) {
					return readEvidence(record, path)
				}}
			}
		}
	}
}

// lock stops a page from running a script or loading anything from elsewhere.
const lock = `<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; img-src data:">`

// bodyTag is where a page's visible part starts.
var bodyTag = regexp.MustCompile(`<body[^>]*>`)

// readTable reads a benchmark table with the lock ahead of everything in its head, and the way back on top.
// With the lock inside it, the page is as harmless in a built folder as it is in the preview.
func readTable(record, path string, bar file) ([]byte, error) {
	data, err := readEvidence(record, path)
	if err != nil {
		return nil, err
	}
	before, after, ok := bytes.Cut(data, []byte("<head>"))
	if !ok || bytes.Contains(bytes.ToLower(before), []byte("<script")) {
		return nil, errs.New(errs.CodeInvalid, "site.readTable", path+" needs a <head> before any script")
	}
	at := bodyTag.FindIndex(after)
	if at == nil {
		return nil, errs.New(errs.CodeInvalid, "site.readTable", path+" needs a <body>")
	}
	way, err := bar.draw()
	if err != nil {
		return nil, err
	}
	return slices.Concat(before, []byte("<head>"+lock), after[:at[1]], way, after[at[1]:]), nil
}

// readEvidence never follows a link out of the record.
func readEvidence(record, path string) ([]byte, error) {
	root, err := os.OpenRoot(record)
	if err != nil {
		return nil, errs.Wrap(err, errs.CodeUnavailable, "site.readEvidence", "open the record")
	}
	defer func() { _ = root.Close() }()
	data, err := root.ReadFile(path)
	if err != nil {
		return nil, errs.Wrap(err, errs.CodeUnavailable, "site.readEvidence", "read "+path)
	}
	return data, nil
}

func (s *Site) page(name string, data any) file {
	return file{kind: htmlType, draw: func() ([]byte, error) {
		var page bytes.Buffer
		if err := s.pages.ExecuteTemplate(&page, name, data); err != nil {
			return nil, errs.Wrap(err, errs.CodeInternal, "site.page", "draw "+name)
		}
		return page.Bytes(), nil
	}}
}

func asset(name, kind string) file {
	return file{kind: kind, draw: func() ([]byte, error) { return assets.ReadFile("assets/" + name) }}
}

type homeRow struct {
	loaded
	Score *score
	Tally tally
}

func homeRows(missions []loaded) []homeRow {
	rows := make([]homeRow, 0, len(missions))
	for _, l := range missions {
		r := homeRow{loaded: l}
		if l.Mission != nil {
			r.Score = scoreOf(l.Mission)
			for _, b := range l.Mission.Boards {
				r.Tally = r.Tally.plus(tallyOf(b))
			}
		}
		rows = append(rows, r)
	}
	return rows
}

// Totals counts what a sketchbook holds.
type Totals struct{ Missions, Boards, Experiments int }

// Check loads every source and returns every problem at once.
func (s *Site) Check() (Totals, error) {
	return totals(s.load())
}

func totals(missions []loaded) (Totals, error) {
	var t Totals
	var problems []error
	for _, l := range missions {
		if l.err != nil {
			problems = append(problems, l.err)
			continue
		}
		t.Missions++
		t.Boards += len(l.Mission.Boards)
		for _, b := range l.Mission.Boards {
			t.Experiments += len(b.Experiments)
		}
	}
	if len(problems) > 0 {
		return t, errs.Wrap(errors.Join(problems...), errs.CodeInvalid, "site.Check",
			fmt.Sprintf("%d of %d missions have problems", len(problems), len(missions)))
	}
	return t, nil
}

// clean turns a request's path into a file name.
func clean(path string) string {
	name := strings.TrimPrefix(path, "/")
	if name == "" {
		return index
	}
	return name
}
