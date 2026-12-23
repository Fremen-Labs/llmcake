// Command llmcake awards cake for courteous, celebratory, or congratulatory feedback.
// This file wires the process. Match rules do not live here.
package main

import (
	"fmt"
	"io"
	"os"
)

const version = "0.1.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: llmcake version")
		return 1
	}
	switch args[0] {
	case "-h", "--help", "help":
		fmt.Fprintln(stderr, "usage: llmcake version")
		return 0
	case "version":
		fmt.Fprintln(stdout, "llmcake "+version)
		return 0
	default:
		fmt.Fprintf(stderr, "llmcake: unknown command %q\n", args[0])
		fmt.Fprintln(stderr, "usage: llmcake version")
		return 1
	}
}
