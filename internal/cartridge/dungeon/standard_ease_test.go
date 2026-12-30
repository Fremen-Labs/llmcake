package dungeon

import (
	"encoding/json"
	"fmt"
	"testing"

	"llmcake/internal/cartridge"
)

func easeArena(diff string) State {
	grid := make([]string, 5)
	for i := range grid {
		grid[i] = "........."
	}
	return State{
		Floor: 1, Width: 9, Height: 5, Grid: grid, Difficulty: diff,
		Hardcore: diff == DifficultyBurnt,
		Player:   Player{X: 2, Y: 2, HP: 100000, MaxHP: 100, DEF: 2},
	}
}

func TestStandardEaseDamage(t *testing.T) {
	if standardEnemyDamagePercent != 88 || standardTrapDamagePercent != 85 || standardWraithFirePercent != 85 {
		t.Fatalf("standard tuning: enemy=%d trap=%d wraith=%d", standardEnemyDamagePercent, standardTrapDamagePercent, standardWraithFirePercent)
	}
	cases := []struct {
		diff            string
		enemy20, trap20 int
		score           float64
	}{
		{DifficultyCasual, 200, 200, 0.75},
		{DifficultyStandard, 176, 170, 1},
		{DifficultyNightmare, 200, 200, 1.5},
		{DifficultyBurnt, 200, 200, 2},
		{"", 176, 170, 1},
	}
	for _, tc := range cases {
		st := easeArena(tc.diff)
		sum := 0
		for i := 0; i < 20; i++ {
			sum += easeStandardDamage(&st, 10, standardEnemyDamagePercent)
		}
		if sum != tc.enemy20 {
			t.Errorf("%q: 20 enemy hits of 10 = %d, want %d", tc.diff, sum, tc.enemy20)
		}
		st = easeArena(tc.diff)
		sum = 0
		for i := 0; i < 20; i++ {
			sum += easeStandardDamage(&st, 10, standardTrapDamagePercent)
		}
		if sum != tc.trap20 {
			t.Errorf("%q: 20 trap hits of 10 = %d, want %d", tc.diff, sum, tc.trap20)
		}
		if got := scoreMultiplierFor(0, tc.diff); got != tc.score {
			t.Errorf("%q: score multiplier %v, want %v", tc.diff, got, tc.score)
		}
		st = easeArena(tc.diff)
		for i := 0; i < 20; i++ {
			if got := easeStandardDamage(&st, 1, standardEnemyDamagePercent); got != 1 {
				t.Fatalf("%q: minimum damage = %d, want 1", tc.diff, got)
			}
		}
	}
	hard := easeArena(DifficultyStandard)
	hard.Hardcore = true
	if got := easeStandardDamage(&hard, 100, standardEnemyDamagePercent); got != 100 {
		t.Errorf("hardcore damage = %d, want 100", got)
	}
}

