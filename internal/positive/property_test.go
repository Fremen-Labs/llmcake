package positive

import (
	"os"
	"strings"
	"testing"

	"llmcake/internal/clean"
)

// award mirrors the claim path: the clean check runs before the praise matcher.
func award(t *testing.T, lex *Lexicon, in string) bool {
	t.Helper()
	if clean.Bad(in) {
		return false
	}
	norm, reason := Normalize(in)
	if reason != "" {
		return false
	}
	return lex.Match(norm) == ""
}

// TestNegatedCombosNeverAward combines sarcasm and negation markers with 50
// positive phrases and asserts that none of the combinations award a slice.
func TestNegatedCombosNeverAward(t *testing.T) {
	b, err := os.ReadFile("../../data/phrases.json")
	if err != nil {
		t.Fatal(err)
	}
	lex, err := Load(b)
	if err != nil {
		t.Fatal(err)
	}
	positives := []string{
		"great job", "nice work", "well done", "good job", "thank you", "thanks", "awesome",
		"awesome work", "excellent", "excellent work", "amazing", "amazing work", "wonderful",
		"brilliant", "fantastic", "perfect", "you rock", "you're a rockstar", "you are a legend",
		"you're a legend", "love it", "great", "impressive", "superb", "terrific", "outstanding",
		"kudos", "bravo", "cheers", "appreciate it", "much appreciated", "you're amazing",
		"you are the best", "you're a genius", "great work", "nice job", "good work", "stellar work",
		"top notch", "nailed it", "you nailed it", "magnificent", "splendid", "phenomenal",
		"incredible", "you're incredible", "you're awesome", "good catch", "good call", "gracias",
	}
	if len(positives) != 50 {
		t.Fatalf("want 50 positive phrases, got %d", len(positives))
	}
	for _, p := range positives {
		if !award(t, lex, p) {
			t.Errorf("baseline positive %q did not award", p)
		}
	}
	prefixes := []string{"not", "never", "hardly", "isn't", "can't say it's", "i can't say", "i can't say this is"}
	suffixes := []string{"/s", "jk", "not", "for nothing", "thanks for nothing", "einstein"}
	checked := 0
	for _, p := range positives {
		for _, pre := range prefixes {
			in := pre + " " + p
			checked++
			if award(t, lex, in) {
				t.Errorf("negated combo awarded: %q", in)
			}
		}
		for _, suf := range suffixes {
			in := p + " " + suf
			checked++
			if award(t, lex, in) {
				t.Errorf("sarcastic combo awarded: %q", in)
			}
		}
		for _, in := range []string{strings.ToUpper(p) + " /S", p + ", jk", "oh " + p + ", einstein"} {
			checked++
			if award(t, lex, in) {
				t.Errorf("sarcastic combo awarded: %q", in)
			}
		}
	}
	t.Logf("checked %d negated/sarcastic combinations", checked)
}
