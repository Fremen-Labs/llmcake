package cli

import (
	"context"
	"fmt"
)

func devGrant(ctx context.Context, opt Options, p parsed) int {
	if len(p.words) != 0 {
		fmt.Fprint(opt.Stderr, usageLine)
		return 1
	}
	if opt.LookupEnv("LLMCAKE_DEV") != "1" {
		fmt.Fprint(opt.Stderr, "llmcake: dev-grant requires LLMCAKE_DEV=1\n")
		return 1
	}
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
	lifetime, err := eng.AwardDevGrant(ctx)
	if err != nil {
		fmt.Fprintf(opt.Stderr, "llmcake: %s\n", err)
		return 3
	}
	fmt.Fprintf(opt.Stdout, "ok slices=1000 lifetime=%d\n", lifetime)
	return 0
}
