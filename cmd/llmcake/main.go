// Command llmcake awards cake for courteous, celebratory, or congratulatory feedback.
// This file wires the process. Match rules do not live here.
package main

import (
	_ "time/tzdata"

	"context"
	"io"
	"os"
	"os/signal"
	"syscall"

	"llmcake/data"
	"llmcake/internal/cli"
)

// version is overridden with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return cli.Run(ctx, cli.Options{
		Args:      args,
		Stdin:     stdin,
		Stdout:    stdout,
		Stderr:    stderr,
		Version:   version,
		Phrases:   data.Phrases(),
		LoadCakes: data.Cakes,
	})
}
