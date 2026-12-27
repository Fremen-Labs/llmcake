package dungeon

import (
	"strings"
	"testing"

	"llmcake/internal/cartridge"
)

func TestBugSquashTartBonusAgainstSuccubusOfScopeCreep(t *testing.T) {
	rng1 := cartridge.NewRNG(42)
	rng2 := cartridge.NewRNG(42)

	base := State{
		Player:           Player{X: 5, Y: 5, HP: 50, MaxHP: 50, ATK: 10, DEF: 4, WeaponName: "Fork"},
		Enemies:          []Enemy{{ID: "e1", Name: "Succubus of Scope Creep", X: 6, Y: 5, HP: 200, MaxHP: 200, ATK: 5, DEF: 2, Quip: "hisses"}},
		HasBugSquashTart: false,
	}
	boosted := State{
		Player:           Player{X: 5, Y: 5, HP: 50, MaxHP: 50, ATK: 10, DEF: 4, WeaponName: "Fork"},
		Enemies:          []Enemy{{ID: "e1", Name: "Succubus of Scope Creep", X: 6, Y: 5, HP: 200, MaxHP: 200, ATK: 5, DEF: 2, Quip: "hisses"}},
		HasBugSquashTart: true,
	}

	var score1, score2 int
	var d1, d2 stepDeltas
	ev1, _ := playerAttack(&base, 0, rng1, &score1, &d1)
	ev2, _ := playerAttack(&boosted, 0, rng2, &score2, &d2)

	dmgBase := 200 - base.Enemies[0].HP
	dmgBoosted := 200 - boosted.Enemies[0].HP
	if dmgBoosted <= dmgBase {
		t.Fatalf("expected Bug-Squash Tart to increase damage vs Succubus of Scope Creep: base=%d boosted=%d (ev1=%v ev2=%v)", dmgBase, dmgBoosted, ev1, ev2)
	}
	if !strings.Contains(strings.Join(ev2, " "), "BUG-SQUASH TART BONUS (+35%") {
		t.Fatalf("expected combat log to mention +35%% Bug-Squash Tart bonus, got %v", ev2)
	}
}
