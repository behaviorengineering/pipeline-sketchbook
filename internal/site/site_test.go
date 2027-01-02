package site_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/behaviorengineering/pipeline-sketchbook/internal/site"
)

const (
	boards  = "testdata/kettle/boards"
	noSpace = "margin:0"
	lidPage = ".board.lid"
)

func start(t *testing.T, sources ...string) *httptest.Server {
	t.Helper()
	s, err := site.New(sources)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(site.LocalOnly(s.Handler()))
	t.Cleanup(srv.Close)
	return srv
}

func get(t *testing.T, url, host string) (int, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	if host != "" {
		req.Host = host
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(body)
}

func TestPagesSayWhatTheDataSays(t *testing.T) {
	srv := start(t, boards)
	for path, wants := range map[string][]string{
		"/":                      {"Boil water faster", "15 of 20"},
		"/kettle.html":           {"The lid helps. Does size?", "Not started", ": 15 of 20", "<strong>Lid: A lid boils it faster</strong>"},
		"/kettle.board.lid.html": {"<p>The kettle <b>takes too long to boil</b>, and", "A lid keeps the heat in.", "Written down after the test", `<p class="verdict">Yes</p><p class="first">A lid helps.</p><p class="rest">It boiled fast`, "3 of 10 <small>(30%)</small>", "5 fewer than version 2", "5 points down from version 2", "4. Small again", `<th scope="row">Boils</th><td>20 in one day</td>`, "The one to beat", "Pass mark: 90%", "Decided: Keep the lid on", `<a class="up" href="kettle.html">`},
		"/kettle.board.size.html": {
			"<b>Why we ran this</b><p>The lid helps.</p>",
			`<li><a href="kettle.board.lid.html">Lid</a></li><li aria-current="page">Size</li>`,
			`<a class="up" href="kettle.board.lid.html">`, `<span aria-current="page">Size</span>`, `<a href="kettle.board.mug.html">Mug</a>`,
		},
		"/kettle.board.mug.html": {
			`<p class="first">A mug stays hot.</p><p class="rest">It was hot`, "<td>8 of 10</td>", "<b>Why we ran this</b><p>The water boils.</p></div><h1>", "default-src 'none'", `<a class="up" href="kettle.board.lid.html">`,
			`<span aria-current="page">Mug</span>`, `href="evidence/kettle/evidence/lid.md.txt"`,
		},
		"/kettle.timeline.html": {"Tried a bigger kettle", "Lid: Lid on"},
	} {
		code, body := get(t, srv.URL+path, "")
		if code != http.StatusOK {
			t.Errorf("%s: status %d", path, code)
		}
		for _, w := range wants {
			if !strings.Contains(body, w) {
				t.Errorf("%s does not say %q", path, w)
			}
		}
	}
}

func TestOnlyThisComputerAndOnlyNamedEvidence(t *testing.T) {
	srv := start(t, boards)
	for _, c := range []struct {
		path, host string
		want       int
	}{
		{"/", "evil.example", http.StatusForbidden},
		{"/evidence/kettle/evidence/lid.md.txt", "", http.StatusOK},
		{"/evidence/kettle/evidence/mug-table.html", "", http.StatusNotFound},
		{"/evidence/kettle/evidence/lid.md", "", http.StatusNotFound},
		{"/evidence/kettle/evidence/private.md.txt", "", http.StatusNotFound},
		{"/evidence/kettle/%2e%2e/log.jsonl", "", http.StatusNotFound},
		{"/kettle.board.none.html", "", http.StatusNotFound},
	} {
		if code, _ := get(t, srv.URL+c.path, c.host); code != c.want {
			t.Errorf("%s from %q: status %d, want %d", c.path, c.host, code, c.want)
		}
	}
}

func TestOneBrokenMissionDoesNotHideTheOthers(t *testing.T) {
	srv := start(t, "testdata/none", boards)
	_, body := get(t, srv.URL+"/", "")
	if !strings.Contains(body, "could not be read") || !strings.Contains(body, "Boil water faster") {
		t.Error("the front page should show the problem and the good mission")
	}
}

func TestBuildWritesWhatServeShows(t *testing.T) {
	s, err := site.New([]string{boards})
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "book")
	plan, err := s.Build(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("a dry run wrote something")
	}
	if _, err := s.Build(dir, false); err != nil {
		t.Fatal(err)
	}
	srv := start(t, boards)
	for _, name := range plan.Write {
		onDisk, err := os.ReadFile(filepath.Join(dir, name)) //nolint:gosec // A test file.
		if err != nil {
			t.Fatal(err)
		}
		if _, served := get(t, srv.URL+"/"+name, ""); served != string(onDisk) {
			t.Errorf("%s differs between serve and build", name)
		}
	}
	links := regexp.MustCompile(`(?:href|src)="([^"#]+)`)
	for _, name := range plan.Write {
		page, _ := os.ReadFile(filepath.Join(dir, name)) //nolint:gosec // Read above.
		for _, l := range links.FindAllStringSubmatch(string(page), -1) {
			if l[1] != "data:," && !slices.Contains(plan.Write, path.Join(path.Dir(name), l[1])) {
				t.Errorf("%s links to %s, which the build does not write", name, l[1])
			}
		}
	}
}

