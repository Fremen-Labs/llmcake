package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"llmcake/internal/syncledger"
)

func TestSyncCORSAndPrivateNetworkAccess(t *testing.T) {
	srv := New(realEngine(t, t.TempDir()), "", nil)

	// Allowed Pages origin with PNA preflight
	req := httptest.NewRequest(http.MethodOptions, "http://127.0.0.1:8787/v1/sync", nil)
	req.Host = "127.0.0.1:8787"
	req.Header.Set("Origin", "https://fremen-labs.github.io")
	req.Header.Set("Access-Control-Request-Method", "POST")
	req.Header.Set("Access-Control-Request-Headers", "content-type")
	req.Header.Set("Access-Control-Request-Private-Network", "true")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("preflight status = %d, want 204", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://fremen-labs.github.io" {
		t.Fatalf("ACAO = %q", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Private-Network"); got != "true" {
		t.Fatalf("ACAPN = %q, want true", got)
	}

	// Disallowed origin must be rejected with 403
	badReq := httptest.NewRequest(http.MethodOptions, "http://127.0.0.1:8787/v1/sync", nil)
	badReq.Host = "127.0.0.1:8787"
	badReq.Header.Set("Origin", "https://evil.example")
	badRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusForbidden {
		t.Fatalf("evil origin status = %d, want 403", badRec.Code)
	}

	// DNS rebinding Host header still rejected with 400
	rebindReq := httptest.NewRequest(http.MethodGet, "http://evil.example/v1/sync/export", nil)
	rebindReq.Host = "evil.example"
	rebindRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rebindRec, rebindReq)
	if rebindRec.Code != http.StatusBadRequest {
		t.Fatalf("rebind Host status = %d, want 400", rebindRec.Code)
	}
}

func TestSyncEndpointDedupeAndIdempotency(t *testing.T) {
	srv := New(realEngine(t, t.TempDir()), "", nil)

	// 1. Claim one local slice for llmcake
	claimBody := []byte(`{"feedback":"Excellent work!","bot_id":"llmcake","bot_name":"llmcake"}`)
	cReq := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8787/v1/claims", bytes.NewReader(claimBody))
	cReq.Host = "127.0.0.1:8787"
	cReq.Header.Set("Content-Type", "application/json")
	cRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(cRec, cReq)
	if cRec.Code != http.StatusCreated {
		t.Fatalf("local claim status = %d body=%s", cRec.Code, cRec.Body.String())
	}

	nowMs := time.Now().UnixMilli()

	// 2. Sync a public bundle containing:
	//    - the same praise within 15 min (should merge -> origin "both", NOT double count)
	//    - a brand-new public praise (should be added -> origin "public")
	//    - a non-praise "good" (should be rejected)
	bundle := syncledger.Bundle{
		V:        syncledger.BundleVersion,
		Origin:   "public",
		Exported: nowMs,
		Receipts: []syncledger.Receipt{
			{
				ID:      "pub-dup-1",
				BotID:   "llmcake",
				BotName: "llmcake",
				Praise:  "Excellent work!",
				Ts:      nowMs + 120_000,
				CakeID:  "ube-cake",
				Size:    "slice",
				Origin:  "public",
			},
			{
				ID:      "pub-new-2",
				BotID:   "investabot",
				BotName: "investabot",
				Praise:  "Awesome report! Well done.",
				Ts:      nowMs + 200_000,
				CakeID:  "fudge-cake",
				Size:    "wedge",
				Origin:  "public",
			},
			{
				ID:     "pub-bad-3",
				BotID:  "llmcake",
				Praise: "good",
				Ts:     nowMs + 250_000,
				Origin: "public",
			},
		},
	}

	payload, _ := json.Marshal(map[string]any{"bundle": bundle})
	sReq := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8787/v1/sync", bytes.NewReader(payload))
	sReq.Host = "127.0.0.1:8787"
	sReq.Header.Set("Content-Type", "application/json")
	sReq.Header.Set("Origin", "https://fremen-labs.github.io")
	sRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(sRec, sReq)
	if sRec.Code != http.StatusOK {
		t.Fatalf("sync status = %d body=%s", sRec.Code, sRec.Body.String())
	}

	var resp syncResponseJSON
	if err := json.Unmarshal(sRec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode sync resp: %v", err)
	}
	if resp.Total != 2 || resp.Added != 1 || resp.Merged != 1 || resp.Rejected != 1 {
		t.Fatalf("unexpected sync counts: total=%d added=%d merged=%d rejected=%d", resp.Total, resp.Added, resp.Merged, resp.Rejected)
	}

	// Verify /v1/claims returns receipt_origin badges
	lReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8787/v1/claims", nil)
	lReq.Host = "127.0.0.1:8787"
	lRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(lRec, lReq)
	if lRec.Code != http.StatusOK {
		t.Fatalf("list claims status = %d", lRec.Code)
	}
	var listResp claimsJSON
	if err := json.Unmarshal(lRec.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(listResp.Claims) != 2 {
		t.Fatalf("want 2 claims after sync, got %d", len(listResp.Claims))
	}
	origins := map[string]string{}
	for _, c := range listResp.Claims {
		origins[c.BotID] = c.ReceiptOrigin
	}
	if origins["llmcake"] != "both" || origins["investabot"] != "public" {
		t.Fatalf("unexpected receipt origins: %+v", origins)
	}

	// 3. Re-syncing the exact same bundle must be idempotent (0 added, 0 merged).
	sReq2 := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8787/v1/sync", bytes.NewReader(payload))
	sReq2.Host = "127.0.0.1:8787"
	sReq2.Header.Set("Content-Type", "application/json")
	sRec2 := httptest.NewRecorder()
	srv.Handler().ServeHTTP(sRec2, sReq2)
	var resp2 syncResponseJSON
	_ = json.Unmarshal(sRec2.Body.Bytes(), &resp2)
	if resp2.Total != 2 || resp2.Added != 0 || resp2.Merged != 0 {
		t.Fatalf("second sync not idempotent: total=%d added=%d merged=%d", resp2.Total, resp2.Added, resp2.Merged)
	}
}
