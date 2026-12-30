package dungeon

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"testing"

	"llmcake/internal/cartridge"
)

var simDamage = regexp.MustCompile(`^(?:(?:BOLT|SLAM|BURN|POISON|POP|STICKY) -|-)([0-9]+)(?:!| VENT| TRAP)?()`)

// TestDifficultySimulation runs the same deterministic bot over 200 fixed seeds
// for every difficulty. It records a trace hash so other tiers can be compared
// across balance changes.
func TestDifficultySimulation(t *testing.T) {
	if os.Getenv("LLMCAKE_DIFFICULTY_SIM") == "" {
		t.Skip("set LLMCAKE_DIFFICULTY_SIM=1 to run the 200-seed difficulty simulation")
	}
	c := New()
	av := cartridge.NewBuiltinAvatarProvider().DefaultAvatar()
	const seeds, maxTurns = 200, 200
	type scenario struct {
		diff   string
		novice bool
	}
	scenarios := []scenario{
		{diff: DifficultyCasual}, {diff: DifficultyStandard},
		{diff: DifficultyNightmare}, {diff: DifficultyBurnt},
		{diff: DifficultyStandard, novice: true},
	}
	for _, sc := range scenarios {
		diff := sc.diff
		h := sha256.New()
		var turns, deaths, floor1Deaths, reached2, f1Damage, f1Turns, damage, melee, ranged, bolts, traps, trapCount, maxFloor int
		for seed := 1; seed <= seeds; seed++ {
			sess, err := c.Start(t.Context(), cartridge.StartOptions{SessionID: fmt.Sprintf("sim-%d", seed), PlayerName: "Sim", Avatar: av, SeedOverride: int64(seed), HasSeed: true, Difficulty: diff, NowUnixMs: 1000})
			if err != nil {
				t.Fatal(err)
			}
			var st State
			if err := json.Unmarshal(sess.State, &st); err != nil {
				t.Fatal(err)
			}
			floorTurns := 0
			var recent []point
			t1 := 0
			for ; t1 < maxTurns && sess.Status == "active"; t1++ {
				act := chooseAutoDelveAction(st, floorTurns, recent)
				// The novice bot never uses Cake Burst or healing items.
				if sc.novice && (act.Type == "cake_burst" || act.Type == "use_item") {
					view := st
					view.Player.Inventory = nil
					view.Player.BurstCooldown = 1
					act = chooseAutoDelveAction(view, floorTurns, recent)
				}
				recent = append(recent, point{x: st.Player.X, y: st.Player.Y})
				if len(recent) > 4 {
					recent = recent[len(recent)-4:]
				}
				resp, err := c.Step(t.Context(), sess, act)
				if err != nil {
					t.Fatalf("%s seed %d turn %d: %v", diff, seed, t1, err)
				}
				sess = resp.Session
				prev := st.Floor
				st = State{}
				if err := json.Unmarshal(sess.State, &st); err != nil {
					t.Fatal(err)
				}
				if st.Floor != prev {
					floorTurns = 0
					recent = nil
				} else {
					floorTurns++
				}
				if prev == 1 {
					f1Turns++
				}
				for _, fx := range st.LastEffects {
					mt := simDamage.FindStringSubmatch(fx.Text)
					// Plain damage labels in yellow are the player's own strikes on enemies.
					if fx.Color == "#ffd24d" {
						continue
					}
					if mt == nil {
						continue
					}
					n, _ := strconv.Atoi(mt[1])
					damage += n
					if prev == 1 {
						f1Damage += n
					}
					switch {
					case fx.Text[0] == '-' && len(fx.Text) > len(strconv.Itoa(n))+1:
						if simTrap(fx.Text) {
							traps += n
							trapCount++
						}
					case fx.Text[0] == '-':
						melee += n
					case len(fx.Text) >= 4 && fx.Text[:4] == "BOLT":
						ranged += n
						bolts++
					}
				}
				fmt.Fprintf(h, "%d:%d:%d:%d:%d:%d;", seed, st.Floor, st.Player.HP, st.Player.X, st.Player.Y, sess.Score)
				for _, fx := range st.LastEffects {
					fmt.Fprint(h, fx.Text, ";")
				}
			}
			// t1 includes the fatal turn; count only turns survived.
			if sess.Status != "active" {
				turns += t1 - 1
			} else {
				turns += t1
			}
			if sess.Status == "gameover" {
				deaths++
				if st.Floor == 1 {
					floor1Deaths++
				}
			}
			if st.Floor >= 2 {
				reached2++
			}
			maxFloor += st.Floor
		}
		n := float64(seeds)
		label := diff
		if sc.novice {
			label = "novice-std"
		}
		t.Logf("SIM %-11s seeds=%d avg_turns=%.2f deaths=%d floor1_deaths=%d reached_floor2=%d avg_floor=%.2f floor1_damage=%.2f floor1_turns=%.2f floor1_dmg_per_turn=%.3f total_damage=%.2f melee=%.2f ranged=%.2f bolts=%.2f trap_damage=%.2f traps=%.2f trace=%x",
			label, seeds, float64(turns)/n, deaths, floor1Deaths, reached2, float64(maxFloor)/n, float64(f1Damage)/n, float64(f1Turns)/n, float64(f1Damage)/float64(max(1, f1Turns)), float64(damage)/n, float64(melee)/n, float64(ranged)/n, float64(bolts)/n, float64(traps)/n, float64(trapCount)/n, h.Sum(nil)[:8])
	}
}

func simTrap(s string) bool {
	return len(s) >= 5 && s[len(s)-5:] == " TRAP"
}
