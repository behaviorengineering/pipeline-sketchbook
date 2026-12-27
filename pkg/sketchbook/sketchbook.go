// Package sketchbook draws the experiments behind a mission as web pages.
//
// A repository keeps its boards beside its own record and uses this package, or the
// pipeline-sketchbook command, to build its own sketchbook. Nothing is sent anywhere.
package sketchbook

import (
	"net/http"

	"github.com/behaviorengineering/pipeline-sketchbook/internal/errs"
	"github.com/behaviorengineering/pipeline-sketchbook/internal/site"
)

// Config says what goes into a sketchbook.
type Config struct {
	Sources []string // Folders that each hold a mission.yaml and its board files.
}

// Sketchbook is a set of missions ready to draw.
type Sketchbook struct{ site *site.Site }

// Totals counts what a sketchbook holds.
type Totals = site.Totals

// Plan is what a build writes and removes, as paths inside the output folder.
type Plan = site.Plan

// Error is the type of every error this package returns.
type Error = errs.Error

// Code says what kind of failure an Error is.
type Code = errs.Code

// The kinds of failure.
const (
	CodeInvalid     = errs.CodeInvalid
	CodeUnavailable = errs.CodeUnavailable
	CodeInternal    = errs.CodeInternal
)

// New makes a sketchbook. It reads the sources each time it draws, not here.
func New(cfg Config) (*Sketchbook, error) {
	s, err := site.New(cfg.Sources)
	if err != nil {
		return nil, err
	}
	return &Sketchbook{site: s}, nil
}

// Check reads every board and returns every problem at once.
func (b *Sketchbook) Check() (Totals, error) { return b.site.Check() }

// Build writes the pages into dir. They open from disk, with no server.
// It includes the evidence files the boards name, so the folder is as private as they are.
func (b *Sketchbook) Build(dir string, dryRun bool) (Plan, error) { return b.site.Build(dir, dryRun) }

// Handler serves the pages at the root of a server. Use http.StripPrefix to mount it lower down.
// It does not check who is asking: put your own sign-in in front of it.
func (b *Sketchbook) Handler() http.Handler { return b.site.Handler() }

// LocalOnly wraps a handler so it answers only on localhost and 127.0.0.1.
func LocalOnly(next http.Handler) http.Handler { return site.LocalOnly(next) }