// TestCheckRefusesAPageWithNoWayBack breaks a benchmark table so that its breadcrumb is lost or hidden.
func TestCheckRefusesAPageWithNoWayBack(t *testing.T) {
	good, err := site.New([]string{boards})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := good.Check(); err != nil {
		t.Fatalf("a good sketchbook has problems: %v", err)
	}
	for name, c := range map[string]struct{ table, want string }{
		"no title":                 {"<html><head></head><body><main><p>8 of 10</p></main></body></html>", "needs a <head>"},
		"breadcrumb in a comment":  {"<html><head></head><body><!-- <h1></h1> --><main><h1>Mug</h1></main></body></html>", "has no breadcrumb"},
		"breadcrumb in a template": {"<html><head></head><body><template><h1></h1></template><main><h1>Mug</h1></main></body></html>", "has no breadcrumb"},
	} {
		t.Run(name, func(t *testing.T) {
			src := t.TempDir()
			if err := os.CopyFS(src, os.DirFS("testdata/kettle")); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(src, "evidence", "mug-table.html"), []byte(c.table), 0o600); err != nil {
				t.Fatal(err)
			}
			s, err := site.New([]string{filepath.Join(src, "boards")})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.Check(); err == nil || !strings.Contains(err.Error(), "kettle.board.mug.html") || !strings.Contains(err.Error(), c.want) {
				t.Errorf("check says %v, want the board and %q", err, c.want)
			}
			if _, err := s.Build(filepath.Join(t.TempDir(), "book"), false); err == nil {
				t.Error("built a page with no way back")
			}
		})
	}
}

