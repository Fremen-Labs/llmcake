package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestMCPAntiGamingAndMilestoneClearMessages(t *testing.T) {
	eng := testEngine(t)
	now := time.Date(2026, 12, 26, 15, 0, 0, 0, time.UTC)
	eng.SetClock(func() time.Time { return now })

	in := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"claim","arguments":{"feedback":"Awesome work building the Spectator TV mode!"}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"claim","arguments":{"feedback":"Thank you for the super fast fix!"}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"record_milestone","arguments":{"kind":"release_cake","repo":"llmcake","commit_sha":"abc1234"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"record_milestone","arguments":{"kind":"release_cake","repo":"llmcake","commit_sha":"abc1234"}}}`,
	}, "\n") + "\n"

	var out bytes.Buffer
	if err := Serve(context.Background(), Options{Engine: eng, Stdin: strings.NewReader(in), Stdout: &out, Version: "test"}); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 4 {
		t.Fatalf("expected 4 replies, got %d: %s", len(lines), out.String())
	}

	var cooldownReply struct {
		Result toolResult `json:"result"`
	}
	if err := json.Unmarshal([]byte(lines[1]), &cooldownReply); err != nil {
		t.Fatal(err)
	}
	cdText := cooldownReply.Result.Content[0].Text
	if !cooldownReply.Result.IsError || !strings.Contains(cdText, "cooldown") || !strings.Contains(cdText, "retry_after_seconds=") || !strings.Contains(cdText, "please wait") {
		t.Fatalf("expected clear MCP cooldown message with retry_after_seconds, got: %q", cdText)
	}

	var dupMileReply struct {
		Result toolResult `json:"result"`
	}
	if err := json.Unmarshal([]byte(lines[3]), &dupMileReply); err != nil {
		t.Fatal(err)
	}
	dmText := dupMileReply.Result.Content[0].Text
	if !dupMileReply.Result.IsError || !strings.Contains(dmText, "duplicate-milestone") || !strings.Contains(dmText, "already claimed") {
		t.Fatalf("expected clear MCP duplicate-milestone message, got: %q", dmText)
	}
}
