package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"llmcake/internal/engine"
)

func runMilestone(ctx context.Context, opt Options, p parsed) int {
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
	var req engine.MilestoneRequest
	for i := 0; i < len(p.words); i++ {
		arg := p.words[i]
		next := func() string {
			if i+1 < len(p.words) {
				i++
				return p.words[i]
			}
			return ""
		}
		switch arg {
		case "--kind":
			req.Kind = next()
		case "--repo":
			req.Repo = next()
		case "--sha":
			req.CommitSHA = next()
		case "--pr":
			req.PRRef = next()
		case "--branch":
			req.Branch = next()
		case "--suite":
			req.TestSuite = next()
		case "--bot":
			req.BotID = next()
		}
	}
	rec, _, err := eng.AwardMilestone(ctx, req)
	if err != nil {
		if errors.Is(err, engine.ErrDuplicateMilestone) || errors.Is(err, engine.ErrMilestoneDailyCap) {
			fmt.Fprintf(opt.Stderr, "llmcake: %s\n", err)
			return 2
		}
		fmt.Fprintf(opt.Stderr, "llmcake: %s\n", err)
		return 1
	}
	fmt.Fprintf(opt.Stdout, "%s awarded: %s (%s@%s)\n", rec.Title, rec.CakeName, rec.Repo, rec.CommitSHA)
	return 0
}

const gitHookMarker = "# llmcake-milestone-hook"

func runHooksInstall(opt Options, p parsed) int {
	if len(p.words) != 1 || p.words[0] != "install" {
		fmt.Fprint(opt.Stderr, "llmcake: usage: llmcake hooks install\n")
		return 1
	}
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(opt.Stderr, "llmcake: %s\n", err)
		return 3
	}
	gitDir := filepath.Join(cwd, ".git", "hooks")
	if st, err := os.Stat(gitDir); err != nil || !st.IsDir() {
		fmt.Fprint(opt.Stderr, "llmcake: no .git/hooks directory found in current repo\n")
		return 1
	}
	root, err := os.OpenRoot(gitDir)
	if err != nil {
		fmt.Fprintf(opt.Stderr, "llmcake: %s\n", err)
		return 3
	}
	defer func() { _ = root.Close() }()

	existing := ""
	if raw, err := root.ReadFile("post-merge"); err == nil {
		existing = string(raw)
		if strings.Contains(existing, gitHookMarker) {
			fmt.Fprintln(opt.Stdout, "llmcake git post-merge hook already installed.")
			return 0
		}
	} else {
		existing = "#!/bin/sh\n"
	}
	snippet := "\n" + gitHookMarker + "\n" +
		"REPO=$(basename \"$(git rev-parse --show-toplevel 2>/dev/null || pwd)\")\n" +
		"SHA=$(git rev-parse --short HEAD 2>/dev/null || true)\n" +
		"if [ -n \"$SHA\" ] && command -v llmcake >/dev/null 2>&1; then\n" +
		"  llmcake milestone --kind release_cake --repo \"$REPO\" --sha \"$SHA\" >/dev/null 2>&1 || true\n" +
		"fi\n"
	if err := root.WriteFile("post-merge", []byte(existing+snippet), 0o700); err != nil { // #nosec G306 -- git hook must be executable by owner
		fmt.Fprintf(opt.Stderr, "llmcake: %s\n", err)
		return 3
	}
	fmt.Fprintln(opt.Stdout, "Installed opt-in llmcake post-merge hook in .git/hooks/post-merge (existing hook preserved).")
	return 0
}
