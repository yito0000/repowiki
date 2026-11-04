// Package core does the work.
package core

import "io"

//go:generate stringer -type=Kind

// Kind is a kind.
type Kind int

const (
	KindA Kind = iota
	KindB
)

// Doer does things.
type Doer interface {
	Do()
}

// Runner runs.
type Runner struct{}

// Run runs the runner.
func (r *Runner) Run() {
	r.Do()
}

func (r *Runner) Do() {}

func (r *Runner) Read(p []byte) (int, error) { return 0, io.EOF }

var _ Doer = (*Runner)(nil)
var _ io.Reader = (*Runner)(nil)

func init() {}

func init() {}
