package cartridge_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"llmcake/internal/cartridge"
	"llmcake/internal/cartridge/dungeon"
	"llmcake/internal/cartridge/mud"
	"llmcake/internal/ledger"
)

func sampleClaims() []ledger.Record {
	return []ledger.Record{
		{V: 1, ID: "c1", Seq: 1, CakeID: "black-forest", CakeName: "Black Forest Cake"},
		{V: 1, ID: "c2", Seq: 2, CakeID: "devils-food", CakeName: "Devil's Food Cake"},
		{V: 1, ID: "c3", Seq: 3, CakeID: "pound-cake", CakeName: "Pound Cake"},
		{V: 1, ID: "c4", Seq: 4, CakeID: "tiramisu", CakeName: "Tiramisu"},
		{V: 1, ID: "c5", Seq: 5, CakeID: "basque-cheesecake", CakeName: "Basque Cheesecake"},
	}
}

func TestRegistryAndHiddenFiltering(t *testing.T) {
	store := cartridge.NewStore(t.TempDir())
	reg := cartridge.NewRegistry(store, nil)
	reg.Register(dungeon.New())
	reg.Register(mud.New(store))

	visible := reg.List(false)
	if len(visible) != 1 || visible[0].ID != dungeon.CartridgeID {
		t.Fatalf("expected only dungeon-crawler visible, got %+v", visible)
	}
	all := reg.List(true)
	if len(all) != 2 {
		t.Fatalf("expected 2 cartridges with includeHidden=true, got %d", len(all))
	}
}

func TestAttributionDeterministicAndEmptyFallback(t *testing.T) {
	seed0, empty := cartridge.BuildAttribution(nil, nil, 0, false)
	if seed0 == 0 || len(empty) == 0 || !strings.Contains(empty[0].Title, "Crumbless Void") {
		t.Fatalf("unexpected empty attribution: seed=%d items=%+v", seed0, empty)
	}

	s1, a1 := cartridge.BuildAttribution(sampleClaims(), nil, 0, false)
	s2, a2 := cartridge.BuildAttribution(sampleClaims(), nil, 0, false)
	if s1 != s2 {
		t.Fatalf("expected deterministic seed, got %d vs %d", s1, s2)
	}
	if len(a1) != 5 || len(a2) != 5 {
		t.Fatalf("expected 5 attributed cake roles, got %d", len(a1))
	}
	if a1[0].Title != a2[0].Title {
		t.Fatalf("expected deterministic attribution title, got %q vs %q", a1[0].Title, a2[0].Title)
	}
}

func TestAvatarNormalizeAndRenderASCII(t *testing.T) {
	prov := cartridge.NewBuiltinAvatarProvider()
	if len(prov.Presets()) < 3 {
		t.Fatalf("expected at least 3 built-in avatar presets")
	}

	custom := &cartridge.AvatarSpec{
		Version:   1,
		ID:        "custom-bot",
		Name:      "BimbleBot",
		Title:     "Master of Slices",
		Headgear:  "Pixel Crown",
		Accessory: "Cake Sword",
		Palette:   map[string]string{"X": "#111111", "O": "#ffffff"},
		Grid: []string{
			".XX.",
			"XOOX",
			"XOOX",
			".XX.",
		},
	}
	norm := cartridge.NormalizeAvatar(custom, prov)
	ascii := cartridge.RenderASCII(norm)
	joined := strings.Join(ascii, "\n")
	if !strings.Contains(joined, "BIMBLEBOT") {
		t.Fatalf("expected avatar name in ASCII banner, got:\n%s", joined)
	}
	if !strings.Contains(joined, "Pixel Crown") {
		t.Fatalf("expected headgear in ASCII banner, got:\n%s", joined)
	}
	if len(ascii) < 8 {
		t.Fatalf("expected framed ASCII output, got %d lines", len(ascii))
	}
}

