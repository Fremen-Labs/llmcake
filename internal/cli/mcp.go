package cli

import (
	"context"
	"fmt"

	"llmcake/internal/cartridge"
	"llmcake/internal/gear"
	"llmcake/internal/mcp"
)

func runMCP(ctx context.Context, opt Options, p parsed) int {
	profile, err := mcp.ParseProfile(p.profile)
	if err != nil {
		fmt.Fprintf(opt.Stderr, "llmcake: %s\n", err)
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
	if err := mcp.Serve(ctx, mcp.Options{
		Engine:    eng,
		Stdin:     opt.Stdin,
		Stdout:    opt.Stdout,
		Version:   opt.Version,
		Profile:   profile,
		LookupEnv: opt.LookupEnv,
	}); err != nil {
		fmt.Fprintf(opt.Stderr, "llmcake: %s\n", err)
		return 3
	}
	return 0
}

// claimLocal awards feedback directly in home, without the HTTP service.
// awarded is false when the words earn no slice; balanceOK reports whether
// the spendable wallet balance could be read.
func (opt Options) claimLocal(ctx context.Context, home, text, botID, botName string) (cake string, balance int, balanceOK bool, awarded bool) {
	eng, err := opt.load(home)
	if err != nil {
		return "", 0, false, false
	}
	res, err := eng.ClaimAsBot(ctx, text, botID, botName)
	if err != nil {
		return "", 0, false, false
	}
	list, err := eng.List(ctx)
	if err != nil {
		return res.CakeName, 0, false, true
	}
	gs, err := gear.Load(home)
	if err != nil {
		return res.CakeName, 0, false, true
	}
	cartSpent, err := cartridge.NewStore(home).ExpansionSpent()
	if err != nil {
		return res.CakeName, 0, false, true
	}
	balance = len(list.Records) - gs.Spent - cartSpent
	if balance < 0 {
		balance = 0
	}
	return res.CakeName, balance, true, true
}
