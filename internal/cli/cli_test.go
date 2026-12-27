package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/behaviorengineering/pipeline-sketchbook/internal/cli"
)

const (
	source = "--source"
	check  = "check"
	build  = "build"
	kettle = "../site/testdata/kettle/boards"
)

func TestCommands(t *testing.T) {
	t.Setenv("PIPELINE_SKETCHBOOK_CONFIG", filepath.Join(t.TempDir(), "none.yaml"))
	for name, c := range map[string]struct {
		args []string
		code int
		want string
	}{
		"no command prints the guide": {nil, 0, "Documentation for agents"},
		"version needs no config":     {[]string{"version"}, 0, "pipeline-sketchbook dev"},
		"help lists serve":            {[]string{"help"}, 0, "serve"},
		"unknown command":             {[]string{"nope"}, 2, "pipeline-sketchbook help"},
		"check with no sources":       {[]string{check}, 1, source},
		"check a good mission":        {[]string{check, source, kettle}, 0, "Experiments:  4"},
		"build needs a folder":        {[]string{build, source, kettle}, 1, "--out"},
		"build can only say":          {[]string{build, source, kettle, "--out", filepath.Join(t.TempDir(), "b"), "--dry-run"}, 0, "Would build"},
		"check a missing folder":      {[]string{check, source, "nowhere"}, 1, "problems"},
	} {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			if code := cli.Execute(c.args, &out, &out); code != c.code {
				t.Errorf("exit %d, want %d", code, c.code)
			}
			if !strings.Contains(out.String(), c.want) {
				t.Errorf("output does not say %q:\n%s", c.want, out.String())
			}
		})
	}
}

func TestBuildWritesTheHomepageBesideTheConfig(t *testing.T) {
	home := t.TempDir()
	config := filepath.Join(home, "config.yaml")
	boards, err := filepath.Abs(kettle)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config, []byte("sources:\n  - "+boards+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PIPELINE_SKETCHBOOK_CONFIG", config)
	page := filepath.Join(home, "site", "index.html")

	var out bytes.Buffer
	if code := cli.Execute([]string{build, "--dry-run"}, &out, &out); code != 0 {
		t.Fatalf("dry run: exit %d\n%s", code, out.String())
	}
	if _, err := os.Stat(page); !os.IsNotExist(err) {
		t.Fatalf("the dry run wrote %s", page)
	}
	for range 2 { // The second build replaces the first.
		out.Reset()
		if code := cli.Execute([]string{build}, &out, &out); code != 0 {
			t.Fatalf("exit %d\n%s", code, out.String())
		}
	}
	if _, err := os.Stat(page); err != nil {
		t.Error(err)
	}
	if !strings.Contains(out.String(), page) {
		t.Errorf("output does not say where the homepage is:\n%s", out.String())
	}
}

func TestGuideNamesRealFiles(t *testing.T) {
	for _, f := range []string{"AGENTS.md", "README.md"} {
		if _, err := os.Stat(filepath.Join("../..", f)); err != nil {
			t.Error(err)
		}
	}
}
