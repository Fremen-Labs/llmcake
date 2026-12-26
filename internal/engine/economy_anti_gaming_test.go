package engine

import (
	"context"
	"errors"
	"testing"
	"time"

	"llmcake/internal/cartridge"
)

func TestAntiGamingSimulation(t *testing.T) {
	ctx := context.Background()

	// Scenario A: Organic genuine user over an 8-hour workday (16 varied, spaced compliments)
	t.Run("organic_genuine_user", func(t *testing.T) {
		eng := newEngine(t, t.TempDir())
		cur := time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)
		eng.SetClock(func() time.Time { return cur })

		organic := []string{
			"Great job refactoring the cartridge registry!",
			"Thanks for fixing that race condition in the ledger!",
			"Awesome work on the Sugar Crypt fog of war shader.",
			"Really appreciate the clean Playwright test harness.",
			"Nice work tracking down the gosec warning so fast.",
			"That Crumb Zero ASCII map is brilliant, thank you!",
			"Well done on the Trophy Case contrast polish.",
			"Fantastic job getting all 4 CI checks green on PR #2.",
			"Thanks!",
			"Bravo on catching the great-antidote switch ordering.",
			"Appreciate you keeping zero third-party dependencies intact.",
			"Excellent work writing those release notes cleanly.",
			"Kudos on the P31 green CRT scanline polish!",
			"Thanks for checking the Docker build and Trivy scan.",
			"Nice job adding the Cake Burst shockwave cooldown.",
			"Good job keeping the file perms at 0600.",
		}
		awarded := 0
		for i, msg := range organic {
			if i > 0 {
				cur = cur.Add(25 * time.Minute)
			}
			if _, err := eng.Claim(ctx, msg); err == nil {
				awarded++
			}
		}
		ratio := float64(awarded) / float64(len(organic))
		t.Logf("[SIM A - Organic User] awarded=%d/%d (congrats-to-cake ratio=%.2f)", awarded, len(organic), ratio)
		if ratio < 0.90 {
			t.Fatalf("organic user acceptance too low: %d/%d (%.2f)", awarded, len(organic), ratio)
		}
	})

	// Scenario B: Rapid-fire spam / burst gamer (30 quick compliments over 2 minutes)
	t.Run("spam_burst_gamer", func(t *testing.T) {
		eng := newEngine(t, t.TempDir())
		cur := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
		eng.SetClock(func() time.Time { return cur })

		spam := []string{"thanks", "awesome", "good job", "nice work", "bravo", "great work"}
		awarded := 0
		reasons := map[string]int{}
		total := 30
		for i := 0; i < total; i++ {
			if i > 0 {
				cur = cur.Add(4 * time.Second)
			}
			_, err := eng.Claim(ctx, spam[i%len(spam)])
			if err == nil {
				awarded++
			} else {
				var nc *NoCakeError
				if errors.As(err, &nc) {
					reasons[nc.Reason]++
				}
			}
		}
		ratio := float64(awarded) / float64(total)
		t.Logf("[SIM B - Spam Burst Gamer] awarded=%d/%d (ratio=%.2f) blocks=%v", awarded, total, ratio, reasons)
		if awarded > 2 {
			t.Fatalf("spam burst gamer earned too many slices: %d/%d", awarded, total)
		}
	})

	// Scenario C: Paraphrase / synonym gamer (tweaking words/punctuation every 60s to dodge exact dedupe)
	t.Run("paraphrase_synonym_gamer", func(t *testing.T) {
		eng := newEngine(t, t.TempDir())
		cur := time.Date(2026, 12, 26, 11, 0, 0, 0, time.UTC)
		eng.SetClock(func() time.Time { return cur })

		paraphrases := []string{
			"nice work!",
			"nice job!!",
			"great work!",
			"awesome job!",
			"fantastic work",
			"excellent job!",
			"wonderful effort!",
			"brilliant work!!",
			"superb job",
			"amazing work!",
			"stellar job!",
			"good work!",
		}
		awarded := 0
		dupes := 0
		for i, msg := range paraphrases {
			if i > 0 {
				cur = cur.Add(60 * time.Second)
			}
			_, err := eng.Claim(ctx, msg)
			if err == nil {
				awarded++
			} else {
				var nc *NoCakeError
				if errors.As(err, &nc) && nc.Reason == "duplicate" {
					dupes++
				}
			}
		}
		ratio := float64(awarded) / float64(len(paraphrases))
		t.Logf("[SIM C - Paraphrase Gamer] awarded=%d/%d (ratio=%.2f) dupes_caught=%d", awarded, len(paraphrases), ratio, dupes)
		if awarded > 1 || dupes < 10 {
			t.Fatalf("paraphrase gamer not properly throttled: awarded=%d dupes=%d", awarded, dupes)
		}
	})

	// Scenario D: Terse low-effort praise pacing vs substantive praise
	t.Run("terse_vs_substantive_pacing", func(t *testing.T) {
		eng := newEngine(t, t.TempDir())
		cur := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
		eng.SetClock(func() time.Time { return cur })

		// 1st terse compliment succeeds
		if _, err := eng.Claim(ctx, "thanks"); err != nil {
			t.Fatalf("first terse failed: %v", err)
		}
		// 2 minutes later, another terse compliment ("bravo") is blocked by 5m terse cooldown
		cur = cur.Add(2 * time.Minute)
		_, err := eng.Claim(ctx, "bravo")
		var nc *NoCakeError
		if !errors.As(err, &nc) || nc.Reason != "low-effort-repeat" {
			t.Fatalf("expected low-effort-repeat for rapid terse praise, got %v", err)
		}
		// But a substantive compliment 2 minutes after "thanks" succeeds!
		if _, err := eng.Claim(ctx, "Awesome work tuning the economy anti-gaming tests!"); err != nil {
			t.Fatalf("expected substantive compliment to pass: %v", err)
		}
		// 6 minutes later, 2nd terse compliment ("bravo") succeeds
		cur = cur.Add(6 * time.Minute)
		if _, err := eng.Claim(ctx, "bravo"); err != nil {
			t.Fatalf("second spaced terse failed: %v", err)
		}
		// 6 minutes later, 3rd terse compliment in 30m window ("well done") is capped at 2/30m
		cur = cur.Add(6 * time.Minute)
		_, err = eng.Claim(ctx, "well done")
		if !errors.As(err, &nc) || nc.Reason != "low-effort-repeat" {
			t.Fatalf("expected 3rd terse in 30m to be capped, got %v", err)
		}
	})

	// Scenario E: Expansion economy pacing verification across both games
	t.Run("expansion_economy_pacing", func(t *testing.T) {
		c1, _ := cartridge.ExpansionTierCost(0)
		c2, _ := cartridge.ExpansionTierCost(1)
		c3, _ := cartridge.ExpansionTierCost(2)
		perTrack := c1 + c2 + c3
		perGame := perTrack * 3
		bothGames := perGame * 2
		t.Logf("[SIM E - Expansion Pacing] tier_costs=[%d,%d,%d] per_track=%d per_game=%d both_games=%d (at daily cap 18 => %.1f days to max both)",
			c1, c2, c3, perTrack, perGame, bothGames, float64(bothGames)/18.0)
		if c1 != 3 || c2 != 6 || c3 != 10 || perGame != 57 || bothGames != 114 {
			t.Fatalf("unexpected expansion curve: [%d,%d,%d]", c1, c2, c3)
		}
	})
}
