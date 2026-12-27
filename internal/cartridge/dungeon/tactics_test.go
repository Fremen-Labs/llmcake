package dungeon

import (
	"context"
	"encoding/json"
	"testing"

	"llmcake/internal/cartridge"
	"llmcake/internal/jsonx"
)

func TestLOSVisibilityAndTorchOil(t *testing.T) {
	grid := []string{
		"#######",
		"#..#..#",
		"#..#..#",
		"#.....#",
		"#######",
	}
	if hasLineOfSight(grid, 1, 1, 5, 1) {
		t.Fatalf("expected wall at (3,1) to block line of sight from (1,1) to (5,1)")
	}
	if !hasLineOfSight(grid, 1, 3, 5, 3) {
		t.Fatalf("expected clear corridor from (1,3) to (5,3) to have line of sight")
	}
	st := State{
		Width: 7, Height: 5, Grid: grid,
		Player: Player{X: 1, Y: 1, HP: 30, MaxHP: 30, Inventory: []Item{{ID: "oil-1", Name: "Torch Oil", Kind: "consumable", SubKind: "torch_oil", Power: 10}}},
	}
	computeVisibility(&st)
	if st.Visible[1][5] != '0' {
		t.Fatalf("expected tile behind wall to be hidden in Visible")
	}
	baseR := st.TorchRadius
	rng := cartridge.NewRNG(42)
	score := 0
	deltas := stepDeltas{}
	_, _ = useTacticalItem(&st, "oil-1", rng, &score, &deltas)
	if st.TorchRadius <= baseR {
		t.Fatalf("expected torch_oil to increase TorchRadius (was %d, now %d)", baseR, st.TorchRadius)
	}
}

func TestSecretWallsLockedDoorsAndMerchant(t *testing.T) {
	st := State{
		Floor: 2, Width: 7, Height: 5, ScoreMultiplier: 1.0,
		Grid: []string{
			"#######",
			"#.X.D.#",
			"#..M..#",
			"#.....#",
			"#######",
		},
		Player: Player{X: 1, Y: 1, HP: 30, MaxHP: 30, Crumbs: 100, Keys: 0},
	}
	computeVisibility(&st)
	score := 0
	ev, fx := searchSecrets(&st, &score)
	if len(ev) == 0 || st.Grid[1][2] != '.' || st.SecretsFound != 1 {
		t.Fatalf("expected adjacent secret wall X to crack open, grid=%q secrets=%d fx=%v", st.Grid[1], st.SecretsFound, fx)
	}

	// Locked door without key should fail
	_, _ = unlockDoor(&st, 4, 1, &score)
	if st.Grid[1][4] != 'D' {
		t.Fatalf("expected door D to stay locked without key")
	}
	st.Player.Keys = 1
	_, _ = unlockDoor(&st, 4, 1, &score)
	if st.Grid[1][4] != '.' || st.Player.Keys != 0 {
		t.Fatalf("expected door D to unlock and consume key")
	}

	// Merchant stock & buy
	st.MerchantX, st.MerchantY = 3, 2
	st.Player.X, st.Player.Y = 3, 2
	rng := cartridge.NewRNG(99)
	st.MerchantStock = generateMerchantStock(&st, nil, rng)
	if len(st.MerchantStock) != 4 {
		t.Fatalf("expected 4 merchant offers, got %d", len(st.MerchantStock))
	}
	deltas := stepDeltas{}
	_, _ = buyMerchantOffer(&st, "offer-key", &score, &deltas)
	if st.Player.Keys != 1 || !st.MerchantStock[2].Sold {
		t.Fatalf("expected merchant key purchase to grant 1 key and mark sold")
	}
}

