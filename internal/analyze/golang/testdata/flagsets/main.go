// Command solo has FlagSets that are not subcommands.
package main

import (
	"flag"
	"os"
)

func main() {
	parseSelf(os.Args[1:])
	parseUnnamed(os.Args[1:])
	parseDynamic(os.Args[1], os.Args[2:])
	initLogs()
	runSync(os.Args[2:])
}

func parseSelf(args []string) {
	fs := flag.NewFlagSet("solo", flag.ExitOnError)
	fs.Parse(args)
}

func parseUnnamed(args []string) {
	fs := flag.NewFlagSet("", flag.ExitOnError)
	fs.Parse(args)
}

func parseDynamic(name string, args []string) {
	fs := flag.NewFlagSet(name, flag.ExitOnError)
	fs.Parse(args)
}

func initLogs() {
	fs := flag.NewFlagSet("logs", flag.ExitOnError)
	registerLogFlags(fs)
	fs.Set("v", "2")
}

func registerLogFlags(fs *flag.FlagSet) { fs.Int("v", 0, "log level") }

func runSync(args []string) {
	fs := flag.NewFlagSet("sync", flag.ExitOnError)
	fs.Parse(args)
}
