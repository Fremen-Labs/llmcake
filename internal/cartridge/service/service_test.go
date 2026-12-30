package service

import (
	"context"
	"testing"
	"time"

	"llmcake/data"
	"llmcake/internal/cartridge"
	"llmcake/internal/cartridge/dungeon"
	"llmcake/internal/cartridge/mud"
	"llmcake/internal/catalog"
	"llmcake/internal/ledger"
)

func makeClaims(n int) []ledger.Record {
	out := make([]ledger.Record, n)
	for i := 0; i < n; i++ {
		out[i] = ledger.Record{
			V:             1,
			Seq:           uint64(i + 1),
			CakeID:        "tiramisu",
			CakeName:      "Tiramisu",
			Feedback:      "great job!",
			BotID:         "testbot",
			BotName:       "TestBot",
			CreatedUnixMs: int64(1700000000000 + i*1000),
		}
	}
	return out
}

func TestPublicPerBotUnlocksAndHiddenCrumbZero(t *testing.T) {
	rawCakes, err := data.Cakes()
	if err != nil {
		t.Fatalf("ReadFile cakes.json: %v", err)
	}
	cat, err := catalog.Load(rawCakes)
	if err != nil {
		t.Fatalf("catalog.Load: %v", err)
	}
	reg := NewDefaultRegistry("")
	svc := New(reg, Options{PerBotUnlocks: true})
	ctx := context.Background()

	// 0 slices: Sugar Crypt locked, Crumb Zero hidden
	list0, err := svc.List(ctx, EconomySnapshot{Catalog: cat, SlicesEarned: 0, WalletBalance: 0}, true)
	if err != nil {
		t.Fatalf("List(0): %v", err)
	}
	if len(list0.Cartridges) != 1 || list0.Cartridges[0].ID != dungeon.CartridgeID {
		t.Fatalf("expected only Sugar Crypt at 0 slices, got %+v", list0.Cartridges)
	}
	if list0.Cartridges[0].Unlocked {
		t.Fatalf("expected Sugar Crypt locked at 0 slices")
	}

	// Practice run works even when locked, and does not record leaderboard scores
	prac, err := svc.StartSession(ctx, EconomySnapshot{Catalog: cat, SlicesEarned: 0, WalletBalance: 0}, dungeon.CartridgeID, StartSessionRequest{
		PlayerName: "Newbie",
		Practice:   true,
	}, "UTC")
	if err != nil {
		t.Fatalf("StartSession practice: %v", err)
	}
	if !prac.Practice {
		t.Fatalf("expected Practice=true on session")
	}
	act, err := svc.Action(ctx, dungeon.CartridgeID, prac.ID, cartridge.ActionRequest{Type: "wait"}, "UTC")
	if err != nil {
		t.Fatalf("Action practice: %v", err)
	}
	if !act.Session.Practice {
		t.Fatalf("expected Practice=true preserved after action")
	}
	lb, err := svc.Leaderboard(ctx, dungeon.CartridgeID)
	if err != nil {
		t.Fatalf("Leaderboard: %v", err)
	}
	if len(lb.Entries) != 0 {
		t.Fatalf("practice run must not record leaderboard entries, got %d", len(lb.Entries))
	}

	// 10 slices: both Sugar Crypt and Crumb Zero appear and can unlock & start
	eco10 := EconomySnapshot{Claims: makeClaims(10), Catalog: cat, SlicesEarned: 10, WalletBalance: 10}
	list10, err := svc.List(ctx, eco10, false)
	if err != nil {
		t.Fatalf("List(10): %v", err)
	}
	if len(list10.Cartridges) != 2 {
		t.Fatalf("expected both cartridges visible at 10 slices, got %d", len(list10.Cartridges))
	}
	if _, err := svc.Unlock(ctx, eco10, mud.CartridgeID); err != nil {
		t.Fatalf("Unlock mud: %v", err)
	}
	mudSess, err := svc.StartSession(ctx, eco10, mud.CartridgeID, StartSessionRequest{PlayerName: "TestBot"}, "UTC")
	if err != nil {
		t.Fatalf("StartSession mud: %v", err)
	}
	if _, err := svc.Action(ctx, mud.CartridgeID, mudSess.ID, cartridge.ActionRequest{Command: "look"}, "UTC"); err != nil {
		t.Fatalf("Action mud look: %v", err)
	}

	// Expansion deducts wallet balance
	expRes, err := svc.Expand(ctx, eco10, dungeon.CartridgeID, "crypt_size")
	if err != nil {
		t.Fatalf("Expand: %v", err)
	}
	if expRes.Cost != 3 || expRes.WalletBalance != 7 {
		t.Fatalf("expected cost=3 wallet=7, got cost=%d wallet=%d", expRes.Cost, expRes.WalletBalance)
	}

	// Export / Import round-trip preserves session & expansions
	raw, err := reg.Store().ExportJSON()
	if err != nil {
		t.Fatalf("ExportJSON: %v", err)
	}
	reg2 := NewDefaultRegistry("")
	if err := reg2.Store().ImportJSON(raw); err != nil {
		t.Fatalf("ImportJSON: %v", err)
	}
	svc2 := New(reg2, Options{PerBotUnlocks: true, Now: time.Now})
	restored, err := svc2.GetSession(ctx, mud.CartridgeID, mudSess.ID, "UTC")
	if err != nil {
		t.Fatalf("GetSession restored: %v", err)
	}
	if restored.ID != mudSess.ID {
		t.Fatalf("restored session mismatch: %s vs %s", restored.ID, mudSess.ID)
	}
	exp2, _, _ := reg2.Store().GetExpansions()
	if exp2.CryptSize != 1 {
		t.Fatalf("expected CryptSize=1 after restore, got %d", exp2.CryptSize)
	}
}