func TestTacticalConsumablesAndEnemyTelegraph(t *testing.T) {
	st := State{
		Floor: 3, Width: 9, Height: 5, ScoreMultiplier: 1.0, Difficulty: DifficultyStandard,
		Grid: []string{
			"#########",
			"#.......#",
			"#.......#",
			"#.......#",
			"#########",
		},
		Player: Player{
			X: 2, Y: 2, HP: 40, MaxHP: 40, ATK: 12, DEF: 4,
			Inventory: []Item{
				{ID: "bolt-1", Name: "Frosting Bolt Scroll", Kind: "consumable", SubKind: "frost_bolt", Power: 14},
				{ID: "shield-1", Name: "Sugar Shield", Kind: "consumable", SubKind: "shield", Power: 4},
			},
		},
		Enemies: []Enemy{
			{ID: "e-1", Name: "Fondant Golem", Kind: "sweet", X: 5, Y: 2, HP: 40, MaxHP: 40, ATK: 10, DEF: 2, Behavior: "charger"},
		},
	}
	computeVisibility(&st)
	rng := cartridge.NewRNG(7)
	score := 0
	deltas := stepDeltas{}

	// Use Frosting Bolt by slot "1"
	_, fx := useTacticalItem(&st, "1", rng, &score, &deltas)
	if st.Enemies[0].HP >= 40 || !hasStatus(st.Enemies[0].Statuses, "chill") {
		t.Fatalf("expected frost_bolt to damage and chill enemy, hp=%d statuses=%+v fx=%v", st.Enemies[0].HP, st.Enemies[0].Statuses, fx)
	}
	// Use Sugar Shield by slot "1" (remaining item shifted to index 0)
	_, _ = useTacticalItem(&st, "1", rng, &score, &deltas)
	if !hasStatus(st.Player.Statuses, "shield") {
		t.Fatalf("expected player to gain shield status")
	}

	// Verify telegraph resolution: standing on telegraphed tile hurts, stepping off dodges
	st.Telegraphs = []Telegraph{{EnemyID: "e-1", EnemyName: "Fondant Golem", Kind: "charger", Tiles: []TilePos{{X: 2, Y: 2}}, Damage: 12}}
	hpBefore := st.Player.HP
	_, _ = stepEnemiesTactical(&st, rng, &score, &deltas)
	if st.Player.HP >= hpBefore {
		t.Fatalf("expected standing on telegraphed tile to deal damage")
	}
}

func TestFloor10VictoryAndEndlessAndLegacyMigration(t *testing.T) {
	c := New()
	av := cartridge.NewBuiltinAvatarProvider().DefaultAvatar()
	sess, err := c.Start(context.Background(), cartridge.StartOptions{
		SessionID: "vic-1", PlayerName: "Tester", Avatar: av, SeedOverride: 1337, HasSeed: true,
	})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	var st State
	if err := json.Unmarshal(sess.State, &st); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	// Simulate legacy save missing Visible and TorchRadius
	st.Visible = nil
	st.TorchRadius = 0
	st.GoldenCakeClaimed = true
	st.VictoryReady = true
	raw, err := jsonx.Encode(st)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	sess.State = raw

	// First test continue_endless
	resp, err := c.Step(context.Background(), sess, cartridge.ActionRequest{Type: "continue_endless"})
	if err != nil {
		t.Fatalf("continue_endless: %v", err)
	}
	var stAfter State
	if err := json.Unmarshal(resp.Session.State, &stAfter); err != nil {
		t.Fatalf("unmarshal after: %v", err)
	}
	if !stAfter.EndlessMode || len(stAfter.Visible) != stAfter.Height || stAfter.TorchRadius <= 0 {
		t.Fatalf("expected EndlessMode=true and legacy visibility migrated")
	}

	// Now test ascend victory
	respV, err := c.Step(context.Background(), resp.Session, cartridge.ActionRequest{Type: "ascend"})
	if err != nil {
		t.Fatalf("ascend: %v", err)
	}
	if respV.Session.Status != "victory" || respV.MusicTrack != "sweet_victory" {
		t.Fatalf("expected status=victory and music_track=sweet_victory, got status=%q track=%q", respV.Session.Status, respV.MusicTrack)
	}
}
