package board_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/behaviorengineering/pipeline-sketchbook/internal/board"
)

const (
	kettle = "../site/testdata/kettle"
	lid    = "01-lid.yaml"
)

// copyKettle makes a copy of the made-up mission with one piece of text changed.
func copyKettle(t *testing.T, file, from, to string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(kettle)); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "boards", file)
	data, err := os.ReadFile(path) //nolint:gosec // A test file.
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), from) {
		t.Fatalf("%s does not hold %q", file, from)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(data), from, to, 1)), 0o600); err != nil { //nolint:gosec // A temporary test file.
		t.Fatal(err)
	}
	return filepath.Join(dir, "boards")
}

func TestChangesCompareOnlyTheSameTest(t *testing.T) {
	m, err := board.Load(kettle + "/boards")
	if err != nil {
		t.Fatal(err)
	}
	b := m.Board("lid")
	want := []board.Change{
		{From: -1},
		{Move: board.MoveBetter, Text: "5 more", From: 0},
		{Move: board.MoveOffScale, Text: "a new test, so nothing earlier compares", From: -1},
		{Move: board.MoveWorse, Text: "5 points down, against Lid on", From: 1}, // 15 of 20 is more boils, and a smaller share.
	}
	for i, w := range want {
		if got := b.ChangeAt(i, "fast"); got != w {
			t.Errorf("experiment %d: got %+v, want %+v", i, got, w)
		}
	}
	if got := b.Latest().ID; got != "again" {
		t.Errorf("latest is %q", got)
	}
}

func TestDatesComeFromTheRecord(t *testing.T) {
	m, err := board.Load(kettle + "/boards")
	if err != nil {
		t.Fatal(err)
	}
	on := m.Board("lid").Experiment("on")
	if got := on.Start.Format("2006-01-02 15:04"); got != "2026-03-02 09:00" {
		t.Errorf("start is %s", got)
	}
	if got := on.End.Format("2006-01-02"); got != "2026-03-03" {
		t.Errorf("end is %s", got)
	}
}

func TestLoadRefuses(t *testing.T) {
	for name, c := range map[string]struct{ file, from, to, want string }{
		"a count with no total":        {lid, "[3, 10]", "[3]", "needs its total"},
		"more right than the total":    {lid, "[3, 10]", "[11, 10]", "not a count out of a total"},
		"a log entry that isn't":       {lid, "log: [1]", "log: [99]", "the log has no entry 99"},
		"a run that isn't":             {lid, "[lid-on-r1]", "[lid-on-r9]", "runs has no entry lid-on-r9"},
		"missing evidence":             {lid, "evidence/lid.md", "evidence/gone.md", "evidence is missing"},
		"no hypothesis":                {lid, "hypothesis: A lid keeps the heat in., ", "", "needs a hypothesis"},
		"a typed date over the log":    {lid, "log: [1]", "log: [1], when: 2026-01-01", "drop the when"},
		"evidence outside the record":  {lid, "evidence/lid.md", "../secret.md", "inside the record"},
		"an id that is a path":         {lid, "id: lid", "id: ../lid", "small letters"},
		"a misspelt field":             {lid, "lesson:", "leson:", "leson"},
		"a table that is missing":      {"03-mug.yaml", "evidence/mug-table.html", "evidence/gone.html", "table is missing"},
		"a table that is not a page":   {"03-mug.yaml", "evidence/mug-table.html", "log.jsonl", "ends in .html"},
		"a link to nowhere":            {lid, "board: size", "board: sise", "names no board: sise"},
		"boards that lead in a circle": {"02-size.yaml", "status: planned", "status: planned\nleads_to: [{board: lid, why: Round again}]", "lead in a circle"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := board.Load(copyKettle(t, c.file, c.from, c.to))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v, want %q", err, c.want)
			}
		})
	}
}

func TestEvidenceNeverLinksOutOfTheRecord(t *testing.T) {
	dir := copyKettle(t, lid, "evidence/lid.md", "evidence/link.md")
	secret := filepath.Join(t.TempDir(), "secret.md")
	if err := os.WriteFile(secret, []byte("not evidence"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secret, filepath.Join(dir, "../evidence/link.md")); err != nil {
		t.Skip("links are not available here:", err)
	}
	if _, err := board.Load(dir); err == nil || !strings.Contains(err.Error(), "links out of the record") {
		t.Fatalf("got %v, want the link refused", err)
	}
}
