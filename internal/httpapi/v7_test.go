package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"llmcake/internal/cartridge/dungeon"
)

func TestV7AutoDelveAndHardcoreEndpoints(t *testing.T) {
	ts := newTestServerWithSlices(t, 10)
	defer ts.Close()

	// 1. Official Daily Auto-Delve should be ranked on attempt 1 and unranked on attempt 2.
	body1 := []byte(`{"player_name":"Bimble","bot_id":"bimble","daily":true,"max_turns":40}`)
	r1, err := http.Post(ts.URL+"/v1/cartridges/dungeon-crawler/auto-delve", "application/json", bytes.NewReader(body1))
	if err != nil || r1.StatusCode != http.StatusOK {
		t.Fatalf("auto-delve #1 failed: err=%v status=%v", err, r1)
	}
	defer r1.Body.Close()
	var rep1 dungeon.AutoDelveReplay
	if err := json.NewDecoder(r1.Body).Decode(&rep1); err != nil {
		t.Fatal(err)
	}
	if !rep1.IsDaily || !rep1.DailyRanked || len(rep1.Frames) < 5 {
		t.Fatalf("expected ranked daily replay with >=5 frames, got daily=%v ranked=%v frames=%d", rep1.IsDaily, rep1.DailyRanked, len(rep1.Frames))
	}

	r2, err := http.Post(ts.URL+"/v1/cartridges/dungeon-crawler/auto-delve", "application/json", bytes.NewReader(body1))
	if err != nil || r2.StatusCode != http.StatusOK {
		t.Fatalf("auto-delve #2 failed: err=%v status=%v", err, r2)
	}
	defer r2.Body.Close()
	var rep2 dungeon.AutoDelveReplay
	if err := json.NewDecoder(r2.Body).Decode(&rep2); err != nil {
		t.Fatal(err)
	}
	if rep2.DailyRanked {
		t.Fatalf("expected 2nd daily auto-delve attempt on same UTC day to be unranked")
	}

	// 2. Start Hardcore Burnt Batch session via POST /v1/cartridges/dungeon-crawler/start.
	hcResp, err := http.Post(ts.URL+"/v1/cartridges/dungeon-crawler/sessions", "application/json", bytes.NewReader([]byte(`{"player_name":"Bimble","hardcore":true}`)))
	if err != nil || hcResp.StatusCode != http.StatusCreated {
		t.Fatalf("start hardcore failed: err=%v status=%v", err, hcResp)
	}
	defer hcResp.Body.Close()
	var sess struct {
		Hardcore bool `json:"hardcore"`
		State    struct {
			Biome           string  `json:"biome"`
			Hardcore        bool    `json:"hardcore"`
			ScoreMultiplier float64 `json:"score_multiplier"`
		} `json:"state"`
	}
	if err := json.NewDecoder(hcResp.Body).Decode(&sess); err != nil {
		t.Fatal(err)
	}
	if !sess.Hardcore || !sess.State.Hardcore || sess.State.Biome != "burnt_batch" || sess.State.ScoreMultiplier < 2.0 {
		t.Fatalf("unexpected hardcore session payload: %+v", sess)
	}
}

