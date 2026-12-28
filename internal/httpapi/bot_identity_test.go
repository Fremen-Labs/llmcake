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
)

func postClaimJSON(t *testing.T, url, body string, headers map[string]string) (int, ClaimJSON) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, url+"/v1/claims", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out ClaimJSON
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func fetchBots(t *testing.T, url string) map[string]botLeaderboardRow {
	t.Helper()
	resp, err := http.Get(url + "/v1/bots")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out botsResponseJSON
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	m := map[string]botLeaderboardRow{}
	for _, b := range out.Bots {
		m[b.BotID] = b
	}
	return m
}

func TestClaimBotIdentityResolution(t *testing.T) {
	h := func(kv ...string) http.Header {
		hd := http.Header{}
		for i := 0; i+1 < len(kv); i += 2 {
			hd.Set(kv[i], kv[i+1])
		}
		return hd
	}
	cases := []struct {
		body, id, name string
		hdr            http.Header
	}{
		{`{"feedback":"nice"}`, "", "", nil},
		{`{"feedback":"nice","bot_id":"releaseflow-engineering","bot_name":"ReleaseFlow Engineering"}`, "releaseflow-engineering", "ReleaseFlow Engineering", nil},
		{`{"feedback":"nice","bot_name":"ReleaseFlow Engineering"}`, "releaseflow-engineering", "ReleaseFlow Engineering", nil},
		{`{"feedback":"nice","bot":"ReleaseFlow Engineering"}`, "releaseflow-engineering", "ReleaseFlow Engineering", nil},
		{`{"feedback":"nice","agent":{"name":"ReleaseFlow Engineering"}}`, "releaseflow-engineering", "ReleaseFlow Engineering", nil},
		{`{"feedback":"nice","botId":"RF","botName":"ReleaseFlow"}`, "rf", "ReleaseFlow", nil},
		{`{"feedback":"nice"}`, "releaseflow-engineering", "ReleaseFlow Engineering", h("X-Bot-Name", "ReleaseFlow Engineering")},
		{`{"feedback":"nice","bot_id":"body-bot"}`, "body-bot", "body-bot", h("X-Bot-Id", "header-bot")},
		{`{"feedback":"nice","bot_id":"  "}`, "", "", nil},
	}
	for _, c := range cases {
		id, name := claimBotIdentity([]byte(c.body), c.hdr)
		if id != c.id || name != c.name {
			t.Errorf("%s hdr=%v: got (%q,%q) want (%q,%q)", c.body, c.hdr, id, name, c.id, c.name)
		}
	}
}

func TestClaimAsNewBotAppearsInBotsAndEvents(t *testing.T) {
	eng := stubEngine(t)
	srv := New(eng, "", ioDiscard())
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)

	if st, _ := postClaimJSON(t, ts.URL, `{"feedback":"nice work!"}`, nil); st != http.StatusCreated {
		t.Fatalf("default claim status %d", st)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL+"/v1/events", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	lines := make(chan string, 32)
	go func() {
		sc := bufio.NewScanner(resp.Body)
		for sc.Scan() {
			if l := sc.Text(); strings.HasPrefix(l, "data: ") {
				lines <- strings.TrimPrefix(l, "data: ")
			}
		}
	}()
	time.Sleep(200 * time.Millisecond)

	st, claim := postClaimJSON(t, ts.URL, `{"feedback":"merged 1523! great work!","bot_name":"ReleaseFlow Engineering"}`, nil)
	if st != http.StatusCreated {
		t.Fatalf("bot claim status %d", st)
	}
	if claim.BotID != "releaseflow-engineering" || claim.BotName != "ReleaseFlow Engineering" {
		t.Fatalf("claim response bot = %q/%q", claim.BotID, claim.BotName)
	}

	bots := fetchBots(t, ts.URL)
	rf, ok := bots["releaseflow-engineering"]
	if !ok || rf.Slices != 1 || rf.BotName != "ReleaseFlow Engineering" {
		t.Fatalf("new bot missing from /v1/bots: %+v", bots)
	}
	if d := bots["default"]; d.Slices != 1 {
		t.Fatalf("default bot slices = %d, want 1", d.Slices)
	}

	select {
	case l := <-lines:
		var ev liveEvent
		if err := json.Unmarshal([]byte(l), &ev); err != nil {
			t.Fatal(err)
		}
		if ev.Kind != "claim" || ev.BotID != "releaseflow-engineering" || ev.Seq != claim.Seq {
			t.Fatalf("unexpected event %s", l)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no SSE event for bot claim")
	}
	select {
	case l := <-lines:
		t.Fatalf("duplicate SSE event for one claim: %s", l)
	case <-time.After(2500 * time.Millisecond):
	}

	// A claim written straight to the ledger by another process (CLI / MCP)
	// must still reach SSE subscribers through the ledger watcher.
	res, err := eng.ClaimAsBot(ctx, "awesome job!", "cli-bot", "CLI Bot")
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.After(5 * time.Second)
	for {
		select {
		case l := <-lines:
			var ev liveEvent
			_ = json.Unmarshal([]byte(l), &ev)
			if ev.Kind == "claim" && ev.BotID == "cli-bot" && ev.Seq == res.Seq {
				if b := fetchBots(t, ts.URL)["cli-bot"]; b.Slices != 1 {
					t.Fatalf("cli-bot not listed: %+v", b)
				}
				return
			}
		case <-deadline:
			t.Fatal("out-of-process ledger claim did not produce an SSE event")
		}
	}
}
