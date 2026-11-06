// Command tool is a cobra application.
package main

import "github.com/spf13/cobra"

var rootCmd = &cobra.Command{Use: "tool", Short: "A tool"}

var genCmd = &cobra.Command{Use: "generate [path]", Short: "Generate files"}

var out string

func init() {
	rootCmd.AddCommand(genCmd)
	genCmd.Flags().StringVar(&out, "out", "wiki", "output directory")
	f := rootCmd.PersistentFlags()
	f.Bool("verbose", false, "verbose output")
}

func main() { rootCmd.Execute() }
