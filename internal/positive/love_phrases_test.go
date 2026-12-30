package positive

import "testing"

func TestLoveCompliments(t *testing.T) {
	lex := loadReal(t)
	for _, raw := range []string{
		"I love your avatar!",
		"love how clean this is",
		"loving it",
		"I love the way you fixed that",
	} {
		if reason := lex.Match(mustNorm(t, raw)); reason != "" {
			t.Errorf("Match(%q) = %q, want award", raw, reason)
		}
	}
	for _, raw := range []string{"I don't love your avatar", "not loving it"} {
		if reason := lex.Match(mustNorm(t, raw)); reason == "" {
			t.Errorf("Match(%q) awarded, want refusal", raw)
		}
	}
}
