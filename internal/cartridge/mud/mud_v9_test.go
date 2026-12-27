package mud

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"llmcake/internal/cartridge"
)

func startTestSession(t *testing.T, store *cartridge.Store, id, name string) (*Cartridge, cartridge.SessionState) {
	t.Helper()
	c := New(store)
	av := cartridge.NewBuiltinAvatarProvider().DefaultAvatar()
	sess, err := c.Start(context.Background(), cartridge.StartOptions{
		SessionID:    id,
		PlayerName:   name,
		Avatar:       av,
		SeedOverride: 198901,
		HasSeed:      true,
	})
	if err != nil {
		t.Fatalf("start session %s: %v", id, err)
	}
	return c, sess
}

func stepCmd(t *testing.T, c *Cartridge, sess cartridge.SessionState, cmd string) (cartridge.SessionState, []string) {
	t.Helper()
	resp, err := c.Step(context.Background(), sess, cartridge.ActionRequest{Command: cmd})
	if err != nil {
		t.Fatalf("cmd %q failed: %v", cmd, err)
	}
	return resp.Session, resp.Events
}

func decodeState(t *testing.T, sess cartridge.SessionState) State {
	t.Helper()
	var st State
	if err := json.Unmarshal(sess.State, &st); err != nil {
		t.Fatalf("decode state: %v", err)
	}
	return st
}

func TestTier1TickClockHazardsAndSocial(t *testing.T) {
	store := cartridge.NewStore(t.TempDir())
	c, s1 := startTestSession(t, store, "t1-p1", "Alice")
	_, s2 := startTestSession(t, store, "t1-p2", "Bob")

	// Alice says something in bakery; Bob looks and should see Alice present + chat
	s1, _ = stepCmd(t, c, s1, "say Watch the ovens!")
	s2, ev := stepCmd(t, c, s2, "look")
	joined := strings.Join(ev, "\n")
	if !strings.Contains(joined, "Alice") || !strings.Contains(joined, "Watch the ovens!") {
		t.Fatalf("expected presence & say chat in look output, got:\n%s", joined)
	}

	// Silent ticks advance clock without echoing "> tick" or incrementing turn
	turnBefore := s1.Turn
	for i := 0; i < 4; i++ {
		s1, ev = stepCmd(t, c, s1, "tick")
		for _, line := range ev {
			if strings.HasPrefix(line, "> tick") {
				t.Fatalf("tick should be silent, got %q", line)
			}
		}
	}
	if s1.Turn != turnBefore {
		t.Fatalf("tick should not increment player turn: before=%d after=%d", turnBefore, s1.Turn)
	}
	st := decodeState(t, s1)
	if st.TimeOfDay != "Night" {
		t.Fatalf("expected Dusk -> Night after 4 ticks, got %s", st.TimeOfDay)
	}
}

