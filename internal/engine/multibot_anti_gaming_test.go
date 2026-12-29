package engine

import (
	"context"
	"errors"
	"testing"
	"time"
)

func refusalReason(err error) string {
	var nc *NoCakeError
	if errors.As(err, &nc) {
		return nc.Reason
	}
	if err != nil {
		return "error: " + err.Error()
	}
	return ""
}

// Two different bots praised within the 45s cooldown, with similar praise,
// must not block each other; the same bot still hits its own limits.
func TestAntiGamingIsScopedPerBot(t *testing.T) {
	ctx := context.Background()
	eng := newEngine(t, t.TempDir())
	cur := time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)
	eng.SetClock(func() time.Time { return cur })

	if _, err := eng.ClaimAsBot(ctx, "Great job refactoring the ledger writer!", "bot-a", "Bot A"); err != nil {
		t.Fatalf("bot-a first claim: %v", err)
	}
	cur = cur.Add(10 * time.Second)
	if _, err := eng.ClaimAsBot(ctx, "Great job refactoring the ledger writer!", "bot-b", "Bot B"); err != nil {
		t.Fatalf("bot-b blocked by bot-a's recent similar claim: %v", err)
	}
	// The unnamed default baker is its own bot too.
	cur = cur.Add(5 * time.Second)
	if _, err := eng.Claim(ctx, "Great job refactoring the ledger writer!"); err != nil {
		t.Fatalf("default baker blocked by other bots: %v", err)
	}
	// An explicit "default" id shares the unnamed baker's limits.
	cur = cur.Add(5 * time.Second)
	if got := refusalReason(func() error {
		_, err := eng.ClaimAsBot(ctx, "Thanks for the careful review of the parser!", "default", "")
		return err
	}()); got != "cooldown" {
		t.Fatalf("explicit default should share the unnamed baker cooldown, got %q", got)
	}

	// Same bot within 45s: cooldown.
	cur = cur.Add(5 * time.Second)
	if got := refusalReason(func() error {
		_, err := eng.ClaimAsBot(ctx, "Thanks for the careful review of the parser!", "bot-a", "Bot A")
		return err
	}()); got != "cooldown" {
		t.Fatalf("bot-a cooldown: got %q", got)
	}
	// Same bot, similar praise after the cooldown but inside the dedupe window.
	cur = cur.Add(60 * time.Second)
	if got := refusalReason(func() error {
		_, err := eng.ClaimAsBot(ctx, "Great job refactoring the ledger writer!!", "bot-a", "Bot A")
		return err
	}()); got != "duplicate" {
		t.Fatalf("bot-a duplicate: got %q", got)
	}
	// bot-b can still earn a fresh, distinct compliment.
	if _, err := eng.ClaimAsBot(ctx, "Thanks for fixing the flaky Playwright retry!", "bot-b", "Bot B"); err != nil {
		t.Fatalf("bot-b second distinct claim: %v", err)
	}
}

func TestAntiGamingWindowCapIsScopedPerBot(t *testing.T) {
	ctx := context.Background()
	eng := newEngine(t, t.TempDir())
	cur := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	eng.SetClock(func() time.Time { return cur })

	msgs := []string{
		"Great job refactoring the cartridge registry!",
		"Thanks for fixing that race condition in the ledger!",
		"Awesome work on the Sugar Crypt fog of war shader.",
		"Nice work tracking down the gosec warning so fast.",
	}
	for i, m := range msgs {
		if i > 0 {
			cur = cur.Add(6 * time.Minute)
		}
		if _, err := eng.ClaimAsBot(ctx, m, "bot-a", "Bot A"); err != nil {
			t.Fatalf("bot-a claim %d: %v", i, err)
		}
	}
	cur = cur.Add(6 * time.Minute)
	if got := refusalReason(func() error {
		_, err := eng.ClaimAsBot(ctx, "Kudos on the green CRT scanline polish for the terminal!", "bot-a", "Bot A")
		return err
	}()); got != "rate-limited" {
		t.Fatalf("bot-a 5th claim in 30m: got %q", got)
	}
	// bot-b has no claims in the window, so the cap does not apply to it.
	if _, err := eng.ClaimAsBot(ctx, "Kudos on the green CRT scanline polish for the terminal!", "bot-b", "Bot B"); err != nil {
		t.Fatalf("bot-b blocked by bot-a's window cap: %v", err)
	}
}
