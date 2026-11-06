// Package cobra is a stub of spf13/cobra for tests.
package cobra

import "github.com/spf13/pflag"

type Command struct {
	Use   string
	Short string
	Run   func(cmd *Command, args []string)
}

func (c *Command) AddCommand(cmds ...*Command)     {}
func (c *Command) Flags() *pflag.FlagSet           { return &pflag.FlagSet{} }
func (c *Command) PersistentFlags() *pflag.FlagSet { return &pflag.FlagSet{} }
func (c *Command) Execute() error                  { return nil }