func TestTier1And2FiveSlotEquipmentNoStackingAndLegacyMigration(t *testing.T) {
	store := cartridge.NewStore(t.TempDir())
	c, sess := startTestSession(t, store, "eq-1", "GearTester")

	// Pick up baker-relic (+4 ATK) and equip it; verify ATK = BaseATK(7) + 4 = 11
	sess, _ = stepCmd(t, c, sess, "take")
	sess, _ = stepCmd(t, c, sess, "equip")
	st := decodeState(t, sess)
	if st.ATK != 11 {
		t.Fatalf("expected ATK 11 after equipping +4 weapon, got %d", st.ATK)
	}

	// Inject a second weapon (+6 ATK) and equip it; verify slot REPLACES (+6 -> 13), NOT stacks (11+6=17)
	st.Inventory = append(st.Inventory,
		RoomItem{ID: "w2", Name: "Test Cleaver", Kind: "weapon", Rarity: "magic", AtkBonus: 6, Description: "Test weapon"},
		RoomItem{ID: "h1", Name: "Test Visor", Kind: "head", Rarity: "magic", DefBonus: 2, Description: "Test head"},
		RoomItem{ID: "g1", Name: "Test Gloves", Kind: "hands", Rarity: "magic", AtkBonus: 2, DefBonus: 1, Description: "Test hands"},
		RoomItem{ID: "t1", Name: "Test Charm", Kind: "trinket", Rarity: "magic", AtkBonus: 1, CritBonus: 10, Description: "Test trinket"},
	)
	raw, _ := json.Marshal(st)
	sess.State = raw

	sess, _ = stepCmd(t, c, sess, "equip Test Cleaver")
	sess, _ = stepCmd(t, c, sess, "equip Test Visor")
	sess, _ = stepCmd(t, c, sess, "equip Test Gloves")
	sess, _ = stepCmd(t, c, sess, "equip Test Charm")
	sess, ev := stepCmd(t, c, sess, "eq")

	st = decodeState(t, sess)
	// BaseATK(7) + weapon(6) + hands(2) + trinket(1) = 16
	if st.ATK != 16 {
		t.Fatalf("expected ATK 16 (no stacking), got %d", st.ATK)
	}
	// BaseDEF(2) + head(2) + hands(1) = 5
	if st.DEF != 5 {
		t.Fatalf("expected DEF 5, got %d", st.DEF)
	}
	eqOut := strings.Join(ev, "\n")
	for _, slot := range []string{"WIELDED", "TORSO", "HEAD", "HANDS", "TRINKET"} {
		if !strings.Contains(eqOut, slot) {
			t.Fatalf("expected %s in eq table:\n%s", slot, eqOut)
		}
	}

	// Legacy save migration (no Equipment map, no BaseATK/BaseDEF/Day/TimeOfDay)
	st.Equipment = nil
	st.BaseATK = 0
	st.BaseDEF = 0
	st.Day = 0
	st.TimeOfDay = ""
	rawLegacy, _ := json.Marshal(st)
	sess.State = rawLegacy
	sess, _ = stepCmd(t, c, sess, "status")
	migrated := decodeState(t, sess)
	if len(migrated.Equipment) < 2 || migrated.Day != 1 || migrated.TimeOfDay == "" {
		t.Fatalf("legacy state migration failed: %+v", migrated)
	}
}

func TestTier1CombatGuardConsiderAndCorpseLoot(t *testing.T) {
	store := cartridge.NewStore(t.TempDir())
	c, sess := startTestSession(t, store, "cbt-1", "Fighter")

	sess, _ = stepCmd(t, c, sess, "east") // hardware has Frosting-Fanged Clerk
	sess, ev := stepCmd(t, c, sess, "consider")
	if !strings.Contains(strings.Join(ev, "\n"), "[CONSIDER]") {
		t.Fatalf("expected [CONSIDER] output, got %v", ev)
	}
	sess, ev = stepCmd(t, c, sess, "guard")
	if !strings.Contains(strings.Join(ev, "\n"), "guard stance") {
		t.Fatalf("expected guard stance output, got %v", ev)
	}

	// Fight until corpse drops
	looted := false
	for i := 0; i < 8; i++ {
		sess, ev = stepCmd(t, c, sess, "attack")
		st := decodeState(t, sess)
		if len(st.Rooms["hardware"].Zombies) == 0 {
			if len(st.Rooms["hardware"].Corpses) == 0 {
				t.Fatalf("expected lootable corpse after killing zombie")
			}
			sess, ev = stepCmd(t, c, sess, "loot")
			if !strings.Contains(strings.Join(ev, "\n"), "LOOT") {
				t.Fatalf("expected LOOT output, got %v", ev)
			}
			looted = true
			break
		}
	}
	if !looted {
		t.Fatalf("failed to defeat hardware zombie and loot corpse in 8 swings")
	}
}

