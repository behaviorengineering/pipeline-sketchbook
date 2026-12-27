package site

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/behaviorengineering/pipeline-sketchbook/internal/errs"
)

// manifest lists what the last build wrote, so the next one can clear a page whose board is gone.
const manifest = ".pipeline-sketchbook"

// Plan is what a build writes and removes, as paths inside the output folder.
type Plan struct{ Write, Remove []string }

// Build writes the sketchbook into dir as plain files that open without a server.
// With dryRun it only says what it would do. It writes nothing when a board has a problem.
func (s *Site) Build(dir string, dryRun bool) (Plan, error) {
	const op = "site.Build"
	missions := s.load()
	if _, err := totals(missions); err != nil {
		return Plan{}, err
	}
	before, err := lastBuild(dir)
	if err != nil {
		return Plan{}, err
	}
	files := s.files(missions)
	drawn := make(map[string][]byte, len(files))
	var plan Plan
	for name, f := range files {
		if drawn[name], err = f.draw(); err != nil {
			return Plan{}, errs.Wrap(err, errs.CodeInternal, op, "draw "+name)
		}
		plan.Write = append(plan.Write, name)
	}
	slices.Sort(plan.Write)
	for _, name := range before {
		if _, kept := files[name]; !kept && filepath.IsLocal(name) {
			plan.Remove = append(plan.Remove, name)
		}
	}
	if dryRun {
		return plan, nil
	}
	return plan, apply(dir, plan, drawn)
}

// lastBuild reads what the last build wrote, and refuses a folder that holds someone else's files.
func lastBuild(dir string) ([]string, error) {
	const op = "site.lastBuild"
	data, err := os.ReadFile(filepath.Join(dir, manifest)) //nolint:gosec // The operator names the folder.
	if err == nil {
		return strings.Split(strings.TrimSpace(string(data)), "\n"), nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return nil, errs.Wrap(err, errs.CodeUnavailable, op, "read the last build")
	}
	found, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, errs.Wrap(err, errs.CodeUnavailable, op, "read the output folder")
	}
	if len(found) > 0 {
		return nil, errs.New(errs.CodeInvalid, op, dir+" holds files that are not a sketchbook; name a new or empty folder")
	}
	return nil, nil
}

// apply writes to the folder through os.Root, so no name can reach outside it.
func apply(dir string, plan Plan, drawn map[string][]byte) (err error) {
	const op = "site.apply"
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return errs.Wrap(err, errs.CodeUnavailable, op, "make the output folder")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return errs.Wrap(err, errs.CodeUnavailable, op, "open the output folder")
	}
	defer func() {
		if cerr := root.Close(); cerr != nil && err == nil {
			err = errs.Wrap(cerr, errs.CodeUnavailable, op, "close the output folder")
		}
	}()
	// The list goes first and names old and new files, so a build cut short is still cleared by the next.
	if err := root.WriteFile(manifest, []byte(strings.Join(append(slices.Clone(plan.Write), plan.Remove...), "\n")+"\n"), 0o600); err != nil {
		return errs.Wrap(err, errs.CodeUnavailable, op, "write the list of files")
	}
	for _, name := range plan.Write {
		if err := root.MkdirAll(filepath.Dir(name), 0o750); err != nil {
			return errs.Wrap(err, errs.CodeUnavailable, op, "make a folder for "+name)
		}
		if err := root.WriteFile(name, drawn[name], 0o600); err != nil {
			return errs.Wrap(err, errs.CodeUnavailable, op, "write "+name)
		}
	}
	for _, name := range plan.Remove {
		if err := root.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return errs.Wrap(err, errs.CodeUnavailable, op, "remove "+name)
		}
	}
	if err := root.WriteFile(manifest, []byte(strings.Join(plan.Write, "\n")+"\n"), 0o600); err != nil {
		return errs.Wrap(err, errs.CodeUnavailable, op, "write the list of files")
	}
	return nil
}