func TestBuildClearsOnlyItsOwnFiles(t *testing.T) {
	src, out := t.TempDir(), t.TempDir()
	if err := os.CopyFS(src, os.DirFS("testdata/kettle")); err != nil {
		t.Fatal(err)
	}
	s, err := site.New([]string{filepath.Join(src, "boards")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Build(out, false); err != nil {
		t.Fatal(err)
	}
	mine := filepath.Join(out, "mine.txt")
	if err := os.WriteFile(mine, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	board := filepath.Join(src, "boards", "02-size.yaml")
	if err := os.WriteFile(board, []byte("id: width\ntitle: Kettle width\nshort: Width\nquestion: Does width matter?\nstatus: planned\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Build(out, false); err == nil {
		t.Fatal("built although a link leads nowhere")
	}
	first := filepath.Join(src, "boards", "01-lid.yaml")
	data, err := os.ReadFile(first) //nolint:gosec // A test file.
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(first, []byte(strings.ReplaceAll(string(data), "board: size", "board: width")), 0o600); err != nil { //nolint:gosec // A test file.
		t.Fatal(err)
	}
	plan, err := s.Build(out, false)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"kettle.board.size.html"}; !slices.Equal(plan.Remove, want) {
		t.Errorf("removed %v, want %v", plan.Remove, want)
	}
	if _, err := os.Stat(mine); err != nil {
		t.Error("the build removed a file it did not write")
	}
	if _, err := s.Build(src, false); err == nil {
		t.Error("built over a folder that holds other files")
	}
}

// TestOneAnswerOnABoard keeps the board's answer off a benchmark page that opens with its own.
func TestOneAnswerOnABoard(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("testdata/kettle")); err != nil {
		t.Fatal(err)
	}
	table := filepath.Join(dir, "evidence", "mug-table.html")
	page, err := os.ReadFile(table) //nolint:gosec // A copy in the test's own folder.
	if err != nil {
		t.Fatal(err)
	}
	own := strings.Replace(string(page), "</h1>", `</h1><div id="answer"><b>Yes</b></div>`, 1)
	own = strings.Replace(own, "<h1>", `<div id="background">Tea went cold.</div><h1>`, 1)
	if err := os.WriteFile(table, []byte(own), 0o600); err != nil { //nolint:gosec // A copy in the test's own folder.
		t.Fatal(err)
	}
	srv := start(t, filepath.Join(dir, "boards"))
	if _, body := get(t, srv.URL+"/kettle.board.mug.html", ""); !strings.Contains(body, `<b>Yes</b>`) || strings.Contains(body, "A mug stays hot.") {
		t.Error("the board should show the benchmark page's answer, and not its own as well")
	} else if strings.Index(body, `class="way"`) > strings.Index(body, "Tea went cold.") {
		t.Error("the way back should come before why the test was run")
	}
}

// TestDrawnPages opens each page in Chrome and runs the page's own rules on what is drawn.
func TestDrawnPages(t *testing.T) {
	chrome := os.Getenv("CHROME")
	if chrome == "" {
		chrome = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
	}
	if _, err := os.Stat(chrome); err != nil { //nolint:gosec // The tester picks the browser.
		t.Skip("Chrome is not installed; set CHROME to its path")
	}
	srv := start(t, boards)
	for _, path := range []string{"/", "/kettle.html", "/kettle.board.lid.html", "/kettle.board.size.html", "/kettle.timeline.html"} {
		if out := draw(t, chrome, srv.URL+path); !strings.Contains(out, `<pre id="check">PASS`) {
			_, after, _ := strings.Cut(out, `<pre id="check">`)
			got, _, _ := strings.Cut(after, "</pre>")
			t.Errorf("%s: %s", path, got)
		}
	}
	if out := draw(t, chrome, srv.URL+"/kettle.board.mug.html"); !strings.Contains(out, ".topline{margin-bottom:56px}") {
		t.Error("the breadcrumb should leave room above a benchmark table")
	} else if !strings.Contains(out, "8 of 10") || strings.Contains(out, "<title>ran") {
		t.Error("the benchmark table should show, and its script should not run")
	}
	// Prove the rules can fail, on a page with its style sheet taken away.
	s, err := site.New([]string{boards})
	if err != nil {
		t.Fatal(err)
	}
	broken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".css") {
			http.NotFound(w, r)
			return
		}
		s.Handler().ServeHTTP(w, r)
	}))
	defer broken.Close()
	if out := draw(t, chrome, broken.URL+"/kettle.board.lid.html"); !strings.Contains(out, `<pre id="check">FAIL`) {
		t.Error("the page rules passed on a broken page")
	}
}