func TestDungeonCrawlerPlayLoop(t *testing.T) {
	c := dungeon.New()
	prov := cartridge.NewBuiltinAvatarProvider()
	sess, err := c.Start(context.Background(), cartridge.StartOptions{
		SessionID:  "sess-1",
		PlayerName: "Bimble",
		Avatar:     prov.DefaultAvatar(),
		Claims:     sampleClaims(),
	})
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	if sess.Status != "active" || len(sess.AttributedCakes) != 5 {
		t.Fatalf("unexpected initial session: status=%s cakes=%d", sess.Status, len(sess.AttributedCakes))
	}

	var st dungeon.State
	if err := json.Unmarshal(sess.State, &st); err != nil {
		t.Fatalf("decode dungeon state: %v", err)
	}
	if len(st.Grid) != dungeon.GridHeight || len(st.Enemies) == 0 {
		t.Fatalf("expected 15-row grid with enemies, got rows=%d enemies=%d", len(st.Grid), len(st.Enemies))
	}

	// Execute a sequence of valid turns (move, attack, wait, use_item).
	actions := []cartridge.ActionRequest{
		{Type: "move", Dir: "e"},
		{Type: "move", Dir: "s"},
		{Type: "attack"},
		{Type: "wait"},
		{Type: "use_item"},
	}
	for _, act := range actions {
		resp, err := c.Step(context.Background(), sess, act)
		if err != nil {
			t.Fatalf("Step %+v failed: %v", act, err)
		}
		sess = resp.Session
	}
	if sess.Turn != len(actions) {
		t.Fatalf("expected turn %d, got %d", len(actions), sess.Turn)
	}
}

func TestHiddenMUDSharedWorldAndCommands(t *testing.T) {
	store := cartridge.NewStore(t.TempDir())
	c := mud.New(store)
	prov := cartridge.NewBuiltinAvatarProvider()

	s1, err := c.Start(context.Background(), cartridge.StartOptions{
		SessionID:  "mud-bot-1",
		PlayerName: "BotAlpha",
		Avatar:     prov.DefaultAvatar(),
		Claims:     sampleClaims(),
	})
	if err != nil {
		t.Fatalf("Start s1 failed: %v", err)
	}
	if len(s1.AvatarASCII) == 0 {
		t.Fatalf("expected ASCII avatar on MUD session start")
	}

	// Leave graffiti, pick up cake relic, equip it, move north, fight, check who/cakes/avatar.
	cmds := []string{
		"graffiti Bimble was here 1989",
		"take",
		"equip",
		"north",
		"attack",
		"avatar",
		"cakes",
		"who",
		"status",
		"help",
	}
	for _, cmd := range cmds {
		resp, err := c.Step(context.Background(), s1, cartridge.ActionRequest{Command: cmd})
		if err != nil {
			t.Fatalf("MUD cmd %q failed: %v", cmd, err)
		}
		s1 = resp.Session
	}

	// Second player enters foyer and should see BotAlpha's graffiti!
	s2, err := c.Start(context.Background(), cartridge.StartOptions{
		SessionID:  "mud-bot-2",
		PlayerName: "BotBeta",
		Avatar:     prov.Presets()[1],
		Claims:     sampleClaims(),
	})
	if err != nil {
		t.Fatalf("Start s2 failed: %v", err)
	}
	joined := strings.Join(s2.Log, "\n")
	if !strings.Contains(joined, "Bimble was here 1989") {
		t.Fatalf("expected shared room graffiti in s2 foyer log, got:\n%s", joined)
	}
}

func TestDungeonExpansionsScaleGridAndHorde(t *testing.T) {
	c := dungeon.New()
	prov := cartridge.NewBuiltinAvatarProvider()
	sess, err := c.Start(context.Background(), cartridge.StartOptions{
		SessionID:  "exp-1",
		PlayerName: "Bimble",
		Avatar:     prov.DefaultAvatar(),
		Claims:     sampleClaims(),
		Expansions: cartridge.DungeonExpansions{CryptSize: 2, BakeryHorde: 3, GildedPantry: 2},
	})
	if err != nil {
		t.Fatalf("Start with expansions failed: %v", err)
	}
	var st dungeon.State
	if err := json.Unmarshal(sess.State, &st); err != nil {
		t.Fatalf("decode state: %v", err)
	}
	if st.Width != 29 || st.Height != 19 {
		t.Fatalf("expected 29x19 grid for CryptSize=2, got %dx%d", st.Width, st.Height)
	}
	if st.ScoreMultiplier < 1.39 {
		t.Fatalf("expected 1.4x score multiplier for GildedPantry=2, got %v", st.ScoreMultiplier)
	}
	if len(cartridge.LoreChronicle()) != 5 {
		t.Fatalf("expected 5 lore chapters, got %d", len(cartridge.LoreChronicle()))
	}
}
