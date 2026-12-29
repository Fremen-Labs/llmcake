package mud

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"llmcake/internal/cartridge"
)

func saveMudTestState(t *testing.T, sess cartridge.SessionState, st State) cartridge.SessionState {
	t.Helper()
	raw, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	sess.State = raw
	return sess
}

func TestLookIsFree(t *testing.T) {
	c, sess := startTestSession(t, cartridge.NewStore(t.TempDir()), "look-free", "Alice")
	st := decodeState(t, sess)
	rm := st.Rooms[st.RoomID]
	rm.Zombies = append(rm.Zombies, Zombie{ID: "look-zombie", Name: "Test Zombie", HP: 10, MaxHP: 10, ATK: 5})
	st.Rooms[st.RoomID] = rm
	sess = saveMudTestState(t, sess, st)
	before := decodeState(t, sess)
	turn := sess.Turn

	for _, cmd := range []string{"look", "l"} {
		sess, _ = stepCmd(t, c, sess, cmd)
	}
	after := decodeState(t, sess)
	if sess.Turn != turn {
		t.Fatalf("look advanced turn from %d to %d", turn, sess.Turn)
	}
	if after.HP != before.HP || after.RoomID != before.RoomID {
		t.Fatalf("look changed player: hp %d -> %d, room %s -> %s", before.HP, after.HP, before.RoomID, after.RoomID)
	}
	if !reflect.DeepEqual(before.Rooms[before.RoomID].Zombies, after.Rooms[after.RoomID].Zombies) {
		t.Fatal("look caused monster action")
	}
	sess, _ = stepCmd(t, c, sess, "sneak")
	if sess.Turn != turn+1 {
		t.Fatalf("sneak should advance turn, got %d from %d", sess.Turn, turn)
	}
}

func TestNewWeaponsAutoEquipOnlyWhenBetter(t *testing.T) {
	hammer := RoomItem{ID: "test-hammer", Name: "Layer Hammer", Kind: "weapon", AtkBonus: 9, Description: "Test weapon"}
	small := RoomItem{ID: "test-spatula", Name: "Small Spatula", Kind: "weapon", AtkBonus: 2, Description: "Test weapon"}

	for _, source := range []string{"take", "loot"} {
		t.Run(source, func(t *testing.T) {
			c, sess := startTestSession(t, cartridge.NewStore(t.TempDir()), "auto-"+source, "Alice")
			gain := func(cmd string, it RoomItem) string {
				st := decodeState(t, sess)
				rm := st.Rooms[st.RoomID]
				if cmd == "loot" {
					item := it
					rm.Corpses = []Corpse{{ID: "corpse", Name: "Test Corpse", Item: &item}}
					rm.Items = nil
				} else {
					rm.Items = []RoomItem{it}
				}
				st.Rooms[st.RoomID] = rm
				sess = saveMudTestState(t, sess, st)
				var ev []string
				sess, ev = stepCmd(t, c, sess, cmd)
				return strings.Join(ev, "\n")
			}
			out := gain(source, small)
			st := decodeState(t, sess)
			if st.Equipment["weapon"].ID != small.ID || !strings.Contains(out, "You grip the Small Spatula (+2 attack) instead of your rolling pin.") {
				t.Fatalf("first weapon not auto-equipped: %+v\n%s", st.Equipment["weapon"], out)
			}
			out = gain(source, hammer)
			st = decodeState(t, sess)
			if st.Equipment["weapon"].ID != hammer.ID || st.EquippedWep != hammer.Name || st.ATK != st.BaseATK+9 {
				t.Fatalf("better weapon not auto-equipped: atk %d base %d weapon %+v", st.ATK, st.BaseATK, st.Equipment["weapon"])
			}
			if !strings.Contains(out, "You grip the Layer Hammer (+9 attack) instead of your Small Spatula.") {
				t.Fatalf("missing equip message:\n%s", out)
			}
			gain(source, RoomItem{ID: "weaker", Name: "Weaker Whisk", Kind: "weapon", AtkBonus: 3})
			st = decodeState(t, sess)
			if st.Equipment["weapon"].ID != hammer.ID {
				t.Fatalf("weaker weapon replaced better one: %+v", st.Equipment["weapon"])
			}
			count := 0
			for _, it := range st.Inventory {
				if it.ID == small.ID {
					count++
				}
			}
			if count != 1 {
				t.Fatalf("previous weapon should return to backpack once, got %d", count)
			}
			// Manual equipping remains the player's choice.
			sess, _ = stepCmd(t, c, sess, "equip Weaker Whisk")
			sess, _ = stepCmd(t, c, sess, "look")
			if got := decodeState(t, sess).Equipment["weapon"].ID; got != "weaker" {
				t.Fatalf("manual equipment choice overridden: %s", got)
			}
		})
	}

	t.Run("craft", func(t *testing.T) {
		c, sess := startTestSession(t, cartridge.NewStore(t.TempDir()), "auto-craft", "Alice")
		var recipe CraftingRecipe
		for _, rc := range craftingRecipes() {
			if rc.ID == "crafted-cleaver" || rc.ResultItem.Kind == "weapon" {
				recipe = rc
				break
			}
		}
		if recipe.ID == "" {
			t.Fatal("no weapon recipe")
		}
		st := decodeState(t, sess)
		st.Herbs += recipe.Herbs + 100
		st.Materials += recipe.Materials + 100
		if st.Parts == nil {
			st.Parts = map[string]int{}
		}
		for k, v := range recipe.Parts {
			st.Parts[k] += v
		}
		sess = saveMudTestState(t, sess, st)
		sess, ev := stepCmd(t, c, sess, "craft "+recipe.ID)
		if got := decodeState(t, sess).Equipment["weapon"].ID; got != recipe.ResultItem.ID {
			t.Fatalf("crafted weapon %s not equipped, have %s:\n%s", recipe.ResultItem.ID, got, strings.Join(ev, "\n"))
		}
	})

	t.Run("scavenge", func(t *testing.T) {
		c, sess := startTestSession(t, cartridge.NewStore(t.TempDir()), "auto-scavenge", "Alice")
		found := false
		for i := 0; i < 200 && !found; i++ {
			st := decodeState(t, sess)
			rm := st.Rooms[st.RoomID]
			rm.Scavenged = 0
			st.Rooms[st.RoomID] = rm
			sess = saveMudTestState(t, sess, st)
			var ev []string
			sess, ev = stepCmd(t, c, sess, "scavenge")
			if strings.Contains(strings.Join(ev, "\n"), "You grip the") {
				found = true
			}
			if sess.Status != "active" {
				t.Fatalf("session ended while scavenging: %s", strings.Join(ev, "\n"))
			}
		}
		if !found {
			t.Fatal("scavenge never auto-equipped a weapon")
		}
	})
}