// TestPageRulesCanFail breaks a page one way at a time and expects the page's own rules to name each break.
func TestPageRulesCanFail(t *testing.T) {
	chrome := os.Getenv("CHROME")
	if chrome == "" {
		chrome = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
	}
	if _, err := os.Stat(chrome); err != nil { //nolint:gosec // The tester picks the browser.
		t.Skip("Chrome is not installed; set CHROME to its path")
	}
	s, err := site.New([]string{boards})
	if err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct{ page, from, to, want string }{
		"same tab":     {"", ` target="_blank"`, "", "opens in a new tab"},
		"no story":     {"", `tell(route);`, ``, "one line for each board"},
		"no dimming":   {"", `body:has(.map.tracing){background:#d9dee6}`, ``, "darkens behind"},
		"question":     {"", `Lid: A lid boils it faster`, `Lid: Does a lid help?`, "says the outcome"},
		"short bars":   {lidPage, `.bar{display:flex;align-items:flex-end;height:140px`, `.bar{display:flex;align-items:flex-end;height:20px`, "tall bar"},
		"wrong bar":    {lidPage, `height:80%`, `height:30%`, "as tall as its share"},
		"no price":     {lidPage, `Price: `, `Other: `, "gives its prices"},
		"loud title":   {"", `.card strong{font-size:var(--s)`, `.card strong{font-size:20px`, "does not drown its description"},
		"overlap":      {"", `px;top:`, `px;left:0px;top:`, "do not overlap"},
		"capped page":  {"", `main{padding`, `main{max-width:1520px;padding`, "full width of the window"},
		"capped board": {lidPage, `main{padding`, `main{max-width:1520px;padding`, "full width of the window"},
		"side gaps":    {"", `margin:0 -28px`, noSpace, "one edge of the window to the other"},
		"off centre":   {"", `if (map) { centre();`, `if (map) { map.style.marginLeft = 0;`, "starts in the middle"},
		"no mini map":  {"", `mini.hidden = seen.all || seen.none;`, `mini.hidden = true;`, "a mini map shows"},
		"stuck mini":   {"", `scrollBy({ top: at.top + `, `scrollBy({ top: 0 * `, "moves to the board you point at"},
		"wrong frame":  {"", `y: seen.top, width`, `y: -999, width`, "frame is the part on the screen"},
		"jumpy story":  {"", `(left || box.right > innerWidth - 420)`, `!left`, "keeps its side"},
		"flashing":     {"", `leaving = setTimeout(() => trace(null), 400)`, `trace(null)`, "stays lit while the pointer moves"},
		"wrong way":    {"", `px;top:`, `px;top:0px;--was:`, "under the one that led to it"},
		"lost link":    {"", `data-from="lid"`, `data-from="gone"`, "lights its whole route"},
		"oldest first": {lidPage, `4. Small`, `1. Small`, "the newest is on the left"},
		"no numbers":   {lidPage, `2. Lid on`, `Lid on`, "numbers its versions"},
		"none to beat": {lidPage, `<span class="tag">The one to beat</span>`, ``, "marks one version"},
		"half shaded":  {lidPage, `<td class="beat">`, `<td>`, "shaded from top to bottom"},
		"no shade":     {lidPage, `.beat{background:#f1eeff}`, ``, "stands out"},
		"quiet answer": {lidPage, `.answer .verdict{font-size:var(--xxl,64px)`, `.answer .verdict{font-size:30px`, "twice the size of anything else"},
		"flat answer":  {lidPage, `.answer .rest{font-size:var(--m,16px)`, `.answer .rest{font-size:20px`, "smaller than the one above"},
		"loud heading": {lidPage, `.body h1{`, `.body h1{font-size:70px;`, "title is smaller than the answer"},
		"all bold":     {lidPage, `.answer p{margin:0;font-weight:400}`, `.answer p{margin:0;font-weight:700}`, "not in heavy type"},
		"quiet score":  {"", `.now .score strong{display:block;font-size:var(--xxl)`, `.now .score strong{display:block;font-size:20px`, "largest thing on its page"},
		"sixth size":   {lidPage, `.asked{`, `.asked{font-size:18px;`, "at most five text sizes"},
		"loud table":   {lidPage, `.file{display:block;`, `.file{display:block;font-weight:700;`, "only the results are bold"},
		"packed table": {lidPage, `padding:24px 20px;`, `padding:8px 20px;`, "room between them"},
		"setup first":  {lidPage, `<tbody class="ran">`, `<tbody class="ran" style="position:relative;top:-900px">`, "results before how each one ran"},
		"crowded why":  {lidPage, `margin:0 0 72px`, noSpace, "says why it was run before its question"},
		"crowded way":  {lidPage, `.topline:has(+.beside){margin-bottom:56px}`, ``, "the breadcrumb leaves room"},
		"no air":       {lidPage, `margin:32px 0 56px`, noSpace, "sets the answer apart"},
		"from nowhere": {lidPage, `5 fewer than version 2`, `5 fewer`, "names the version"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				page := httptest.NewRecorder()
				s.Handler().ServeHTTP(page, r)
				if strings.HasSuffix(r.URL.Path, ".css") {
					w.Header().Set("Content-Type", "text/css")
				}
				_, _ = io.WriteString(w, strings.ReplaceAll(page.Body.String(), c.from, c.to))
			}))
			t.Cleanup(srv.Close)
			if out := draw(t, chrome, srv.URL+"/kettle"+c.page+".html"); !strings.Contains(out, `<pre id="check">FAIL`) || !strings.Contains(out, c.want) {
				t.Errorf("the page rules did not say %q", c.want)
			}
		})
	}
}

// browsers limits how many copies of Chrome run at once, because some of them crash when dozens start together.
var browsers = make(chan struct{}, 6)

func draw(t *testing.T, chrome, url string) string {
	t.Helper()
	browsers <- struct{}{}
	defer func() { <-browsers }()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, chrome, "--headless=new", "--user-data-dir="+t.TempDir(), //nolint:gosec // The tester picks the browser.
		"--virtual-time-budget=1000", "--window-size=1400,1000", "--dump-dom", url+"#check").Output()
	if err != nil {
		t.Fatalf("draw %s: %v", url, err)
	}
	return string(out)
}
