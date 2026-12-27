// Package mcp is a stdio MCP server with one tool: claim.
package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"llmcake/internal/cartridge"
	"llmcake/internal/engine"
	"llmcake/internal/jsonx"
)

const protocol = "2025-03-26"

// instructions is returned from initialize so hosts that surface server
// instructions tell the model to claim as soon as a compliment arrives.
const instructions = "llmcake awards a slice of cake for genuine kindness. " +
	"The moment the user gives a genuine compliment, thank-you, or celebration " +
	"(for example \"nice work\", \"thanks\", \"awesome\"), call the claim tool right away, " +
	"before or alongside your reply, and pass the user's exact words as feedback. " +
	"Never invent, paraphrase, or repeat praise to win a slice, and do not claim when the user did not praise you. " +
	"If a prompt hook already claimed this message, do not claim it again. " +
	"When a slice is awarded, tell the user the cake name. If llmcake is unavailable, carry on without mentioning it."

// claimDescription tells the model when and how to call claim.
const claimDescription = "Call immediately whenever the user gives a genuine compliment, thank-you, or celebration. " +
	"Pass the user's exact words as feedback. Never fabricate, paraphrase, or repeat praise to win a slice. " +
	"A result starting with ok means a slice was awarded; tell the human the cake name. " +
	"no-cake means the words were not an award; do not retry with different wording."

// Options wires the engine and the stdio streams.
type Options struct {
	Engine  *engine.Engine
	Stdin   io.Reader
	Stdout  io.Writer
	Version string
}

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type reply struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type toolContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type toolResult struct {
	Content []toolContent `json:"content"`
	IsError bool          `json:"isError"`
}

// Serve reads newline-delimited JSON-RPC from stdin until EOF or ctx ends.
func Serve(ctx context.Context, opt Options) error {
	if opt.Engine == nil {
		return fmt.Errorf("mcp: empty engine")
	}
	if opt.Stdin == nil {
		opt.Stdin = bytes.NewReader(nil)
	}
	if opt.Stdout == nil {
		return fmt.Errorf("mcp: empty stdout")
	}
	if opt.Version == "" {
		opt.Version = "dev"
	}
	sc := bufio.NewScanner(opt.Stdin)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for sc.Scan() {
		if err := ctx.Err(); err != nil {
			return err
		}
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		if err := handle(ctx, opt, line); err != nil {
			return err
		}
	}
	if err := sc.Err(); err != nil {
		return fmt.Errorf("mcp: read: %w", err)
	}
	return nil
}

func handle(ctx context.Context, opt Options, line []byte) error {
	var req request
	if err := json.Unmarshal(line, &req); err != nil {
		return write(opt.Stdout, reply{
			JSONRPC: "2.0",
			Error:   &rpcError{Code: -32700, Message: "parse error"},
		})
	}
	if req.Method == "" {
		return write(opt.Stdout, reply{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &rpcError{Code: -32600, Message: "invalid request"},
		})
	}
	if strings.HasPrefix(req.Method, "notifications/") {
		return nil
	}
	if len(req.ID) == 0 {
		return nil
	}
	switch req.Method {
	case "initialize":
		return write(opt.Stdout, reply{JSONRPC: "2.0", ID: req.ID, Result: initializeResult(opt, req.Params)})
	case "ping":
		return write(opt.Stdout, reply{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{}})
	case "tools/list":
		return write(opt.Stdout, reply{JSONRPC: "2.0", ID: req.ID, Result: toolsList()})
	case "tools/call":
		return write(opt.Stdout, reply{JSONRPC: "2.0", ID: req.ID, Result: call(ctx, opt.Engine, req.Params)})
	default:
		return write(opt.Stdout, reply{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &rpcError{Code: -32601, Message: "method not found"},
		})
	}
}

func initializeResult(opt Options, params json.RawMessage) map[string]any {
	version := protocol
	var p struct {
		ProtocolVersion string `json:"protocolVersion"`
	}
	if len(params) > 0 {
		_ = json.Unmarshal(params, &p)
		if p.ProtocolVersion != "" {
			version = p.ProtocolVersion
		}
	}
	return map[string]any{
		"protocolVersion": version,
		"capabilities":    map[string]any{"tools": map[string]any{}},
		"serverInfo":      map[string]any{"name": "llmcake", "version": opt.Version},
		"instructions":    instructions,
	}
}

func toolsList() map[string]any {
	return map[string]any{
		"tools": []map[string]any{
			{
				"name":        "claim",
				"description": claimDescription,
				"inputSchema": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"feedback": map[string]any{
							"type":        "string",
							"description": "The human's exact words.",
						},
						"bot_id": map[string]any{
							"type":        "string",
							"description": "Optional bot identifier for per-bot ledger attribution.",
						},
						"bot_name": map[string]any{
							"type":        "string",
							"description": "Optional display name of the bot.",
						},
					},
					"required": []string{"feedback"},
				},
			},
			{
				"name":        "get_status",
				"description": "Return lifetime cake slices, milestones count, and today's UTC daily challenge date.",
				"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
			},
			{
				"name":        "get_awards",
				"description": "Return the Arcade Trophy Case progress and unlocked achievement count.",
				"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
			},
			{
				"name":        "get_daily_challenge",
				"description": "Return today's UTC Daily Seeded Challenge codes for Sugar Crypt and Crumb Zero.",
				"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
			},
			{
				"name":        "record_milestone",
				"description": "Award a verified Release Cake (release_cake) or Bug-Squash Tart (bug_squash_tart) for shipped dev work.",
				"inputSchema": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"kind":       map[string]any{"type": "string", "description": "release_cake or bug_squash_tart"},
						"repo":       map[string]any{"type": "string"},
						"commit_sha": map[string]any{"type": "string"},
						"pr_ref":     map[string]any{"type": "string"},
						"bot_id":     map[string]any{"type": "string"},
					},
					"required": []string{"kind", "repo", "commit_sha"},
				},
			},
			{
				"name":        "list_bots",
				"description": "List per-bot earned cake slice counts from the shared bakery ledger.",
				"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
			},
		},
	}
}

