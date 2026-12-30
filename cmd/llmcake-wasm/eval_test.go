package main

import (
	"encoding/json"
	"testing"
	"time"
)

func TestEvaluateJSONAwardsGenuinePraise(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC).UnixMilli()
	raw := evaluateJSON("I love your avatar!", "llmcake", "llmcake", "[]", now, "00112233445566778899aabbccddeeff")
	var resp evalResponse
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !resp.OK || !resp.Accepted || resp.Claim == nil {
		t.Fatalf("expected accepted claim, got %+v", resp)
	}
	if resp.Claim.BotID != "llmcake" || resp.Claim.BotName != "llmcake" {
		t.Fatalf("unexpected bot attribution: %+v", resp.Claim)
	}
	if resp.Claim.Seq != 1 || resp.Claim.CakeName == "" || len(resp.Claim.ID) != 64 {
		t.Fatalf("unexpected claim fields: %+v", resp.Claim)
	}
}

func TestEvaluateJSONRejectsBareGood(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC).UnixMilli()
	raw := evaluateJSON("good", "llmcake", "llmcake", "[]", now, "")
	var resp evalResponse
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !resp.OK || resp.Accepted {
		t.Fatalf("expected bare 'good' to be rejected, got %+v", resp)
	}
	if resp.Reason == "" {
		t.Fatalf("expected non-empty rejection reason")
	}
}

func TestEvaluateJSONAntiGamingScopedPerBot(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC).UnixMilli()
	hist := `[{"seq":1,"created_unix_ms":` + jsonNumber(now-10_000) + `,"feedback":"i love your avatar","bot_id":"llmcake","bot_name":"llmcake"}]`

	// Same bot within 45s cooldown -> rejected with cooldown.
	sameRaw := evaluateJSON("Thanks so much for fixing that tricky bug!", "llmcake", "llmcake", hist, now, "")
	var same evalResponse
	if err := json.Unmarshal([]byte(sameRaw), &same); err != nil {
		t.Fatalf("unmarshal same: %v", err)
	}
	if same.Accepted || same.Reason != "cooldown" {
		t.Fatalf("expected cooldown for same bot, got %+v", same)
	}

	// Different bot at the same timestamp -> accepted with seq 2.
	otherRaw := evaluateJSON("Thanks so much for fixing that tricky bug!", "investabot", "Investabot", hist, now, "")
	var other evalResponse
	if err := json.Unmarshal([]byte(otherRaw), &other); err != nil {
		t.Fatalf("unmarshal other: %v", err)
	}
	if !other.Accepted || other.Claim == nil {
		t.Fatalf("expected different bot to be accepted, got %+v", other)
	}
	if other.Claim.Seq != 2 || other.Claim.BotID != "investabot" {
		t.Fatalf("unexpected other claim: %+v", other.Claim)
	}
}

func TestCatalogJSONReturnsCakes(t *testing.T) {
	raw := catalogJSON()
	var resp catalogResponse
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		t.Fatalf("unmarshal catalog: %v", err)
	}
	if len(resp.Cakes) < 100 || resp.SHA256 == "" {
		t.Fatalf("expected populated catalog, got %d cakes", len(resp.Cakes))
	}
	for _, c := range resp.Cakes {
		if c.Base == "" || c.Region == "" {
			t.Fatalf("cake %q is missing base/region, gallery filters would match nothing: %+v", c.ID, c)
		}
	}
}

func jsonNumber(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}
