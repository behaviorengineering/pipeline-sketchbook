// Package cli is pipeline-sketchbook's command line.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	"github.com/behaviorengineering/pipeline-sketchbook/internal/errs"
	"github.com/behaviorengineering/pipeline-sketchbook/pkg/sketchbook"
)

// Version is set at build time.
var Version = "dev"

const guide = `pipeline-sketchbook %s
Draws the experiments behind a mission as a sketchbook of web pages.

Role
  Reads board files that sit beside a mission's own record, checks them against
  that record, and draws them. It never writes to a mission, never calls a model,
  and hosts nothing. A sketchbook is as private as the folder you build it into.

Documentation for agents
  AGENTS.md
  README.md

Read-only
  check      Check every board against its mission's record
  version    Print the version
  help       List every command and flag

Writes files
  build      Write the sketchbook into a folder (--dry-run shows what would change)
             With no flags it writes your homepage: every sketchbook the config
             file lists, in the site folder beside that file

Runs until stopped
  serve      Live view on 127.0.0.1; each reload reads the boards and the config file again

Automation
  No command asks a question. Only build writes, and only inside its --out folder,
  or in the site folder beside the config file when neither --out nor --source is named.
  check exits 1 when a board has a problem.
`

// Execute runs the command line and returns the exit code.
func Execute(args []string, stdout, stderr io.Writer) int {
	root := newRoot()
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)
	if err := root.Execute(); err != nil {
		_, _ = fmt.Fprintf(stderr, "pipeline-sketchbook: %v\n", err)
		var known *errs.Error
		if errors.As(err, &known) {
			return 1
		}
		_, _ = fmt.Fprintln(stderr, "Run 'pipeline-sketchbook help' for the commands.")
		return 2
	}
	return 0
}

func newRoot() *cobra.Command {
	var sources []string
	root := &cobra.Command{
		Use: "pipeline-sketchbook", Short: "Shows the experiments behind a mission",
		SilenceUsage: true, SilenceErrors: true, Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := fmt.Fprintf(cmd.OutOrStdout(), guide, Version)
			return err
		},
	}
	root.CompletionOptions.DisableDefaultCmd = true
	root.PersistentFlags().StringArrayVar(&sources, "source", nil,
		"a folder of boards; repeat for more (default: the sources in $PIPELINE_SKETCHBOOK_CONFIG, then ~/.config/pipeline-sketchbook/config.yaml)")
	root.AddCommand(
		&cobra.Command{
			Use: "version", Short: "Print the version", Args: cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				_, err := fmt.Fprintf(cmd.OutOrStdout(), "pipeline-sketchbook %s\n", Version)
				return err
			},
		},
		newCheck(&sources), newBuild(&sources), newServe(&sources),
	)
	return root
}

func newCheck(sources *[]string) *cobra.Command {
	return &cobra.Command{
		Use: "check", Short: "Check every board against its mission's record", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			book, err := open(*sources)
			if err != nil {
				return err
			}
			t, err := book.Check()
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Checked\n  Missions:     %d\n  Boards:       %d\n  Experiments:  %d\n  Problems:     0\n", t.Missions, t.Boards, t.Experiments)
			return err
		},
	}
}

func newBuild(sources *[]string) *cobra.Command {
	var out string
	var dryRun bool
	cmd := &cobra.Command{
		Use: "build", Short: "Write the sketchbook into a folder as plain web pages", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			folder, err := outFolder(out, *sources)
			if err != nil {
				return err
			}
			book, err := open(*sources)
			if err != nil {
				return err
			}
			plan, err := book.Build(folder, dryRun)
			if err != nil {
				return err
			}
			heading, w := "Built", cmd.OutOrStdout()
			if dryRun {
				heading = "Would build"
			}
			if _, err := fmt.Fprintf(w, "%s\n  Open:     %s\n  Written:  %d files\n  Removed:  %d files\n", heading, filepath.Join(folder, "index.html"), len(plan.Write), len(plan.Remove)); err != nil {
				return err
			}
			for _, name := range plan.Remove {
				if _, err := fmt.Fprintf(w, "    %s\n", name); err != nil {
					return err
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&out, "out", "", "the folder to write; new, empty, or an earlier build (default: the site folder beside the config file, when no --source is named)")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "say what would change and write nothing")
	return cmd
}

func newServe(sources *[]string) *cobra.Command {
	var port int
	cmd := &cobra.Command{
		Use: "serve", Short: "Preview the sketchbook on 127.0.0.1", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if _, err := open(*sources); err != nil {
				return err
			}
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			return serve(ctx, cmd.OutOrStdout(), sketchbook.LocalOnly(live(*sources)), port)
		},
	}
	cmd.Flags().IntVar(&port, "port", 8097, "the port to listen on")
	return cmd
}

