package positive

import (
	"strings"
	"testing"

	"llmcake/data"
)

func TestVectorsAndMatch(t *testing.T) {
	lex := loadReal(t)
	cases := []struct {
		raw  string
		norm string
	}{
		{"thank you", "thank you"},
		{"Thank you!", "thank you!"},
		{"thank\u00a0you", "thank you"},
		{"say \"thank you\"", "say \"thank you\""},
	}
	for _, tc := range cases {
		norm, reason := Normalize(tc.raw)
		if reason != "" || norm != tc.norm {
			t.Fatalf("norm %q reason %q for %q", norm, reason, tc.raw)
		}
		if got := lex.Match(norm); got != "" {
			t.Fatalf("match %q for %q", got, tc.raw)
		}
	}
}

func TestThreeExamples(t *testing.T) {
	lex := loadReal(t)
	if got := lex.Match(mustNorm(t, "not great but thank you")); got != "" {
		t.Fatalf("award got %q", got)
	}
	if got := lex.Match(mustNorm(t, "not thank you")); got != ReasonNegated {
		t.Fatalf("negated got %q", got)
	}
	if got := lex.Match(mustNorm(t, "not thanks but hooray")); got != "" {
		t.Fatalf("hooray got %q", got)
	}
}

func TestRefusalReasons(t *testing.T) {
	lex := loadReal(t)
	if _, got := Normalize(""); got != ReasonEmpty {
		t.Fatalf("empty %q", got)
	}
	if _, got := Normalize("   \u00a0  "); got != ReasonEmpty {
		t.Fatalf("spaces %q", got)
	}
	if _, got := Normalize(strings.Repeat(" ", 300)); got != ReasonEmpty {
		t.Fatalf("300 spaces %q", got)
	}
	if _, got := Normalize(strings.Repeat(" ", 1025)); got != ReasonTooLong {
		t.Fatalf("1025 spaces %q", got)
	}
	if _, got := Normalize(strings.Repeat("a", 1024)); got != ReasonTooLong {
		t.Fatalf("1024 a %q", got)
	}
	if _, got := Normalize(strings.Repeat("a", 241)); got != ReasonTooLong {
		t.Fatalf("241 a %q", got)
	}
	if _, got := Normalize(strings.Repeat("a", 240)); got != "" {
		t.Fatalf("240 a reason %q", got)
	}
	if got := lex.Match(mustNorm(t, strings.Repeat("a", 240))); got != ReasonNoPhrase {
		t.Fatalf("240 a match %q", got)
	}
	if _, got := Normalize("thank you\n"); got != ReasonInvalid {
		t.Fatalf("newline %q", got)
	}
	if _, got := Normalize("thank\tyou"); got != ReasonInvalid {
		t.Fatalf("tab %q", got)
	}
	if _, got := Normalize(string([]byte{0xff})); got != ReasonInvalid {
		t.Fatalf("utf8 %q", got)
	}
	if _, got := Normalize("thank \uFFFD you"); got != ReasonInvalid {
		t.Fatalf("fffd %q", got)
	}
	if _, got := Normalize("thank \u200b you"); got != ReasonInvalid {
		t.Fatalf("zwsp %q", got)
	}
	if got := lex.Match(mustNorm(t, "hello there")); got != ReasonNoPhrase {
		t.Fatalf("hello %q", got)
	}
	if got := lex.Match(mustNorm(t, "thankless")); got != ReasonNoPhrase {
		t.Fatalf("thankless %q", got)
	}
	if got := lex.Match(mustNorm(t, "great")); got != ReasonNoPhrase {
		t.Fatalf("great %q", got)
	}
	if got := lex.Match(mustNorm(t, "great job")); got != "" {
		t.Fatalf("great job %q", got)
	}
	if got := lex.Match(mustNorm(t, "thanks for nothing")); got != ReasonNullified {
		t.Fatalf("nullify %q", got)
	}
	if got := lex.Match(mustNorm(t, "well thanks for nothing")); got != ReasonNullified {
		t.Fatalf("suffix nullify %q", got)
	}
}

