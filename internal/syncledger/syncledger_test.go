package syncledger

import (
	"encoding/base64"
	"encoding/json"
	"testing"

	"llmcake/data"
	"llmcake/internal/catalog"
	"llmcake/internal/positive"
)

func loadTestDeps(t *testing.T) (*catalog.Catalog, *positive.Lexicon) {
	t.Helper()
	raw, err := data.Cakes()
	if err != nil {
		t.Fatalf("load cakes: %v", err)
	}
	cat, err := catalog.Load(raw)
	if err != nil {
		t.Fatalf("catalog: %v", err)
	}
	lex, err := positive.Load(data.Phrases())
	if err != nil {
		t.Fatalf("lexicon: %v", err)
	}
	return cat, lex
}

func TestCrossLedgerDedupeWithin15Minutes(t *testing.T) {
	cat, lex := loadTestDeps(t)
	baseTs := int64(1798567200000)

	existing := []Receipt{
		{
			ID:      "local-aaa",
			BotID:   "llmcake",
			BotName: "llmcake",
			Praise:  "Excellent work!",
			Ts:      baseTs,
			CakeID:  cat.Cakes[0].ID,
			Size:    "sliver",
			Origin:  "local",
		},
	}
	incoming := []Receipt{
		{
			ID:      "public-bbb",
			BotID:   "llmcake",
			BotName: "llmcake",
			Praise:  "  excellent   work! ",
			Ts:      baseTs + 7*60*1000, // 7 min later
			CakeID:  cat.Cakes[1].ID,
			Size:    "slice",
			Origin:  "public",
		},
	}

	res, err := Merge(existing, incoming, cat, lex)
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if res.TotalCount != 1 {
		t.Fatalf("want 1 merged receipt, got %d", res.TotalCount)
	}
	if res.AddedCount != 0 || res.MergedCount != 1 {
		t.Fatalf("want added=0 merged=1, got added=%d merged=%d", res.AddedCount, res.MergedCount)
	}
	got := res.Merged[0]
	if got.Origin != "both" {
		t.Fatalf("want origin=both, got %q", got.Origin)
	}
	if len(got.Aliases) != 1 || got.Aliases[0] != "public-bbb" {
		t.Fatalf("want alias [public-bbb], got %v", got.Aliases)
	}

	// Second merge must be idempotent.
	res2, err := Merge(res.Merged, incoming, cat, lex)
	if err != nil {
		t.Fatalf("merge2: %v", err)
	}
	if res2.TotalCount != 1 || res2.AddedCount != 0 || res2.MergedCount != 0 {
		t.Fatalf("second merge not idempotent: total=%d added=%d merged=%d", res2.TotalCount, res2.AddedCount, res2.MergedCount)
	}
}

func TestCrossLedgerDoesNotMergeOutside15MinutesOrDifferentBot(t *testing.T) {
	cat, lex := loadTestDeps(t)
	baseTs := int64(1798567200000)

	existing := []Receipt{
		{
			ID:      "local-1",
			BotID:   "llmcake",
			BotName: "llmcake",
			Praise:  "Excellent work!",
			Ts:      baseTs,
			CakeID:  cat.Cakes[0].ID,
			Size:    "slice",
			Origin:  "local",
		},
	}
	incoming := []Receipt{
		{
			// 16 minutes later -> separate slice
			ID:      "public-later",
			BotID:   "llmcake",
			BotName: "llmcake",
			Praise:  "Excellent work!",
			Ts:      baseTs + 16*60*1000,
			CakeID:  cat.Cakes[1].ID,
			Size:    "slice",
			Origin:  "public",
		},
		{
			// Same timestamp, different bot -> separate slice
			ID:      "public-other-bot",
			BotID:   "investabot",
			BotName: "investabot",
			Praise:  "Excellent work!",
			Ts:      baseTs + 1000,
			CakeID:  cat.Cakes[2].ID,
			Size:    "wedge",
			Origin:  "public",
		},
	}

	res, err := Merge(existing, incoming, cat, lex)
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if res.TotalCount != 3 || res.AddedCount != 2 {
		t.Fatalf("want total=3 added=2, got total=%d added=%d", res.TotalCount, res.AddedCount)
	}
}

