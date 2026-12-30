package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"llmcake/internal/botident"
	"llmcake/internal/engine"
	"llmcake/internal/jsonx"
	"llmcake/internal/publicprofile"
)

func claim(ctx context.Context, opt Options, p parsed) int {
	feedback, code := feedbackText(opt, p.words)
	if code != 0 {
		return code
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
	// LLMCAKE_BOT_ID / LLMCAKE_BOT_NAME win; otherwise a claim run by an agent
	// host (Cursor, Claude Code, Grok) is credited to that host.
	who := botident.ResolveCLI(opt.LookupEnv)
	res, err := eng.ClaimAsBot(ctx, feedback, who.ID, who.Name)
	if err != nil {
		return claimError(opt.Stderr, err)
	}
	name, err := jsonString(res.CakeName)
	if err != nil {
		fmt.Fprintf(opt.Stderr, "llmcake: %s\n", err)
		return 4
	}
	line := fmt.Sprintf("ok cake=%s size=%s name=%s", res.CakeID, res.Size, name)
	if profileURL, replyLine, published := publicprofile.Lookup(ctx, opt.LookupEnv, who.ID); published {
		line += publicprofile.Suffix(profileURL, replyLine)
	}
	fmt.Fprintln(opt.Stdout, line)
	return 0
}

func feedbackText(opt Options, words []string) (string, int) {
	if len(words) > 0 {
		return strings.Join(words, " "), 0
	}
	if opt.IsTerminal(opt.Stdin) {
		fmt.Fprint(opt.Stderr, usageLine)
		return "", 1
	}
	buf := make([]byte, 4097)
	n, err := io.ReadFull(opt.Stdin, buf)
	if err == nil {
		fmt.Fprint(opt.Stderr, "llmcake: stdin too long\n")
		return "", 3
	}
	if err != io.EOF && err != io.ErrUnexpectedEOF {
		fmt.Fprintf(opt.Stderr, "llmcake: stdin: %s\n", err)
		return "", 3
	}
	b := buf[:n]
	if len(b) > 0 && b[len(b)-1] == '\n' {
		b = b[:len(b)-1]
		if len(b) > 0 && b[len(b)-1] == '\r' {
			b = b[:len(b)-1]
		}
	}
	return string(b), 0
}

func claimError(stderr io.Writer, err error) int {
	var nc *engine.NoCakeError
	if errors.As(err, &nc) {
		fmt.Fprintf(stderr, "no-cake: %s\n", nc.Reason)
		return 2
	}
	fmt.Fprintf(stderr, "llmcake: %s\n", err)
	return 3
}

func jsonString(s string) (string, error) {
	b, err := jsonx.Encode(s)
	if err != nil {
		return "", err
	}
	if len(b) == 0 || b[len(b)-1] != '\n' {
		return "", fmt.Errorf("jsonx: encode missing newline")
	}
	return string(b[:len(b)-1]), nil
}
