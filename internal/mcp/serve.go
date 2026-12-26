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
					},
					"required": []string{"feedback"},
				},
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
	if p.Name != "claim" {
		return toolResult{Content: []toolContent{{Type: "text", Text: "llmcake: unknown tool"}}, IsError: true}
	}
	var args struct {
		Feedback string `json:"feedback"`
	}
	if len(p.Arguments) > 0 {
		if err := json.Unmarshal(p.Arguments, &args); err != nil {
			return toolResult{Content: []toolContent{{Type: "text", Text: "llmcake: bad arguments"}}, IsError: true}
		}
	}
	res, err := eng.Claim(ctx, args.Feedback)
	if err != nil {
		var nc *engine.NoCakeError
		if errors.As(err, &nc) {
			return toolResult{Content: []toolContent{{Type: "text", Text: "no-cake: " + nc.Reason}}, IsError: true}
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