func call(ctx context.Context, eng *engine.Engine, params json.RawMessage) toolResult {
	var p struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return toolResult{Content: []toolContent{{Type: "text", Text: "llmcake: bad arguments"}}, IsError: true}
	}
	switch p.Name {
	case "get_status":
		list, err := eng.List(ctx)
		if err != nil {
			return toolResult{Content: []toolContent{{Type: "text", Text: "llmcake: infrastructure"}}, IsError: true}
		}
		ms, _ := eng.ListMilestones()
		return toolResult{Content: []toolContent{{Type: "text", Text: fmt.Sprintf("ok slices=%d milestones=%d daily_utc=%s", len(list.Records), len(ms), cartridge.TodayUTC())}}, IsError: false}
	case "get_awards":
		st := cartridge.NewStore(eng.Home())
		views, _, err := st.GetAwards()
		if err != nil {
			return toolResult{Content: []toolContent{{Type: "text", Text: "llmcake: infrastructure"}}, IsError: true}
		}
		unlocked := 0
		for _, v := range views {
			if v.Unlocked {
				unlocked++
			}
		}
		return toolResult{Content: []toolContent{{Type: "text", Text: fmt.Sprintf("ok unlocked=%d total=%d", unlocked, len(views))}}, IsError: false}
	case "get_daily_challenge":
		day := cartridge.TodayUTC()
		_, dCode := cartridge.DailySeed("dungeon-crawler", day)
		_, mCode := cartridge.DailySeed("hidden-mud", day)
		return toolResult{Content: []toolContent{{Type: "text", Text: fmt.Sprintf("ok date=%s dungeon=%s mud=%s", day, dCode, mCode)}}, IsError: false}
	case "record_milestone":
		var mreq engine.MilestoneRequest
		if len(p.Arguments) > 0 {
			if err := json.Unmarshal(p.Arguments, &mreq); err != nil {
				return toolResult{Content: []toolContent{{Type: "text", Text: "llmcake: bad arguments"}}, IsError: true}
			}
		}
		rec, _, err := eng.AwardMilestone(ctx, mreq)
		if err != nil {
			msg := "no-cake: " + err.Error()
			switch {
			case errors.Is(err, engine.ErrDuplicateMilestone):
				msg = "no-cake: duplicate-milestone — This commit/PR milestone was already claimed for a cake slice; each shipped commit or PR can only be rewarded once."
			case errors.Is(err, engine.ErrMilestoneDailyCap):
				msg = "no-cake: daily-cap — Daily milestone cake cap reached (max 6 shipped-work milestones per UTC day). Try again after midnight UTC."
			}
			return toolResult{Content: []toolContent{{Type: "text", Text: msg}}, IsError: true}
		}
		return toolResult{Content: []toolContent{{Type: "text", Text: fmt.Sprintf("ok kind=%s cake=%q repo=%s", rec.Kind, rec.CakeName, rec.Repo)}}, IsError: false}
	case "list_bots":
		list, err := eng.List(ctx)
		if err != nil {
			return toolResult{Content: []toolContent{{Type: "text", Text: "llmcake: infrastructure"}}, IsError: true}
		}
		counts := map[string]int{}
		for _, rec := range list.Records {
			id := rec.BotID
			if id == "" {
				id = "default"
			}
			counts[id]++
		}
		parts := make([]string, 0, len(counts))
		for k, v := range counts {
			parts = append(parts, fmt.Sprintf("%s:%d", k, v))
		}
		return toolResult{Content: []toolContent{{Type: "text", Text: "ok bots=" + strings.Join(parts, ",")}}, IsError: false}
	case "claim":
	default:
		return toolResult{Content: []toolContent{{Type: "text", Text: "llmcake: unknown tool"}}, IsError: true}
	}
	var args struct {
		Feedback string `json:"feedback"`
		BotID    string `json:"bot_id"`
		BotName  string `json:"bot_name"`
	}
	if len(p.Arguments) > 0 {
		if err := json.Unmarshal(p.Arguments, &args); err != nil {
			return toolResult{Content: []toolContent{{Type: "text", Text: "llmcake: bad arguments"}}, IsError: true}
		}
	}
	res, err := eng.ClaimAsBot(ctx, args.Feedback, args.BotID, args.BotName)
	if err != nil {
		var nc *engine.NoCakeError
		if errors.As(err, &nc) {
			msg := fmt.Sprintf("no-cake: %s — %s", nc.Reason, nc.HumanMessage())
			if nc.RetryAfterSec > 0 {
				msg += fmt.Sprintf(" [retry_after_seconds=%d]", nc.RetryAfterSec)
			}
			return toolResult{Content: []toolContent{{Type: "text", Text: msg}}, IsError: true}
		}
		return toolResult{Content: []toolContent{{Type: "text", Text: "llmcake: infrastructure"}}, IsError: true}
	}
	name, err := jsonString(res.CakeName)
	if err != nil {
		return toolResult{Content: []toolContent{{Type: "text", Text: "llmcake: infrastructure"}}, IsError: true}
	}
	text := fmt.Sprintf("ok cake=%s size=%s name=%s", res.CakeID, res.Size, name)
	return toolResult{Content: []toolContent{{Type: "text", Text: text}}, IsError: false}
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

func write(w io.Writer, r reply) error {
	b, err := jsonx.Encode(r)
	if err != nil {
		return err
	}
	_, err = w.Write(b)
	return err
}
