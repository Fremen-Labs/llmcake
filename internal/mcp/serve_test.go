package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"llmcake/data"
	"llmcake/internal/catalog"
	"llmcake/internal/engine"
	"llmcake/internal/positive"
)

func TestToolsListAndClaim(t *testing.T) {
	eng := testEngine(t)
	in := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"claim","arguments":{"feedback":"Nice work"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"claim","arguments":{"feedback":"The cupboard stays shut."}}}`,
	}, "\n") + "\n"
	var out bytes.Buffer
	if err := Serve(context.Background(), Options{Engine: eng, Stdin: strings.NewReader(in), Stdout: &out, Version: "test"}); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 4 {
		t.Fatalf("got %d lines:\n%s", len(lines), out.String())
	}
	var init reply
	if err := json.Unmarshal([]byte(lines[0]), &init); err != nil {
		t.Fatal(err)
	}
	if init.Error != nil {
		t.Fatalf("initialize %+v", init.Error)
	}
	var listed struct {
		Result struct {
			Tools []struct {
				Name string `json:"name"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(lines[1]), &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed.Result.Tools) != 6 || listed.Result.Tools[0].Name != "claim" {
		t.Fatalf("tools %+v", listed.Result.Tools)
	}
	var awarded struct {
		Result toolResult `json:"result"`
	}
	if err := json.Unmarshal([]byte(lines[2]), &awarded); err != nil {
		t.Fatal(err)
	}
	if awarded.Result.IsError || len(awarded.Result.Content) != 1 || !strings.HasPrefix(awarded.Result.Content[0].Text, "ok cake=") {
		t.Fatalf("award %+v", awarded.Result)
	}
	var refused struct {
		Result toolResult `json:"result"`
	}
	if err := json.Unmarshal([]byte(lines[3]), &refused); err != nil {
		t.Fatal(err)
	}
	if !refused.Result.IsError || !strings.HasPrefix(refused.Result.Content[0].Text, "no-cake:") {
		t.Fatalf("refuse %+v", refused.Result)
	}
}

func TestStdoutIsOnlyJSONRPC(t *testing.T) {
	eng := testEngine(t)
	in := `{"jsonrpc":"2.0","id":1,"method":"ping"}` + "\n"
	var out bytes.Buffer
	if err := Serve(context.Background(), Options{Engine: eng, Stdin: strings.NewReader(in), Stdout: &out}); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out.String(), `{"jsonrpc":"2.0"`) {
		t.Fatalf("stdout %q", out.String())
	}
	if strings.Count(out.String(), "\n") != 1 {
		t.Fatalf("embedded newline %q", out.String())
	}
}

func testEngine(t *testing.T) *engine.Engine {
	t.Helper()
	lex, err := positive.Load(data.Phrases())
	if err != nil {
		t.Fatal(err)
	}
	raw, err := data.Cakes()
	if err != nil {
		t.Fatal(err)
	}
	cat, err := catalog.Load(raw)
	if err != nil {
		t.Fatal(err)
	}
	eng, err := engine.New(t.TempDir(), cat, lex)
	if err != nil {
		t.Fatal(err)
	}
	return eng
}

func TestExtendedMCPTools(t *testing.T) {
	eng := testEngine(t)
	in := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"claim","arguments":{"feedback":"Awesome job!","bot_id":"bimble","bot_name":"Bimble"}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"record_milestone","arguments":{"kind":"release_cake","repo":"llmcake","commit_sha":"deadbeef","pr_ref":"#42","bot_id":"bimble"}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"get_status","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"get_awards","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"get_daily_challenge","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"list_bots","arguments":{}}}`,
	}, "\n") + "\n"
	var out bytes.Buffer
	if err := Serve(context.Background(), Options{Engine: eng, Stdin: strings.NewReader(in), Stdout: &out, Version: "test"}); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 6 {
		t.Fatalf("expected 6 JSON-RPC responses, got %d", len(lines))
	}
	for i, line := range lines {
		var resp struct {
			Result toolResult `json:"result"`
		}
		if err := json.Unmarshal([]byte(line), &resp); err != nil {
			t.Fatalf("line %d decode: %v", i, err)
		}
		if resp.Result.IsError {
			t.Fatalf("tool call %d returned error: %+v", i+1, resp.Result)
		}
	}
}
