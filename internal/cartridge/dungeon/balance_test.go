package dungeon

import (
	"encoding/json"
	"fmt"
	"math"
	"testing"

	"llmcake/internal/cartridge"
)

// projectedPlayer models a well-geared player at a given floor: legendary gear
// appropriate to the depth (slot-replaced, never stacked), level-ups, and
// bounded Relic Forge tempering.
type projectedPlayer struct {
	level, atk, def, maxHP int
}

func projectPlayer(floor int) projectedPlayer {
	level := 1 + int(float64(floor-1)*0.4)
	weapon := 7
	armor := 2
	if floor >= 3 {
		weapon = max(weapon, 11+floor*2) // legendary weapon
		armor = max(armor, 6+floor)      // legendary armor
	} else {
		weapon = max(weapon, 7+floor)
		armor = max(armor, 3+floor/2)
	}
	forgeATK, forgeDEF := 0, 0
	for i := 0; i < floor/3; i++ {
		a, d := forgeBonus(i)
		forgeATK += a
		forgeDEF += d
	}
	return projectedPlayer{
		level: level,
		atk:   weapon + 2*(level-1) + forgeATK + min(temperCap, floor/12),
		def:   armor + level/2 + forgeDEF,
		maxHP: 38 + 6*(level-1),
	}
}

func medianTemplate() enemyTemplate { return enemyTemplate{name: "median", hp: 17, atk: 6, def: 2} }
func weakestTemplate() enemyTemplate {
	return enemyTemplate{name: "Sprinkle Swarm", hp: 9, atk: 5, def: 0}
}

// legacy stats reproduce the pre-v8 formulas for the before/after comparison.
func legacyEnemy(floor int) (hp, atk int) {
	scale := floor - 1
	return 17 + scale*4, 6 + scale
}

func legacyPlayer() map[int][2]int {
	// Observed / reconstructed pre-v8 player ATK/DEF (Floor 49 observed: 250/96).
	return map[int][2]int{1: {7, 2}, 5: {24, 8}, 10: {48, 17}, 25: {120, 46}, 49: {250, 96}, 50: {255, 98}}
}