func TestStandardEaseCombatTrapsAndWraiths(t *testing.T) {
	const trials = 1000
	for _, diff := range []string{DifficultyCasual, DifficultyStandard, DifficultyNightmare, DifficultyBurnt} {
		t.Run(diff, func(t *testing.T) {
			rng := cartridge.NewRNG(77)
			score := 0
			deltas := stepDeltas{}
			standard := diff == DifficultyStandard

			// Actual melee and trap paths.
			st := easeArena(diff)
			melee := 0
			for i := 0; i < 100; i++ {
				st.Enemies = []Enemy{{ID: "m", Name: "Fondant Golem", X: 3, Y: 2, HP: 100, ATK: 10, Behavior: "melee"}}
				st.LastEffects = nil
				before := st.Player.HP
				stepEnemiesTactical(&st, rng, &score, &deltas)
				melee += before - st.Player.HP
			}
			// ATK 10, DEF 2, rolls 0-2: 9, 10, or 11 damage; average 10.
			lo, hi := 940, 1060
			if standard {
				lo, hi = 825, 935
			}
			if melee < lo || melee > hi {
				t.Errorf("100 melee hits dealt %d, want %d-%d", melee, lo, hi)
			}

			st = easeArena(diff)
			baseTrap := hazardDamage("trap", st.Player.MaxHP, 0, diff)
			trapTotal := 0
			for i := 0; i < 100; i++ {
				setTile(st.Grid, st.Player.X, st.Player.Y, '^')
				before := st.Player.HP
				st.LastEffects = nil
				handleTileStep(&st, nil, rng, &score, &deltas)
				trapTotal += before - st.Player.HP
			}
			wantTrap := baseTrap * 100
			if standard {
				wantTrap = baseTrap * 85
			}
			if abs(trapTotal-wantTrap) > 1 {
				t.Errorf("100 traps dealt %d, want %d", trapTotal, wantTrap)
			}

			for _, name := range []string{"Tiramisu Wraith", "Glaze Slinger"} {
				st = easeArena(diff)
				shots, dmg, expected := 0, 0, 0
				for i := 0; i < trials; i++ {
					st.Enemies = []Enemy{{ID: "r", Name: name, X: 6, Y: 2, HP: 100, ATK: 10, Behavior: "ranged"}}
					st.LastEffects = nil
					before := st.Player.HP
					mirror := *rng
					stepEnemiesTactical(&st, rng, &score, &deltas)
					if delta := before - st.Player.HP; delta > 0 {
						shots++
						dmg += delta
						if standard && name == "Tiramisu Wraith" {
							mirror.Intn(100)
						}
						expected += max(1, incomingDamage(10, 2, 1, false, mirror.Range(0, 1))*75/100)
					}
					if st.Enemies[0].X != 6 || st.Enemies[0].Y != 2 {
						t.Fatalf("%s moved unexpectedly", name)
					}
				}
				if standard && name == "Tiramisu Wraith" {
					if shots < 810 || shots > 890 {
						t.Errorf("%s fired %d/%d shots, want about 85%%", name, shots, trials)
					}
					// Compare against the same damage rolls before Standard easing.
					if want := expected * 88 / 100; abs(dmg-want) > 1 {
						t.Errorf("%s damage %d over %d shots, want about %d", name, dmg, shots, want)
					}
				} else if shots != trials {
					t.Errorf("%s fired %d/%d shots, want every shot", name, shots, trials)
				} else {
					want := expected
					if standard {
						want = want * 88 / 100
					}
					if abs(dmg-want) > 1 {
						t.Errorf("%s damage %d, want about %d", name, dmg, want)
					}
				}
			}
		})
	}
}

func TestStandardEasePersistenceAndDeterminism(t *testing.T) {
	c := New()
	av := cartridge.NewBuiltinAvatarProvider().DefaultAvatar()
	run := func(daily bool) string {
		sess, err := c.Start(t.Context(), cartridge.StartOptions{SessionID: "ease", PlayerName: "Ease", Avatar: av, SeedOverride: 4242, HasSeed: true, Difficulty: DifficultyStandard, IsDaily: daily, NowUnixMs: 1000})
		if err != nil {
			t.Fatal(err)
		}
		var st State
		floorTurns := 0
		var recent []point
		for turn := 0; turn < 80 && sess.Status == "active"; turn++ {
			if err := json.Unmarshal(sess.State, &st); err != nil {
				t.Fatal(err)
			}
			act := chooseAutoDelveAction(st, floorTurns, recent)
			resp, err := c.Step(t.Context(), sess, act)
			if err != nil {
				t.Fatal(err)
			}
			sess = resp.Session
			floorTurns++
		}
		if err := json.Unmarshal(sess.State, &st); err != nil {
			t.Fatal(err)
		}
		if st.BalanceVersion != balanceVersion || st.ScoreMultiplier != 1 {
			t.Fatalf("balance version %d, score multiplier %v", st.BalanceVersion, st.ScoreMultiplier)
		}
		next := generateFloor(st.Floor+1, 99, st.Player, nil, st.Expansions, st.LoreFound, st.StoryBranch, st.PuzzlesSolved, false, st.Difficulty)
		if next.Player.EaseRemainder != st.Player.EaseRemainder {
			t.Fatal("fractional damage remainder lost between floors")
		}
		return fmt.Sprintf("%d:%s", sess.Score, string(sess.State))
	}
	a, b := run(false), run(false)
	if a != b {
		t.Fatal("same standard seed produced different runs")
	}
	if run(true) != a {
		t.Fatal("daily run with the same seed differed from the normal run")
	}
}