func TestTier2MultiRoundSiegeQuestsAndPerks(t *testing.T) {
	store := cartridge.NewStore(t.TempDir())
	c, sess := startTestSession(t, store, "t2-1", "Architect")

	// Claim bakery as safehouse & trigger multi-round siege via defend
	sess, _ = stepCmd(t, c, sess, "claim")
	sess, ev := stepCmd(t, c, sess, "defend")
	if !strings.Contains(strings.Join(ev, "\n"), "[SIEGE") {
		t.Fatalf("expected multi-round [SIEGE] output, got %v", ev)
	}
	// Resolve remaining siege waves
	cleared := false
	for i := 0; i < 10; i++ {
		st := decodeState(t, sess)
		if st.ActiveSiege == nil || !st.ActiveSiege.Active {
			cleared = true
			break
		}
		sess, _ = stepCmd(t, c, sess, "defend")
	}
	if !cleared {
		t.Fatalf("expected multi-round siege to resolve cleanly")
	}

	// Multi-step quest with Dr. Meringue in clinic
	sess, _ = stepCmd(t, c, sess, "north")
	sess, ev = stepCmd(t, c, sess, "talk")
	if !strings.Contains(strings.Join(ev, "\n"), "The Ginger Triage") {
		t.Fatalf("expected Dr. Meringue quest offer, got %v", ev)
	}
	sess, ev = stepCmd(t, c, sess, "quests")
	if !strings.Contains(strings.Join(ev, "\n"), "The Ginger Triage") {
		t.Fatalf("expected active quest in quests list, got %v", ev)
	}
	// Give player 3 herbs and turn in quest
	st := decodeState(t, sess)
	st.Herbs = 4
	st.PerkPoints = 1
	raw, _ := json.Marshal(st)
	sess.State = raw
	sess, ev = stepCmd(t, c, sess, "talk")
	if !strings.Contains(strings.Join(ev, "\n"), "COMPLETED: The Ginger Triage") {
		t.Fatalf("expected quest completion, got %v", ev)
	}
	// Claim a perk
	sess, ev = stepCmd(t, c, sess, "perk heavy-hitter")
	if !strings.Contains(strings.Join(ev, "\n"), "PERK UNLOCKED") {
		t.Fatalf("expected perk unlock, got %v", ev)
	}
}

func TestTier3LockedDoorsHiddenRoomsCraftingAndParser(t *testing.T) {
	store := cartridge.NewStore(t.TempDir())
	c, sess := startTestSession(t, store, "t3-1", "Explorer")

	// Typo suggestion via Levenshtein
	sess, ev := stepCmd(t, c, sess, "scaveng")
	if !strings.Contains(strings.Join(ev, "\n"), "Did you mean 'scavenge'") {
		t.Fatalf("expected Levenshtein suggestion, got %v", ev)
	}

	// Skip tutorial
	sess, ev = stepCmd(t, c, sess, "skip tutorial")
	if !strings.Contains(strings.Join(ev, "\n"), "Tutorial skipped") {
		t.Fatalf("expected tutorial skip confirmation, got %v", ev)
	}

	// Hidden room #1: Secret Sourdough Vault via search in bakery
	sess, ev = stepCmd(t, c, sess, "search")
	if !strings.Contains(strings.Join(ev, "\n"), "Secret Sourdough Vault") {
		t.Fatalf("expected hidden vault discovery, got %v", ev)
	}
	sess, _ = stepCmd(t, c, sess, "south")
	st := decodeState(t, sess)
	if st.RoomID != "secret_vault" || !VerifyGraphConnectivity(st.Rooms) {
		t.Fatalf("expected to enter secret_vault with connected graph, room=%s", st.RoomID)
	}

	// Hidden room #2: Sub-Basement Rat-Poison Lab via search in subway
	sess, _ = stepCmd(t, c, sess, "north")
	sess, _ = stepCmd(t, c, sess, "down")
	sess, ev = stepCmd(t, c, sess, "search")
	if !strings.Contains(strings.Join(ev, "\n"), "Sub-Basement Rat-Poison Lab") {
		t.Fatalf("expected hidden lab discovery, got %v", ev)
	}
	sess, _ = stepCmd(t, c, sess, "south")
	if decodeState(t, sess).RoomID != "secret_lab" {
		t.Fatalf("expected to enter secret_lab")
	}

	// Multi-part crafting: craft headlamp & keycard, then unlock clinic -> north
	sess, _ = stepCmd(t, c, sess, "north")
	sess, _ = stepCmd(t, c, sess, "up")
	sess, _ = stepCmd(t, c, sess, "north") // clinic
	// Attempt locked exit north -> should be blocked
	sess, ev = stepCmd(t, c, sess, "north")
	if !strings.Contains(strings.Join(ev, "\n"), "locked") {
		t.Fatalf("expected clinic north exit to be locked, got %v", ev)
	}
	// Craft bypass keycard & unlock
	st = decodeState(t, sess)
	st.Parts["wiring"] = 3
	st.Parts["scrap"] = 3
	raw, _ := json.Marshal(st)
	sess.State = raw
	sess, ev = stepCmd(t, c, sess, "craft keycard")
	if !strings.Contains(strings.Join(ev, "\n"), "Bypass Keycard") {
		t.Fatalf("expected crafted Bypass Keycard, got %v", ev)
	}
	sess, ev = stepCmd(t, c, sess, "unlock north")
	if !strings.Contains(strings.Join(ev, "\n"), "UNLOCKED") {
		t.Fatalf("expected unlock confirmation, got %v", ev)
	}
	sess, _ = stepCmd(t, c, sess, "north")
	if decodeState(t, sess).RoomID != "tower" {
		t.Fatalf("expected to reach tower after unlocking clinic north")
	}
}

