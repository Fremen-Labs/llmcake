// Package hook implements "llmcake hook": a fail-silent prompt hook that
// claims a slice when a submitted prompt is a genuine compliment.
//
// Agent hosts run the hook on every prompt, so every path returns quietly.
// Nothing is printed and the exit status is always 0 unless a slice was
// awarded, in which case one status line goes to stdout.
package hook

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"

	"llmcake/internal/botident"
	"llmcake/internal/jsonx"
)

const (
	// DefaultURL is the loopback service used when LLMCAKE_URL is unset.
	DefaultURL = "http://127.0.0.1:8787"
	// Budget bounds every network call together, so a slow or hung service
	// cannot stall a prompt.
	Budget = 500 * time.Millisecond
	// maxStdin bounds how much of a hook payload is read.
	maxStdin = 1 << 20
	// maxFeedback matches the service body cap; longer prompts cannot be awarded.
	maxFeedback = 4096
	maxReply    = 64 << 10
)

// Options wires the hook. Zero values use the defaults.
type Options struct {
	Stdin     io.Reader
	Stdout    io.Writer
	LookupEnv func(string) string
	Budget    time.Duration
	Client    *http.Client
	// LocalClaim, when set, awards the prompt in a local home directory
	// instead of posting to the HTTP service. It returns the cake name, the
	// spendable balance, whether that balance is known, and whether a slice
	// was awarded.
	LocalClaim LocalClaim
}

// LocalClaim awards one prompt without the HTTP service.
type LocalClaim func(ctx context.Context, text, botID, botName string) (cake string, balance int, balanceOK bool, awarded bool)

// Run reads one prompt from stdin and tries to claim a slice for it.
// It always returns 0.
func Run(ctx context.Context, opt Options) int {
	if opt.Stdin == nil || opt.Stdout == nil {
		return 0
	}
	raw, err := io.ReadAll(io.LimitReader(opt.Stdin, maxStdin+1))
	if err != nil || len(raw) > maxStdin {
		return 0
	}
	text := strings.TrimSpace(Prompt(raw))
	if text == "" || len(text) > maxFeedback {
		return 0
	}
	// Credit the slice to the bot that earned it: explicit LLMCAKE_BOT_* env,
	// bot fields in the payload, then the host (Cursor, Claude Code, Grok)
	// detected from the payload or its environment.
	who := botident.ResolveHook(raw, opt.LookupEnv)
	if opt.LocalClaim != nil {
		cake, bal, found, awarded := opt.LocalClaim(ctx, text, who.ID, who.Name)
		if !awarded {
			return 0
		}
		printAward(opt.Stdout, oneLine(cake), bal, found)
		return 0
	}
	env := ""
	if opt.LookupEnv != nil {
		env = opt.LookupEnv("LLMCAKE_URL")
	}
	base, ok := serviceURL(env)
	if !ok {
		return 0
	}
	budget := opt.Budget
	if budget <= 0 {
		budget = Budget
	}
	ctx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	client := opt.Client
	if client == nil {
		client = loopbackClient()
	}
	cake, ok := postClaim(ctx, client, base, text, who.ID, who.Name)
	if !ok {
		return 0
	}
	bal, found := getBalance(ctx, client, base, who.ID)
	printAward(opt.Stdout, cake, bal, found)
	return 0
}

func printAward(w io.Writer, cake string, bal int, found bool) {
	if cake == "" {
		return
	}
	if found {
		unit := "slices"
		if bal == 1 {
			unit = "slice"
		}
		fmt.Fprintf(w, "llmcake: awarded %s (%d %s)\n", cake, bal, unit)
		return
	}
	fmt.Fprintf(w, "llmcake: awarded %s\n", cake)
}

// promptKeys are the payload fields hosts use for the submitted prompt, in
// priority order. Claude Code and Grok Build send "prompt".
var promptKeys = []string{"prompt", "user_prompt", "userPrompt", "message", "input", "text"}

// Prompt extracts the user's words from a hook payload. A JSON object yields
// the first non-empty string among promptKeys. Anything that is not a JSON
// object is treated as plain text.
func Prompt(raw []byte) string {
	trimmed := bytes.TrimSpace(bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF}))
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return string(raw)
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &obj); err != nil {
		return string(raw)
	}
	for _, key := range promptKeys {
		field, ok := obj[key]
		if !ok {
			continue
		}
		var s string
		if err := json.Unmarshal(field, &s); err == nil && strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

// serviceURL accepts only a loopback http origin, so a stray LLMCAKE_URL
// never sends a prompt off this machine.
func serviceURL(v string) (string, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		v = DefaultURL
	}
	u, err := url.Parse(v)
	if err != nil || u.Scheme != "http" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", false
	}
	if u.Path != "" && u.Path != "/" {
		return "", false
	}
	host := u.Hostname()
	if host != "localhost" {
		ip := net.ParseIP(host)
		if ip == nil || !ip.IsLoopback() {
			return "", false
		}
	}
	if u.Host == "" {
		return "", false
	}
	return "http://" + u.Host, true
}

func loopbackClient() *http.Client {
	return &http.Client{
		Transport: &http.Transport{
			Proxy:             nil,
			DialContext:       (&net.Dialer{Timeout: Budget}).DialContext,
			DisableKeepAlives: true,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return errors.New("hook: redirects are not followed")
		},
	}
}

type claimBody struct {
	Feedback string `json:"feedback"`
	BotID    string `json:"bot_id,omitempty"`
	BotName  string `json:"bot_name,omitempty"`
}

func postClaim(ctx context.Context, client *http.Client, base, text, botID, botName string) (string, bool) {
	body, err := jsonx.Encode(claimBody{Feedback: text, BotID: botID, BotName: botName})
	if err != nil || len(body) > maxFeedback {
		return "", false
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/v1/claims", bytes.NewReader(body))
	if err != nil {
		return "", false
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return "", false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		return "", false
	}
	var claim struct {
		ID       string `json:"id"`
		CakeName string `json:"cake_name"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxReply)).Decode(&claim); err != nil {
		return "", false
	}
	if claim.ID == "" || strings.TrimSpace(claim.CakeName) == "" {
		return "", false
	}
	name := oneLine(claim.CakeName)
	return name, name != ""
}

// getBalance reads the spendable balance of the bot that earned the slice.
// Without ?bot_id= the service reports the default baker, which made every
// non-default bot print "(0 slices)".
func getBalance(ctx context.Context, client *http.Client, base, botID string) (int, bool) {
	target := base + "/v1/balance"
	if id := strings.TrimSpace(botID); id != "" {
		target += "?bot_id=" + url.QueryEscape(id)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return 0, false
	}
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return 0, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, false
	}
	var b struct {
		Balance *int `json:"balance"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxReply)).Decode(&b); err != nil || b.Balance == nil {
		return 0, false
	}
	return *b.Balance, true
}

// oneLine keeps a server-supplied name on one printable line.
func oneLine(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			b.WriteByte(' ')
			continue
		}
		b.WriteRune(r)
	}
	out := strings.Join(strings.Fields(b.String()), " ")
	if len(out) > 120 {
		out = strings.ToValidUTF8(out[:120], "")
	}
	return out
}
