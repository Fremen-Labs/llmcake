package cli

import (
	"context"
	"fmt"

	"llmcake/internal/mcp"
)

func runMCP(ctx context.Context, opt Options, p parsed) int {
	home, err := opt.homeDir(p)
	if err != nil {
		fmt.Fprintf(opt.Stderr, "llmcake: %s\n", err)
		return 3
	}
	eng, err := opt.load(home)
	if err != nil {
		fmt.Fprintf(opt.Stderr, "llmcake: %s\n", err)
		return 4
	}
	if err := mcp.Serve(ctx, mcp.Options{
		Engine:  eng,
		Stdin:   opt.Stdin,
		Stdout:  opt.Stdout,
		Version: opt.Version,
	}); err != nil {
		fmt.Fprintf(opt.Stderr, "llmcake: %s\n", err)
		return 3
	}
	return 0
}
