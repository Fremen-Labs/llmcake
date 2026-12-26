package httpapi

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"llmcake/internal/ledger"
)

func TestComputeStreaks(t *testing.T) {
	now := time.Date(2026, 12, 25, 18, 0, 0, 0, time.UTC)
	mk := func(daysAgo int) ledger.Record {
		return ledger.Record{CreatedUnixMs: now.AddDate(0, 0, -daysAgo).UnixMilli()}
	}

	cases := []struct {
		name        string
		records     []ledger.Record
		wantCurrent int
		wantBest    int
	}{
		{
			name:        "empty",
			records:     nil,
			wantCurrent: 0,
			wantBest:    0,
		},
		{
			name:        "today only with multiple claims",
			records:     []ledger.Record{mk(0), mk(0), mk(0)},
			wantCurrent: 1,
			wantBest:    1,
		},
		{
			name:        "yesterday still active (forgiving)",
			records:     []ledger.Record{mk(3), mk(2), mk(1)},
			wantCurrent: 3,
			wantBest:    3,
		},
		{
			name:        "older best streak vs current",
			records:     []ledger.Record{mk(10), mk(9), mk(8), mk(7), mk(1), mk(0)},
			wantCurrent: 2,
			wantBest:    4,
		},
		{
			name:        "expired streak preserves best",
			records:     []ledger.Record{mk(6), mk(5), mk(4)},
			wantCurrent: 0,
			wantBest:    3,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotCur, gotBest := computeStreaks(tc.records, now)
			if gotCur != tc.wantCurrent || gotBest != tc.wantBest {
				t.Fatalf("computeStreaks() = (%d, %d), want (%d, %d)", gotCur, gotBest, tc.wantCurrent, tc.wantBest)
			}
		})
	}
}

func TestEventsSSEBroadcastAndDisconnect(t *testing.T) {
	srv := New(stubEngine(t), "", ioDiscard())
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// POST is not allowed on /v1/events.
	resp405, err := http.Post(ts.URL+"/v1/events", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	_ = resp405.Body.Close()
	if resp405.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("POST /v1/events status = %d, want 405", resp405.StatusCode)
	}

	ctx, cancel := context.WithCancel(context.Background())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL+"/v1/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /v1/events status = %d, want 200", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Fatalf("Content-Type = %q, want text/event-stream", ct)
	}

	reader := bufio.NewReader(resp.Body)
	firstLine, err := reader.ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(firstLine, ": connected") {
		t.Fatalf("first SSE line = %q, want : connected", firstLine)
	}
	// Consume blank line after comment.
	_, _ = reader.ReadString('\n')

	// Trigger a real claim and verify SSE frame arrives.
	claimResp, err := http.Post(ts.URL+"/v1/claims", "application/json", strings.NewReader(`{"feedback":"pretty cool"}`))
	if err != nil {
		t.Fatal(err)
	}
	_ = claimResp.Body.Close()
	if claimResp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /v1/claims status = %d, want 201", claimResp.StatusCode)
	}

	var eventLine, dataLine string
	for i := 0; i < 6; i++ {
		line, rerr := reader.ReadString('\n')
		if rerr != nil {
			t.Fatalf("reading SSE frame: %v", rerr)
		}
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "event:") {
			eventLine = line
		} else if strings.HasPrefix(line, "data:") {
			dataLine = strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			break
		}
	}
	if eventLine != "event: update" {
		t.Fatalf("event line = %q, want event: update", eventLine)
	}
	var ev liveEvent
	if err := json.Unmarshal([]byte(dataLine), &ev); err != nil {
		t.Fatalf("unmarshal SSE data %q: %v", dataLine, err)
	}
	if ev.Kind != "claim" || ev.CakeName == "" {
		t.Fatalf("unexpected SSE event: %+v", ev)
	}

	// Cancel client context and verify broker cleans up subscriber.
	cancel()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if srv.broker.count() == 0 {
			return
		}
		time.Sleep(15 * time.Millisecond)
	}
	t.Fatalf("broker subscriber count = %d after disconnect, want 0", srv.broker.count())
}