func TestMergeRejectsNonPraiseAndBypassesCooldown(t *testing.T) {
	cat, lex := loadTestDeps(t)
	baseTs := int64(1798567200000)

	incoming := []Receipt{
		{ID: "bad-1", BotID: "llmcake", Praise: "good", Ts: baseTs, Origin: "public"},
		{ID: "bad-2", BotID: "llmcake", Praise: "cool", Ts: baseTs + 100, Origin: "public"},
		{ID: "ok-1", BotID: "llmcake", Praise: "Amazing work!", Ts: baseTs + 1000, Origin: "public"},
		{ID: "ok-2", BotID: "llmcake", Praise: "Thank you so much!", Ts: baseTs + 2000, Origin: "public"},
		{ID: "ok-3", BotID: "llmcake", Praise: "Great job on that deployment!", Ts: baseTs + 3000, Origin: "public"},
		{ID: "ok-4", BotID: "llmcake", Praise: "Brilliant architecture!", Ts: baseTs + 4000, Origin: "public"},
		{ID: "ok-5", BotID: "llmcake", Praise: "Fantastic debugging!", Ts: baseTs + 5000, Origin: "public"},
	}

	res, err := Merge(nil, incoming, cat, lex)
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if res.RejectedCount != 2 {
		t.Fatalf("want 2 rejected, got %d (%+v)", res.RejectedCount, res.Rejected)
	}
	if res.AddedCount != 5 || res.TotalCount != 5 {
		t.Fatalf("want 5 valid slices bypassing cooldown/rate-limit, got added=%d total=%d", res.AddedCount, res.TotalCount)
	}
}

func TestBundleEncodeDecodeRoundTripAndV1Compat(t *testing.T) {
	b := Bundle{
		V:        BundleVersion,
		Origin:   "local",
		Exported: 1798567200000,
		Receipts: []Receipt{
			{
				ID:      "abc123",
				BotID:   "llmcake",
				BotName: "llmcake",
				Praise:  "Excellent work!",
				Ts:      1798567200000,
				CakeID:  "ube-cake",
				Size:    "slab",
				Origin:  "both",
				Aliases: []string{"pub999"},
			},
		},
	}

	code, err := EncodeBundle(b)
	if err != nil {
		t.Fatalf("encode v2: %v", err)
	}
	decoded, err := DecodeBundle(code)
	if err != nil {
		t.Fatalf("decode v2: %v", err)
	}
	if len(decoded.Receipts) != 1 || decoded.Receipts[0].Origin != "both" || decoded.Receipts[0].Aliases[0] != "pub999" {
		t.Fatalf("unexpected v2 roundtrip: %+v", decoded)
	}

	zcode, err := EncodeBundleCompressed(b)
	if err != nil {
		t.Fatalf("encode v2z: %v", err)
	}
	zdec, err := DecodeBundle(zcode)
	if err != nil {
		t.Fatalf("decode v2z: %v", err)
	}
	if len(zdec.Receipts) != 1 || zdec.Receipts[0].ID != "abc123" {
		t.Fatalf("unexpected v2z roundtrip: %+v", zdec)
	}

	// Legacy LLMCAKE1: format
	v1Raw, _ := json.Marshal(map[string]any{
		"v":          1,
		"install_id": "0123456789abcdef0123456789abcdef",
		"claims": []map[string]any{
			{
				"id":              "legacy-1",
				"seq":             1,
				"created_unix_ms": 1798567200000,
				"feedback":        "awesome job!",
				"cake_id":         "ube-cake",
				"size":            "slice",
				"bot_id":          "llmcake",
				"bot_name":        "llmcake",
			},
		},
	})
	v1Code := PrefixV1 + base64.RawURLEncoding.EncodeToString(v1Raw)
	v1Dec, err := DecodeBundle(v1Code)
	if err != nil {
		t.Fatalf("decode v1: %v", err)
	}
	if len(v1Dec.Receipts) != 1 || v1Dec.Receipts[0].ID != "legacy-1" || v1Dec.Receipts[0].Origin != "public" {
		t.Fatalf("unexpected v1 decode: %+v", v1Dec)
	}
}