func TestCombatBalance50Floors(t *testing.T) {
	diffs := []string{DifficultyCasual, DifficultyStandard, DifficultyNightmare, DifficultyBurnt}
	floors := []int{1, 5, 10, 20, 25, 35, 49, 50}
	type row struct {
		pATK, pDEF, eHP, eATK, hits, maxHits, eHit, haz int
	}
	table := map[string]map[int]row{}
	legacy := legacyPlayer()

	t.Logf("%-11s %5s | %4s %4s | %5s %5s | %4s | %5s | %4s || BEFORE eHP/eATK pATK/pDEF hits eHit", "difficulty", "floor", "pATK", "pDEF", "eHP", "eATK", "hits", "eHit", "haz")
	for _, d := range diffs {
		table[d] = map[int]row{}
		for _, fl := range floors {
			p := projectPlayer(fl)
			eHP, eATK, eDEF := scaledEnemyStats(medianTemplate(), fl, d, false)
			roll := 1
			dmg := p.atk + roll - eDEF
			if eDEF > 0 {
				dmg = max(dmg, (p.atk+roll)*65/100)
			}
			maxDmg := p.atk + 3 + 4 - eDEF
			if eDEF > 0 {
				maxDmg = max(maxDmg, (p.atk+3)*65/100)
			}
			hits := int(math.Ceil(float64(eHP) / float64(max(1, dmg))))
			maxHits := int(math.Ceil(float64(eHP) / float64(max(1, maxDmg))))
			eHit := incomingDamage(eATK, p.def, fl, false, 1)
			haz := hazardDamage("vent", p.maxHP, 3, d)
			table[d][fl] = row{p.atk, p.def, eHP, eATK, hits, maxHits, eHit, haz}
			lhp, latk := legacyEnemy(fl)
			lp := legacy[fl]
			before := ""
			if lp[0] > 0 {
				ldmg := max(1, lp[0]+roll-2-fl/2)
				lhit := max(1, latk+1-lp[1])
				before = fmt.Sprintf("|| %d/%d %d/%d %.0f %d", lhp, latk, lp[0], lp[1], math.Ceil(float64(lhp)/float64(ldmg)), lhit)
			}
			t.Logf("%-11s %5d | %4d %4d | %5d %5d | %4d | %5d | %4d %s", d, fl, p.atk, p.def, eHP, eATK, hits, eHit, haz, before)

			// No one-shotting normal enemies past Floor 5 on standard+.
			if fl > 5 && d != DifficultyCasual {
				wHP, _, wDEF := scaledEnemyStats(weakestTemplate(), fl, d, false)
				wm := p.atk + 3 + 4 - wDEF
				if wDEF > 0 {
					wm = max(wm, (p.atk+3)*65/100)
				}
				if wm >= wHP {
					t.Errorf("%s floor %d: crit can one-shot weakest normal enemy (max hit %d >= HP %d)", d, fl, wm, wHP)
				}
				if hits < 2 {
					t.Errorf("%s floor %d: hits-to-kill %d < 2", d, fl, hits)
				}
			}
			// Enemy hits stay meaningful: never collapsed to chip, >= 20% of ATK.
			if eHit < 2 && fl >= 5 {
				t.Errorf("%s floor %d: enemy hit %d collapsed to chip damage", d, fl, eHit)
			}
			if float64(eHit) < 0.20*float64(eATK) {
				t.Errorf("%s floor %d: enemy hit %d < 20%% of ATK %d", d, fl, eHit, eATK)
			}
			if fl >= 15 && eHit <= 1 {
				t.Errorf("%s floor %d: enemy hit reduced to 1", d, fl)
			}
			// Deep floors: enemy combat threat exceeds a single hazard step.
			if fl >= 10 && eHit <= haz {
				t.Errorf("%s floor %d: hazard %d >= enemy hit %d", d, fl, haz, eHit)
			}
		}
	}

	// Strict monotonicity across difficulties at every sampled floor.
	for _, fl := range floors {
		for i := 1; i < len(diffs); i++ {
			a, b := table[diffs[i-1]][fl], table[diffs[i]][fl]
			if !(a.eHP < b.eHP && a.eATK < b.eATK) {
				t.Errorf("floor %d: %s (HP %d ATK %d) not strictly easier than %s (HP %d ATK %d)", fl, diffs[i-1], a.eHP, a.eATK, diffs[i], b.eHP, b.eATK)
			}
		}
	}
	// Strict monotonicity across depth.
	depth := []int{1, 5, 10, 20, 50}
	for _, d := range diffs {
		for i := 1; i < len(depth); i++ {
			a, b := table[d][depth[i-1]], table[d][depth[i]]
			if !(a.eHP < b.eHP && a.eATK < b.eATK) {
				t.Errorf("%s: floor %d (HP %d ATK %d) not strictly below floor %d (HP %d ATK %d)", d, depth[i-1], a.eHP, a.eATK, depth[i], b.eHP, b.eATK)
			}
		}
	}
}

