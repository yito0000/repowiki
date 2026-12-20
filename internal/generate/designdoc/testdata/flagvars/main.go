// Command flagvars keeps the FlagSets of its subcommands in package variables.
package main

import (
	"flag"
	"fmt"
	"os"
)

var (
	addCmd  = flag.NewFlagSet("add", flag.ExitOnError)
	listCmd = flag.NewFlagSet("list", flag.ExitOnError)
)

func main() {
	verbose := addCmd.Bool("verbose", false, "print more")
	switch os.Args[1] {
	case "add":
		addCmd.Parse(os.Args[2:])
		runAdd(*verbose)
	case "list":
		listCmd.Parse(os.Args[2:])
		runList()
	}
}

func runAdd(verbose bool) { fmt.Println("add", verbose) }

func runList() { fmt.Println("list") }
