package positive

import "testing"

func TestCasualPraiseLexicon(t *testing.T) {
	lex := loadReal(t)

	awards := []string{
		"pretty cool",
		"this is pretty cool! I just unlocked a few ranks",
		"so cool",
		"super cool",
		"very cool",
		"really cool",
		"this is cool",
		"love this",
		"love it",
		"looks great",
		"looks awesome",
		"looks amazing",
		"crushed it",
		"killed it",
		"spot on",
		"hell yeah",
		"chef's kiss",
		"big fan",
		"so clean",
		"super clean",
		"well done",
		"good stuff",
		"solid work",
		"clutch",
		"legendary",
	}
	for _, raw := range awards {
		norm := mustNorm(t, raw)
		if reason := lex.Match(norm); reason != "" {
			t.Errorf("Match(%q) = %q, want award", raw, reason)
		}
	}

	refused := []struct {
		raw    string
		reason Reason
	}{
		{"not pretty cool", ReasonNegated},
		{"not love this", ReasonNegated},
		{"not so clean", ReasonNegated},
		{"never clutch", ReasonNegated},
		{"looks great if you like broken builds", ReasonNullified},
		{"so clean but the build failed", ReasonNullified},
		{"well done breaking production", ReasonNullified},
	}
	for _, tc := range refused {
		norm := mustNorm(t, tc.raw)
		if got := lex.Match(norm); got != tc.reason {
			t.Errorf("Match(%q) = %q, want %q", tc.raw, got, tc.reason)
		}
	}
}