func TestPresenceFiltersStaleAndDeduplicatesByName(t *testing.T) {
	store := cartridge.NewStore(t.TempDir())
	c, viewer := startTestSession(t, store, "pres-viewer", "Bimble")
	now := time.Now().UnixMilli()
	stale := now - presenceFreshMs - 60_000

	_, err := store.UpdateMUDWorld(func(w *cartridge.MUDWorldState) {
		if w.Presence == nil {
			w.Presence = map[string]cartridge.MUDPresence{}
		}
		add := func(id, player, avatar, room string, ts int64) {
			w.Presence[id] = cartridge.MUDPresence{SessionID: id, PlayerName: player, AvatarName: avatar, RoomID: room, SeenUnixMs: ts}
		}
		// Older sessions of the viewer must not show the viewer to themselves.
		for i := 0; i < 4; i++ {
			add(fmt.Sprintf("pres-viewer-old-%d", i), "Bimble", "Sir Crumbalot", "bakery", now-int64(i)*1000)
		}
		// Many sessions of the same other player collapse to one entry.
		for i := 0; i < 10; i++ {
			add(fmt.Sprintf("pres-alice-%d", i), "Alice", "Glaze Gandalf", "bakery", now-int64(i)*1000)
		}
		add("pres-bob", "Bob", "Nibble Shadow", "bakery", now-1000)
		// Stale entries (older than 15 minutes) are hidden.
		add("pres-carol-stale", "Carol", "Sir Crumbalot", "bakery", stale)
		// Fresh players in other rooms are not listed here.
		add("pres-dave-elsewhere", "Dave", "Sir Crumbalot", "subway", now)
	})
	if err != nil {
		t.Fatalf("seed presence: %v", err)
	}

	_, ev := stepCmd(t, c, viewer, "look")
	joined := strings.Join(ev, "\n")
	var present string
	for _, line := range ev {
		if strings.Contains(line, "[PRESENT] Also here:") {
			present = line
		}
	}
	if present == "" {
		t.Fatalf("expected a [PRESENT] line, got:\n%s", joined)
	}
	if got := strings.Count(present, "Alice (Glaze Gandalf)"); got != 1 {
		t.Fatalf("expected Alice listed once, got %d in %q", got, present)
	}
	if strings.Count(present, "Bob (Nibble Shadow)") != 1 {
		t.Fatalf("expected Bob listed once, got %q", present)
	}
	if strings.Contains(present, "Bimble") {
		t.Fatalf("viewer should not be listed among others present, got %q", present)
	}
	if strings.Contains(present, "Carol") {
		t.Fatalf("stale presence should be filtered, got %q", present)
	}
	if strings.Contains(present, "Dave") {
		t.Fatalf("players in other rooms should not be listed, got %q", present)
	}

	// Helper-level check: exactly the two fresh, distinct other players remain.
	world, err := store.ReadMUDWorld()
	if err != nil {
		t.Fatalf("read world: %v", err)
	}
	others := othersPresent(world, "bakery", "pres-viewer", time.Now().UnixMilli())
	if len(others) != 2 || others[0] != "Alice (Glaze Gandalf)" || others[1] != "Bob (Nibble Shadow)" {
		t.Fatalf("unexpected othersPresent result: %v", others)
	}
}
