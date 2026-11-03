package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: repowiki <repository path>")
		os.Exit(2)
	}
	fmt.Printf("repowiki: %s (not implemented yet)\n", os.Args[1])
}