func TestNullifySuffixFixture(t *testing.T) {
	lex := mustLex(t, `{
		"version": 1,
		"accept": [
			{"phrase": "thanks", "kind": "courtesy"},
			{"phrase": "thank you", "kind": "courtesy"},
			{"phrase": "hooray", "kind": "celebratory"}
		],
		"negate": ["not"],
		"nullify": ["thanks but no"]
	}`)
	if got := lex.Match(mustNorm(t, "thanks but no worries")); got == ReasonNullified {
		t.Fatal("longer input was nullified")
	}
	if got := lex.Match(mustNorm(t, "thanks but no worries")); got != "" {
		t.Fatalf("expected award, got %q", got)
	}
	if got := lex.Match(mustNorm(t, "well thanks but no")); got != ReasonNullified {
		t.Fatalf("suffix got %q", got)
	}
	only := mustLex(t, `{
		"version": 1,
		"accept": [{"phrase": "thanks", "kind": "courtesy"}],
		"negate": ["not"],
		"nullify": ["thanks but no worries"]
	}`)
	if got := only.Match(mustNorm(t, "thanks but no worries")); got != ReasonNullified {
		t.Fatalf("exact suffix got %q", got)
	}
}

func TestLexiconMinimums(t *testing.T) {
	lex := loadReal(t)
	if lex.KindCount("courtesy") < 40 || lex.KindCount("celebratory") < 30 || lex.KindCount("congratulatory") < 30 {
		t.Fatalf("kinds c=%d e=%d g=%d", lex.KindCount("courtesy"), lex.KindCount("celebratory"), lex.KindCount("congratulatory"))
	}
	if lex.NullifyCount() < 8 || lex.NegateCount() < 12 {
		t.Fatalf("nullify %d negate %d", lex.NullifyCount(), lex.NegateCount())
	}
}

func TestLexiconRejects(t *testing.T) {
	base := `{"version":1,"accept":[{"phrase":"thanks","kind":"courtesy"}],"negate":["not"],"nullify":["no thanks"]}`
	if _, err := Load([]byte(base)); err != nil {
		t.Fatal(err)
	}
	bad := []string{
		`{"version":2,"accept":[],"negate":[],"nullify":[]}`,
		`{"accept":[],"negate":[],"nullify":[]}`,
		`{"version":1,"accept":[{"phrase":"Thanks","kind":"courtesy"}],"negate":[],"nullify":[]}`,
		`{"version":1,"accept":[{"phrase":"thanks","kind":"nope"}],"negate":[],"nullify":[]}`,
		`{"version":1,"accept":[{"phrase":"thanks  a lot","kind":"courtesy"}],"negate":[],"nullify":[]}`,
		`{"version":1,"accept":[{"phrase":"thanks","kind":"courtesy"},{"phrase":"thanks","kind":"courtesy"}],"negate":[],"nullify":[]}`,
		`{"version":1,"accept":[{"phrase":"thanks","kind":"courtesy"}],"negate":["not now"],"nullify":[]}`,
		`{"version":1,"accept":[{"phrase":"thanks","kind":"courtesy"}],"negate":[],"nullify":["thanks"]}`,
		`{"version":1,"accept":[{"phrase":"thanks","kind":"courtesy"}],"negate":[],"nullify":["thanks but no","thanks but no worries"]}`,
	}
	for _, raw := range bad {
		if _, err := Load([]byte(raw)); err == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
}

func loadReal(t *testing.T) *Lexicon {
	t.Helper()
	lex, err := Load(data.Phrases())
	if err != nil {
		t.Fatal(err)
	}
	return lex
}

func mustLex(t *testing.T, raw string) *Lexicon {
	t.Helper()
	lex, err := Load([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	return lex
}

func mustNorm(t *testing.T, raw string) string {
	t.Helper()
	norm, reason := Normalize(raw)
	if reason != "" {
		t.Fatalf("norm %q: %s", raw, reason)
	}
	return norm
}
