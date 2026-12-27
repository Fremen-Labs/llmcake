package dungeon

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"llmcake/internal/cartridge"
)

func TestAutoDelveDeterministicReplayAndCommentary(t *testing.T) {
	c := New()
	opts := AutoDelveOptions{
		Start: cartridge.StartOptions{
			SessionID:    "ad-1",
			PlayerName:   "Bimble",
			BotID:        "bimble",
			Avatar:       cartridge.NewBuiltinAvatarProvider().DefaultAvatar(),
			SeedOverride: 424242,
			HasSeed:      true,
		},
		MaxTurns:    60,
		RecordStats: false,
	}
	replayA, err := c.RunAutoDelve(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAutoDelve A: %v", err)
	}
	replayB, err := c.RunAutoDelve(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAutoDelve B: %v", err)
	}
	if len(replayA.Frames) < 5 {
		t.Fatalf("expected >=5 replay frames, got %d", len(replayA.Frames))
	}
	if len(replayA.Frames[0].Grid) == 0 {
		t.Fatalf("frame 0 must include full dungeon grid")
	}
	if replayA.Summary.FinalScore != replayB.Summary.FinalScore || len(replayA.Frames) != len(replayB.Frames) {
		t.Fatalf("expected deterministic replay for fixed seed, got A=%+v B=%+v", replayA.Summary, replayB.Summary)
	}
	for i, fr := range replayA.Frames {
		if strings.TrimSpace(fr.Commentary) == "" {
			t.Fatalf("frame %d missing play-by-play commentary", i)
		}
	}
}

func TestHardcoreBurntBatchRulesetAndAwards(t *testing.T) {
	store := cartridge.NewStore(t.TempDir())
	c := NewWithStore(store)
	av := cartridge.NewBuiltinAvatarProvider().DefaultAvatar()

	normSess, err := c.Start(context.Background(), cartridge.StartOptions{
		SessionID: "norm-1", PlayerName: "Bimble", Avatar: av, SeedOverride: 7777, HasSeed: true,
	})
	if err != nil {
		t.Fatalf("Start normal: %v", err)
	}
	hcSess, err := c.Start(context.Background(), cartridge.StartOptions{
		SessionID: "hc-1", PlayerName: "Bimble", Avatar: av, SeedOverride: 7777, HasSeed: true, Hardcore: true,
	})
	if err != nil {
		t.Fatalf("Start hardcore: %v", err)
	}

	var normSt, hcSt State
	if err := json.Unmarshal(normSess.State, &normSt); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(hcSess.State, &hcSt); err != nil {
		t.Fatal(err)
	}
	if !hcSess.Hardcore || !hcSt.Hardcore {
		t.Fatalf("expected Hardcore flag true on session & state")
	}
	if hcSt.Biome != "burnt_batch" {
		t.Fatalf("expected burnt_batch biome, got %q", hcSt.Biome)
	}
	if hcSt.ScoreMultiplier != normSt.ScoreMultiplier*2.0 {
		t.Fatalf("expected 2x score multiplier in hardcore: norm=%.2f hc=%.2f", normSt.ScoreMultiplier, hcSt.ScoreMultiplier)
	}
	if countTile(hcSt.Grid, 'V') < countTile(normSt.Grid, 'V')+2 {
		t.Fatalf("expected extra Oven Vents in Burnt Batch: norm=%d hc=%d", countTile(normSt.Grid, 'V'), countTile(hcSt.Grid, 'V'))
	}
	if len(hcSt.Enemies) == 0 || !strings.HasPrefix(hcSt.Enemies[0].Name, "Cursed ") {
		t.Fatalf("expected Cursed enemies in Burnt Batch, got %+v", hcSt.Enemies)
	}
	if hcSt.Enemies[0].MaxHP <= normSt.Enemies[0].MaxHP {
		t.Fatalf("expected boosted enemy HP in Burnt Batch: norm=%d hc=%d", normSt.Enemies[0].MaxHP, hcSt.Enemies[0].MaxHP)
	}

	// Verify permadeath epitaph and Burnt Batch Mythic awards (27 total awards).
	_, err = store.RecordStats("Burnt Batch Test", func(ps *cartridge.PlayerStats) {
		ps.HardcoreDeepestFloor = 5
		ps.HardcoreBossesSlain = 1
	})
	if err != nil {
		t.Fatal(err)
	}
	views, _, err := store.GetAwards()
	if err != nil {
		t.Fatal(err)
	}
	if len(views) != 27 {
		t.Fatalf("expected 27 total awards, got %d", len(views))
	}
	foundIDDQD, foundMaster := false, false
	for _, v := range views {
		if v.ID == "iddqd-survivor" && v.Unlocked {
			foundIDDQD = true
		}
		if v.ID == "burnt-batch-master" && v.Unlocked {
			foundMaster = true
		}
	}
	if !foundIDDQD || !foundMaster {
		t.Fatalf("expected both Burnt Batch Mythic awards unlocked (iddqd=%v master=%v)", foundIDDQD, foundMaster)
	}
}