// live reads the list of sketchbooks again on each request, so one added to the
// config file shows on the next reload.
func live(sources []string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		book, err := open(sources)
		if err != nil {
			http.Error(w, "The list of sketchbooks could not be read: "+err.Error(), http.StatusInternalServerError)
			return
		}
		book.Handler().ServeHTTP(w, r)
	})
}

func serve(ctx context.Context, out io.Writer, h http.Handler, port int) error {
	const op = "cli.serve"
	var lc net.ListenConfig
	l, err := lc.Listen(ctx, "tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		return errs.Wrap(err, errs.CodeUnavailable, op, "open the port")
	}
	if _, err := fmt.Fprintf(out, "The preview is at http://%s\nPress Ctrl+C to stop.\n", l.Addr()); err != nil {
		return errs.Wrap(err, errs.CodeUnavailable, op, "print the address")
	}
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 5 * time.Second}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(l) }()
	select {
	case err := <-done:
		return errs.Wrap(err, errs.CodeUnavailable, op, "serve")
	case <-ctx.Done():
	}
	if err := srv.Close(); err != nil {
		return errs.Wrap(err, errs.CodeUnavailable, op, "stop")
	}
	return nil
}

func open(named []string) (*sketchbook.Sketchbook, error) {
	dirs, err := findSources(named)
	if err != nil {
		return nil, err
	}
	return sketchbook.New(sketchbook.Config{Sources: dirs})
}

// configPath gives the file that lists every sketchbook on this computer.
func configPath() (string, error) {
	if path := os.Getenv("PIPELINE_SKETCHBOOK_CONFIG"); path != "" {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", errs.Wrap(err, errs.CodeUnavailable, "cli.configPath", "find the home folder")
	}
	return filepath.Join(home, ".config", "pipeline-sketchbook", "config.yaml"), nil
}

// outFolder gives the folder to build into. The homepage is the default only when it holds
// every listed sketchbook, so a build of one repository cannot replace it.
func outFolder(out string, sources []string) (string, error) {
	if out != "" {
		return out, nil
	}
	if len(sources) > 0 {
		return "", errs.New(errs.CodeInvalid, "cli.outFolder", "name a folder with --out when you name a --source")
	}
	path, err := configPath()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(path), "site"), nil
}

// findSources gives the folders named on the command line, or else the ones in the config file.
func findSources(named []string) ([]string, error) {
	const op = "cli.findSources"
	if len(named) > 0 {
		return named, nil
	}
	path, err := configPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path) //nolint:gosec // The operator picks the config file.
	if err != nil {
		return nil, errs.Wrap(err, errs.CodeUnavailable, op, "name a folder with --source, or list them in the config file")
	}
	var config struct {
		Sources []string `yaml:"sources"`
	}
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, errs.Wrap(err, errs.CodeInvalid, op, path)
	}
	if len(config.Sources) == 0 {
		return nil, errs.New(errs.CodeInvalid, op, path+" lists no sources")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, errs.Wrap(err, errs.CodeUnavailable, op, "find the home folder")
	}
	for i, s := range config.Sources {
		if rest, ok := strings.CutPrefix(s, "~/"); ok {
			config.Sources[i] = filepath.Join(home, rest)
		}
	}
	return config.Sources, nil
}
