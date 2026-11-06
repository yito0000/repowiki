// Package pflag is a stub of spf13/pflag for tests.
package pflag

type FlagSet struct{}

func (f *FlagSet) StringVar(p *string, name, value, usage string)                  {}
func (f *FlagSet) StringP(name, shorthand, value, usage string) *string            { return new(string) }
func (f *FlagSet) Bool(name string, value bool, usage string) *bool                { return new(bool) }
func (f *FlagSet) IntVarP(p *int, name, shorthand string, value int, usage string) {}
