// Package cli is the stdout and stderr contract for llmcake.
package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"llmcake/internal/catalog"
	"llmcake/internal/engine"
	"llmcake/internal/hook"
	"llmcake/internal/positive"
)

const usageLine = "llmcake: usage: llmcake [--home DIR] <claim|serve|mcp|hook|health|version>\n"

// Options wires process inputs. Tests replace the lookups and the catalog bytes.
type Options struct {
	Args       []string
	Stdin      io.Reader
	Stdout     io.Writer
	Stderr     io.Writer
	Version    string
	LookupEnv  func(string) string
	UserConfig func() (string, error)
	IsTerminal func(io.Reader) bool
	Phrases    []byte
	LoadCakes  func() ([]byte, error)
	Now        func() time.Time
}

type parsed struct {
	home       string
	homeSet    bool
	profile    string
	profileSet bool
	web        string
	webSet     bool
	cmd        string
	words      []string
}

// Run executes one invocation. Exit codes are 0 award, 1 usage, 2 no-cake,
// 3 infrastructure, and 4 catalog, lexicon, or another bug at load time.
func Run(ctx context.Context, opt Options) int {
	opt = withDefaults(opt)
	p, code := parseArgs(opt.Args, opt.Stderr)
	if code != 0 {
		return code
	}
	if p.webSet && p.cmd != "serve" {
		fmt.Fprint(opt.Stderr, "llmcake: --web is only valid with serve\n")
		return 1
	}
	if p.profileSet && p.cmd != "mcp" {
		fmt.Fprint(opt.Stderr, "llmcake: --profile is only valid with mcp\n")
		return 1
	}
	switch p.cmd {
	case "version":
		if len(p.words) != 0 {
			fmt.Fprint(opt.Stderr, usageLine)
			return 1
		}
		fmt.Fprintf(opt.Stdout, "llmcake %s\n", opt.Version)
		return 0
	case "health":
		if len(p.words) != 0 {
			fmt.Fprint(opt.Stderr, usageLine)
			return 1
		}
		if err := Check(ctx, opt.LookupEnv("LLMCAKE_BIND")); err != nil {
			fmt.Fprintf(opt.Stderr, "llmcake: %s\n", err)
			return 1
		}
		return 0
	case "claim":
		return claim(ctx, opt, p)
	case "dev-grant":
		return devGrant(ctx, opt, p)
	case "serve":
		if len(p.words) != 0 {
			fmt.Fprint(opt.Stderr, usageLine)
			return 1
		}
		return serve(ctx, opt, p)
	case "hook":
		// Fail-silent by design: a prompt hook must never block or slow a
		// prompt, so arguments are ignored and the status is always 0.
		// An explicit --home claims into that directory instead of posting
		// to the local HTTP service.
		if opt.IsTerminal(opt.Stdin) {
			return 0
		}
		var local hook.LocalClaim
		if p.homeSet {
			home := p.home
			local = func(ctx context.Context, text, botID, botName string) (string, int, bool, bool) {
				return opt.claimLocal(ctx, home, text, botID, botName)
			}
		}
		return hook.Run(ctx, hook.Options{
			Stdin:      opt.Stdin,
			Stdout:     opt.Stdout,
			LookupEnv:  opt.LookupEnv,
			LocalClaim: local,
		})
	case "mcp":
		if len(p.words) != 0 {
			fmt.Fprint(opt.Stderr, usageLine)
			return 1
		}
		return runMCP(ctx, opt, p)
	case "milestone":
		return runMilestone(ctx, opt, p)
	case "hooks":
		return runHooksInstall(opt, p)
	default:
		fmt.Fprintf(opt.Stderr, "llmcake: unknown command %q\n", p.cmd)
		return 1
	}
}

