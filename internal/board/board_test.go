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
	mug    = "03-mug.yaml"
	boils  = "conditions: [Boils]\n"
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
		{Move: board.MoveBetter, Text: "5 more than version 1", From: 0},
		{Move: board.MoveOffScale, Text: "a new test, so nothing earlier compares", From: -1},
		{Move: board.MoveWorse, Text: "5 points down from version 2", From: 1}, // 15 of 20 is more boils, and a smaller share.
	}
	for i, w := range want {
		if got := b.ChangeAt(i, "fast"); got != w {
			t.Errorf("experiment %d: got %+v, want %+v", i, got, w)
		}
	}
	if got, want := b.AgainstBeat(0, "fast"), (board.Change{Move: board.MoveWorse, Text: "5 fewer than version 2", From: 1}); got != want {
		t.Errorf("the oldest against the one to beat: got %+v, want %+v", got, want)
	}
	if got := b.AgainstBeat(1, "fast"); got.Text != "" {
		t.Errorf("the one to beat is compared with %q", got.Text)
	}
	if got := b.Latest().ID; got != "again" {
		t.Errorf("latest is %q", got)
	}
}

// TestCheckedWording holds the writing rules that code can check, on a board that keeps them and on one that breaks each.
func TestCheckedWording(t *testing.T) {
	m, err := board.Load(kettle + "/boards")
	if err != nil {
		t.Fatal(err)
	}
	if got := m.Wording(); len(got) > 0 {
		t.Errorf("the made-up mission breaks its own rules: %q", got)
	}
	const lesson = "A lid helps. It boiled fast **8 times in 10** with the lid on, and 3 in 10 without."
	for name, c := range map[string]struct{ from, to, want string }{
		"nothing in bold":   {"**8 times in 10**", "8 times in 10", "lesson has 0 phrases in **bold**"},
		"a bold sentence":   {"It boiled fast **8 times in 10** with", "**It boiled fast 8 times in 10.** With", "a whole sentence in bold"},
		"an em dash":        {"and 3 in 10 without", "\u2014 3 in 10 without", "em dash"},
		"a filler word":     {"A lid helps.", "A robust lid helps.", `says "robust"`},
		"a long sentence":   {"and 3 in 10 without", "and 3 in 10 without it" + strings.Repeat(" and more", 10), "a sentence of"},
		"said twice":        {"[Timed by hand.]", "[It boiled fast 8 times in 10 with the lid on.]", "limit 1 says again what lesson says"},
		"the lesson's twin": {"because: The kettle **takes too long to boil**, and we had been boiling it with the lid off.", "because: " + lesson, "lesson says again what because says"},
	} {
		t.Run(name, func(t *testing.T) {
			m, err := board.Load(copyKettle(t, lid, c.from, c.to))
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Join(m.Wording(), "\n"); !strings.Contains(got, c.want) {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

// TestWhyRunLeavesTheQuestionOut holds the page to asking its question once.
func TestWhyRunLeavesTheQuestionOut(t *testing.T) {
	m, err := board.Load(kettle + "/boards")
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]string{
		"lid":    "The kettle **takes too long to boil**, and we had been boiling it with the lid off.",
		"size":   "The lid helps.",
		"colour": "Next in line.",
	} {
		if got := m.WhyRun(m.Board(id)); got != want {
			t.Errorf("%s: got %q, want %q", id, got, want)
		}
	}
}

func TestBoldIsDrawnAndTheRestEscaped(t *testing.T) {
	if got, want := string(board.Rich("A **<lid>** & more")), "A <b>&lt;lid&gt;</b> &amp; more"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestARepeatNamesTheVersionItRunsAgain(t *testing.T) {
	m, err := board.Load(copyKettle(t, lid, "changed: Put the lid on.", "repeats: off"))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := m.Board("lid").ChangedAt(1), "Version 1 run again, with nothing changed, to see if its result holds"; got != want {
		t.Errorf("got %q, want %q", got, want)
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
		"a condition left out":         {lid, "conditions: {Boils: 4 in one day}, ", "", "does not say its condition: Boils"},
		"a condition nobody asked":     {lid, boils, "", "a condition the board doesn't name: Boils"},
		"nothing to beat":              {lid, "beat: on\n", "", "needs beat"},
		"the newest version first":     {lid, `when: "2026-03-05"`, `when: "2026-01-01"`, "put the oldest first"},
		"no conditions":                {lid, boils, "conditions: []\n", "needs conditions"},
		"a model with no passes":       {lid, boils, "conditions: [Boils, Model]\n", "Passes over each piece too"},
		"a change that says nothing":   {lid, "Ran it twice as often.", "Nothing. The same again.", "says nothing changed"},
		"a repeat of another setup":    {lid, "changed: Ran it twice as often.", "repeats: big", "its setup or conditions differ"},
		"a repeat of a later version":  {lid, "changed: Put the lid on.", "repeats: again", "names no earlier experiment"},
		"a repeat that changed":        {lid, "changed: Put the lid on.", "changed: Put the lid on., repeats: off", "both changed and repeats"},
		"no price":                     {lid, "price: Power for one boil\n", "", "gives no price"},
		"a version with no price":      {lid, "price: US$0.05, ", "", "prices 3 of its 4 experiments"},
		"a price and a reason":         {lid, "price: Power for one boil", "no_price: Not metered", "Keep one"},
		"a plain table beside one":     {lid, "status: done\n", "status: done\nparent: mug\n", "shows a plain table, but mug beside it"},
		"a table that says too little": {mug, "limits: [One kitchen.]", "  - {id: cup, name: Cup, hypothesis: It holds., hypothesis_written: after, changed: A cup., setup: Kitchen, results: {hot: [5, 10]}, verdict: supported, learned: Cooler., when: \"2026-03-07\"}\nlimits: [One kitchen.]", "does not say the price"},
		"no short name":                {lid, "short: Lid\n", "", "needs short"},
		"no outcome":                   {lid, "outcome: A lid boils it faster\n", "", "needs outcome"},
		"an answer that explains":      {lid, "answer: \"Yes\"", "answer: A lid keeps the heat in the kettle", "answer is at most"},
		"an answer with no test":       {"02-size.yaml", "status: planned", "status: planned\nanswer: Maybe", "only a board with experiments"},
		"an outcome that asks":         {lid, "A lid boils it faster", "Does a lid help?", "not a question"},
		"a misspelt field":             {lid, "lesson:", "leson:", "leson"},
		"a table that is missing":      {mug, "evidence/mug-table.html", "evidence/gone.html", "table is missing"},
		"a table that is not a page":   {mug, "evidence/mug-table.html", "log.jsonl", "ends in .html"},
		"a link to nowhere":            {lid, "board: size", "board: sise", "names no board: sise"},
		"a parent with no arrow":       {lid, `{board: mug, why: "The water boils. Does it stay hot?"}, `, "", "its parent does not lead to it"},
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
