// Package core does the work.
package core

import (
	"fmt"

	"example.com/mod/tools"
)

//go:generate stringer -type=Kind

// Kind is a kind.
type Kind int

// Runner runs.
type Runner struct{}

// Run runs the runner.
func (r *Runner) Run() string { return fmt.Sprint(tools.Tool()) }

func helper() {}