func TestGearSlotsReplaceInsteadOfStacking(t *testing.T) {
	p := Player{ATK: 7, DEF: 2, WeaponBonus: 7, ArmorBonus: 2, GearTracked: true,
		EquippedWeapon: GearPiece{ATK: 7, Rarity: "common"}, EquippedArmor: GearPiece{DEF: 2, Rarity: "common"}}
	if !equipWeapon(&p, GearPiece{Name: "L1", ATK: 40, Rarity: "legendary"}) || p.ATK != 40 {
		t.Fatalf("expected weapon replace to ATK 40, got %d", p.ATK)
	}
	// Weaker legendary must not be equipped and must not add stats.
	if equipWeapon(&p, GearPiece{Name: "L2", ATK: 30, Rarity: "legendary"}) || p.ATK != 40 {
		t.Fatalf("weaker legendary changed ATK to %d", p.ATK)
	}
	if !equipWeapon(&p, GearPiece{Name: "L3", ATK: 60, Rarity: "legendary"}) || p.ATK != 60 {
		t.Fatalf("expected weapon replace to ATK 60, got %d", p.ATK)
	}
	if !equipArmor(&p, GearPiece{DEF: 20, Rarity: "legendary"}) || p.DEF != 20 {
		t.Fatalf("expected armor replace to DEF 20, got %d", p.DEF)
	}
	if equipArmor(&p, GearPiece{DEF: 12, Rarity: "legendary"}) || p.DEF != 20 {
		t.Fatalf("weaker armor changed DEF to %d", p.DEF)
	}
}

func TestLegacySnowballMigrationClamps(t *testing.T) {
	st := State{Floor: 49, Hardcore: false, Player: Player{
		Level: 20, ATK: 250, DEF: 96, MaxHP: 152, HP: 100,
		EquippedWeapon: GearPiece{Name: "Astral Meringue Glaive", ATK: 109, Rarity: "legendary"},
		EquippedArmor:  GearPiece{Name: "Aegis", DEF: 55, Rarity: "legendary"},
	}, Enemies: []Enemy{{Name: "Glaze Elemental", HP: 205, MaxHP: 205, ATK: 53, DEF: 25}}}
	migrateBalance(&st)
	if st.Player.ATK >= 250 || st.Player.DEF >= 96 {
		t.Fatalf("legacy snowball not clamped: ATK %d DEF %d", st.Player.ATK, st.Player.DEF)
	}
	if st.Enemies[0].MaxHP <= 205 || st.Enemies[0].ATK <= 53 {
		t.Fatalf("legacy enemies not rescaled: %+v", st.Enemies[0])
	}
	if st.Difficulty != DifficultyStandard || st.BalanceVersion != balanceVersion {
		t.Fatalf("unexpected migration metadata: %s v%d", st.Difficulty, st.BalanceVersion)
	}
	atk := st.Player.ATK
	migrateBalance(&st)
	if st.Player.ATK != atk {
		t.Fatalf("migration not idempotent")
	}
	t.Logf("legacy Floor 49 migrated: ATK 250 -> %d, DEF 96 -> %d, enemy HP 205 -> %d, ATK 53 -> %d", st.Player.ATK, st.Player.DEF, st.Enemies[0].MaxHP, st.Enemies[0].ATK)
}

func TestDifficultySelectionAndScoreMultipliers(t *testing.T) {
	c := New()
	av := cartridge.NewBuiltinAvatarProvider().DefaultAvatar()
	want := map[string]float64{DifficultyCasual: 0.75, DifficultyStandard: 1, DifficultyNightmare: 1.5, DifficultyBurnt: 2}
	for d, mult := range want {
		sess, err := c.Start(t.Context(), cartridge.StartOptions{SessionID: d, PlayerName: "Bimble", Avatar: av, SeedOverride: 99, HasSeed: true, Difficulty: d})
		if err != nil {
			t.Fatal(err)
		}
		var st State
		if err := json.Unmarshal(sess.State, &st); err != nil {
			t.Fatal(err)
		}
		if st.Difficulty != d {
			t.Errorf("difficulty %s: state has %s", d, st.Difficulty)
		}
		if math.Abs(st.ScoreMultiplier-mult) > 1e-9 {
			t.Errorf("difficulty %s: score mult %.2f want %.2f", d, st.ScoreMultiplier, mult)
		}
		if d == DifficultyBurnt && (!st.Hardcore || !sess.Hardcore) {
			t.Errorf("burnt_batch difficulty should enable hardcore permadeath")
		}
	}
}