func withDefaults(opt Options) Options {
	if opt.Stdout == nil {
		opt.Stdout = io.Discard
	}
	if opt.Stderr == nil {
		opt.Stderr = io.Discard
	}
	if opt.Stdin == nil {
		opt.Stdin = strings.NewReader("")
	}
	if opt.LookupEnv == nil {
		opt.LookupEnv = os.Getenv
	}
	if opt.UserConfig == nil {
		opt.UserConfig = os.UserConfigDir
	}
	if opt.IsTerminal == nil {
		opt.IsTerminal = stdinIsTerminal
	}
	if opt.Version == "" {
		opt.Version = "dev"
	}
	return opt
}

func parseArgs(args []string, stderr io.Writer) (parsed, int) {
	var p parsed
	flagsDone := false
	var positionals []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if flagsDone {
			positionals = append(positionals, a)
			continue
		}
		if a == "--" {
			flagsDone = true
			continue
		}
		if a == "--home" || strings.HasPrefix(a, "--home=") {
			val, ok := flagValue(a, "--home", &i, args)
			if !ok || val == "" {
				fmt.Fprint(stderr, "llmcake: --home needs a value\n")
				return parsed{}, 1
			}
			p.home, p.homeSet = val, true
			continue
		}
		if a == "--profile" || strings.HasPrefix(a, "--profile=") {
			val, ok := flagValue(a, "--profile", &i, args)
			if !ok || val == "" {
				fmt.Fprint(stderr, "llmcake: --profile needs a value (core or full)\n")
				return parsed{}, 1
			}
			p.profile, p.profileSet = val, true
			continue
		}
		if a == "--web" || strings.HasPrefix(a, "--web=") {
			val, ok := flagValue(a, "--web", &i, args)
			if !ok || val == "" {
				fmt.Fprint(stderr, "llmcake: --web needs a value\n")
				return parsed{}, 1
			}
			p.web, p.webSet = val, true
			continue
		}
		if strings.HasPrefix(a, "-") && a != "-" {
			fmt.Fprintf(stderr, "llmcake: unknown flag %q\n", a)
			return parsed{}, 1
		}
		positionals = append(positionals, a)
	}
	if len(positionals) == 0 {
		fmt.Fprint(stderr, usageLine)
		return parsed{}, 1
	}
	p.cmd = positionals[0]
	p.words = positionals[1:]
	return p, 0
}

func flagValue(arg, name string, i *int, args []string) (string, bool) {
	if arg == name {
		*i++
		if *i >= len(args) {
			return "", false
		}
		return args[*i], true
	}
	return strings.TrimPrefix(arg, name+"="), true
}

func (opt Options) homeDir(p parsed) (string, error) {
	if p.homeSet {
		return p.home, nil
	}
	if v := opt.LookupEnv("LLMCAKE_HOME"); v != "" {
		return v, nil
	}
	dir, err := opt.UserConfig()
	if err != nil {
		return "", fmt.Errorf("home: %w", err)
	}
	return filepath.Join(dir, "llmcake"), nil
}

func (opt Options) load(home string) (*engine.Engine, error) {
	lex, err := positive.Load(opt.Phrases)
	if err != nil {
		return nil, fmt.Errorf("lexicon: %w", err)
	}
	if opt.LoadCakes == nil {
		return nil, fmt.Errorf("catalog: cakes.json is not embedded")
	}
	raw, err := opt.LoadCakes()
	if err != nil {
		return nil, fmt.Errorf("catalog: %w", err)
	}
	cat, err := catalog.Load(raw)
	if err != nil {
		return nil, fmt.Errorf("catalog: %w", err)
	}
	eng, err := engine.New(home, cat, lex)
	if err != nil {
		return nil, fmt.Errorf("catalog: %w", err)
	}
	if opt.Now != nil {
		eng.SetClock(opt.Now)
	}
	return eng, nil
}

func stdinIsTerminal(r io.Reader) bool {
	f, ok := r.(*os.File)
	if !ok {
		return false
	}
	st, err := f.Stat()
	if err != nil {
		return false
	}
	return st.Mode()&os.ModeCharDevice != 0
}
