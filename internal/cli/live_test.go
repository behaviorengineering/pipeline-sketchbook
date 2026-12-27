package cli

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLiveViewReadsTheListAgain(t *testing.T) {
	const title = "Boil water faster"
	boards, err := filepath.Abs("../site/testdata/kettle/boards")
	if err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(t.TempDir(), "config.yaml")
	t.Setenv("PIPELINE_SKETCHBOOK_CONFIG", config)
	list := func(lines string) {
		t.Helper()
		if err := os.WriteFile(config, []byte("sources:\n"+lines), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	view := live(nil)
	get := func() (int, string) {
		w := httptest.NewRecorder()
		view.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
		return w.Code, w.Body.String()
	}

	list("")
	if code, body := get(); code != http.StatusInternalServerError || !strings.Contains(body, "lists no sources") {
		t.Errorf("empty list: %d %s", code, body)
	}
	list("  - " + boards + "\n")
	if code, body := get(); code != http.StatusOK || !strings.Contains(body, title) {
		t.Errorf("the added sketchbook does not show: %d, want the title %q", code, title)
	}
}