func TestV7AntiGamingClearErrorMessages(t *testing.T) {
	eng := realEngine(t, t.TempDir())
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	eng.SetClock(func() time.Time { return now })

	srv := New(eng, "", nil)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	postClaim := func(fb string) (*http.Response, errJSON) {
		body, _ := json.Marshal(map[string]string{"feedback": fb})
		resp, err := http.Post(ts.URL+"/v1/claims", "application/json", bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		var ej errJSON
		_ = json.NewDecoder(resp.Body).Decode(&ej)
		_ = resp.Body.Close()
		return resp, ej
	}

	// First genuine claim succeeds.
	r, _ := postClaim("Awesome work shipping the new dungeon generator!")
	if r.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 for first claim, got %d", r.StatusCode)
	}

	// 1. Cooldown rejection (429 + Retry-After + message + retry_after_seconds).
	now = now.Add(10 * time.Second)
	r, ej := postClaim("Thank you for fixing the flaky race condition in the store!")
	if r.StatusCode != http.StatusTooManyRequests || ej.Reason != "cooldown" || ej.RetryAfterSeconds <= 0 || r.Header.Get("Retry-After") == "" || !strings.Contains(ej.Message, "cooldown") {
		t.Fatalf("expected clear 429 cooldown response, got status=%d header=%q body=%+v", r.StatusCode, r.Header.Get("Retry-After"), ej)
	}

	// 2. Duplicate / synonym rejection (422 + message + retry_after_seconds).
	now = now.Add(50 * time.Second)
	r, ej = postClaim("Great job shipping the new dungeon generator!!")
	if r.StatusCode != http.StatusUnprocessableEntity || ej.Reason != "duplicate" || ej.RetryAfterSeconds <= 0 || !strings.Contains(strings.ToLower(ej.Message), "similar") {
		t.Fatalf("expected clear 422 duplicate response, got status=%d body=%+v", r.StatusCode, ej)
	}

	// 3. Terse low-effort repeat rejection (422 + message + retry_after_seconds).
	now = now.Add(60 * time.Second)
	r, _ = postClaim("Thanks!")
	if r.StatusCode != http.StatusCreated {
		t.Fatalf("expected first terse praise to succeed, got %d", r.StatusCode)
	}
	now = now.Add(60 * time.Second)
	r, ej = postClaim("Bravo!")
	if r.StatusCode != http.StatusUnprocessableEntity || ej.Reason != "low-effort-repeat" || ej.RetryAfterSeconds <= 0 || !strings.Contains(strings.ToLower(ej.Message), "word") {
		t.Fatalf("expected clear 422 low-effort-repeat response, got status=%d body=%+v", r.StatusCode, ej)
	}

	// 4. Sliding-window cap (4 claims per 30m -> 5th returns 429 with clear message).
	now = now.Add(60 * time.Second)
	r, _ = postClaim("Brilliant job tuning the Web Audio chiptune synthesizer tracks!")
	if r.StatusCode != http.StatusCreated {
		t.Fatalf("expected 3rd claim 201, got %d", r.StatusCode)
	}
	now = now.Add(60 * time.Second)
	r, _ = postClaim("Well done building the Burnt Batch hardcore mode!")
	if r.StatusCode != http.StatusCreated {
		t.Fatalf("expected 4th claim 201, got %d", r.StatusCode)
	}
	now = now.Add(60 * time.Second)
	r, ej = postClaim("Thank you for polishing the Spectator TV replay scrubber!")
	if r.StatusCode != http.StatusTooManyRequests || ej.Reason != "rate-limited" || ej.RetryAfterSeconds <= 0 || r.Header.Get("Retry-After") == "" || !strings.Contains(strings.ToLower(ej.Message), "cap") {
		t.Fatalf("expected clear 429 rate-limited response, got status=%d header=%q body=%+v", r.StatusCode, r.Header.Get("Retry-After"), ej)
	}

	// 5. Milestone duplicate (409) and daily cap (429 + Retry-After + clear message).
	postMile := func(sha string) (*http.Response, errJSON) {
		payload := fmt.Sprintf(`{"kind":"release_cake","repo":"llmcake","commit_sha":"%s"}`, sha)
		resp, err := http.Post(ts.URL+"/v1/milestones", "application/json", strings.NewReader(payload))
		if err != nil {
			t.Fatal(err)
		}
		var ej errJSON
		_ = json.NewDecoder(resp.Body).Decode(&ej)
		_ = resp.Body.Close()
		return resp, ej
	}
	r, _ = postMile("sha-1")
	if r.StatusCode != http.StatusCreated {
		t.Fatalf("expected milestone 201, got %d", r.StatusCode)
	}
	r, ej = postMile("sha-1")
	if r.StatusCode != http.StatusConflict || ej.Reason != "duplicate-milestone" || !strings.Contains(strings.ToLower(ej.Message), "already claimed") {
		t.Fatalf("expected clear 409 duplicate-milestone, got status=%d body=%+v", r.StatusCode, ej)
	}
	for i := 2; i <= 6; i++ {
		r, _ = postMile(fmt.Sprintf("sha-%d", i))
		if r.StatusCode != http.StatusCreated {
			t.Fatalf("expected milestone %d 201, got %d", i, r.StatusCode)
		}
	}
	r, ej = postMile("sha-7")
	if r.StatusCode != http.StatusTooManyRequests || ej.Reason != "daily-cap" || ej.RetryAfterSeconds <= 0 || r.Header.Get("Retry-After") == "" || !strings.Contains(strings.ToLower(ej.Message), "max 6") {
		t.Fatalf("expected clear 429 daily-cap milestone, got status=%d header=%q body=%+v", r.StatusCode, r.Header.Get("Retry-After"), ej)
	}
}
