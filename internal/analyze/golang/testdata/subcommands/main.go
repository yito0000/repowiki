// Command todo manages a list of tasks.
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("no command")
	}
	switch args[0] {
	case "init":
		return runInit(args[1:])
	case "add":
		return runAdd(args[1:])
	case "list":
		return runList(args[1:])
	case "done":
		return runDone(args[1:])
	}
	return fmt.Errorf("unknown command %q", args[0])
}

func runInit(args []string) error {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	force := fs.Bool("force", false, "overwrite the file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	return save(*force)
}

func runAdd(args []string) error {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	return save(true)
}

func runList(args []string) error {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	all := fs.Bool("all", false, "show finished tasks")
	if err := fs.Parse(args); err != nil {
		return err
	}
	fmt.Println(*all)
	return nil
}

func runDone(args []string) error {
	fs := flag.NewFlagSet("done", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	return save(true)
}

func save(force bool) error { return os.WriteFile("todo.txt", nil, 0o600) }
