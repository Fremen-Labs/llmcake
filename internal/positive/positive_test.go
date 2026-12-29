package positive

import (
	"strings"
	"testing"
	"unicode/utf8"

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
	if _, got := Normalize(strings.Repeat(" ", 1025)); got != ReasonEmpty {
		t.Fatalf("1025 spaces %q", got)
	}
	if _, got := Normalize(strings.Repeat("a", 2001)); got != ReasonTooLong {
		t.Fatalf("2001 a %q", got)
	}
	if got, reason := Normalize(strings.Repeat("a", 1024)); reason != "" || utf8.RuneCountInString(got) != 240 {
		t.Fatalf("1024 a %q %q", got, reason)
	}
	if got, reason := Normalize(strings.Repeat("a", 241)); reason != "" || utf8.RuneCountInString(got) != 240 {
		t.Fatalf("241 a %q %q", got, reason)
	}
	if _, got := Normalize(strings.Repeat("a", 240)); got != "" {
		t.Fatalf("240 a reason %q", got)
	}
	if got := lex.Match(mustNorm(t, strings.Repeat("a", 240))); got != ReasonNoPhrase {
		t.Fatalf("240 a match %q", got)
	}
	if got, reason := Normalize("thank you\n"); reason != "" || got != "thank you" {
		t.Fatalf("newline %q %q", got, reason)
	}
	if got, reason := Normalize("thank\tyou"); reason != "" || got != "thank you" {
		t.Fatalf("tab %q %q", got, reason)
	}
	if got, reason := Normalize("nice work!\r\nnow please update the module"); reason != "" || got != "nice work! now please update the module" {
		t.Fatalf("crlf %q %q", got, reason)
	}
	if _, got := Normalize("thank \u000byou"); got != ReasonInvalid {
		t.Fatalf("vtab %q", got)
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
	// Bare "great" is a genuine single-word compliment and awards a slice.
	if got := lex.Match(mustNorm(t, "great")); got != "" {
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

func TestExpandedPraiseAndGuards(t *testing.T) {
	lex := loadReal(t)
	cases := []struct {
		name string
		raw  string
		want Reason
	}{
		// Everyday gratitude & shorthand
		{name: "appreciate it", raw: "appreciate it!", want: ""},
		{name: "much appreciated", raw: "much appreciated", want: ""},
		{name: "awesome", raw: "awesome!", want: ""},
		{name: "amazing", raw: "amazing", want: ""},
		{name: "perfect", raw: "perfect, thanks", want: ""},
		{name: "love it", raw: "love it", want: ""},
		{name: "loved it", raw: "loved it!", want: ""},
		{name: "ty", raw: "ty!", want: ""},
		{name: "thx", raw: "thx", want: ""},
		{name: "thank u", raw: "thank u", want: ""},
		{name: "thanks a ton", raw: "thanks a ton", want: ""},
		{name: "you're the best", raw: "you're the best", want: ""},
		{name: "you rock", raw: "you rock!", want: ""},
		{name: "nailed it", raw: "nailed it", want: ""},
		{name: "spot on", raw: "spot on", want: ""},
		{name: "chef's kiss", raw: "chef's kiss", want: ""},
		{name: "lifesaver", raw: "you're a lifesaver", want: ""},
		{name: "brilliant", raw: "brilliant", want: ""},
		{name: "crushed it", raw: "crushed it!", want: ""},

		// Litotes & clause-boundary negation fixes
		{name: "not bad comma nice work", raw: "not bad, nice work", want: ""},
		{name: "not bad nice work", raw: "not bad nice work", want: ""},
		{name: "not wrong comma thanks", raw: "you are not wrong, thanks", want: ""},
		{name: "not wrong thanks", raw: "you are not wrong thanks", want: ""},
		{name: "no worries thanks", raw: "no worries, thanks!", want: ""},

		// Rescue verbs after praise must still award
		{name: "thanks for fixing broken build", raw: "thanks for fixing the broken build", want: ""},
		{name: "lifesaver caught crash", raw: "lifesaver, you caught the crash", want: ""},

		// Sarcasm & blame
		{name: "thanks for breaking build", raw: "thanks for breaking the build", want: ReasonNullified},
		{name: "great job losing work", raw: "great job losing my work", want: ReasonNullified},
		{name: "well done deleted files", raw: "well done, that deleted my files", want: ReasonNullified},
		{name: "nice work crashing prod", raw: "nice work crashing prod", want: ReasonNullified},

		// Contrastive complaints
		{name: "thanks but broken", raw: "thanks but this is broken", want: ReasonNullified},
		{name: "thanks but doesnt work", raw: "thanks, but it doesn't work", want: ReasonNullified},
		{name: "good job however failed", raw: "good job, however it failed", want: ReasonNullified},

		// Rhetorical questions
		{name: "why would i thank you", raw: "why would I thank you", want: ReasonNullified},
		{name: "should i say thanks", raw: "should I say thanks?", want: ReasonNullified},
		{name: "who would thank you", raw: "who would thank you for that", want: ReasonNullified},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			norm := mustNorm(t, tc.raw)
			if got := lex.Match(norm); got != tc.want {
				t.Fatalf("Match(%q) = %q, want %q", tc.raw, got, tc.want)
			}
		})
	}
}

func TestDetectorAccuracyChanges(t *testing.T) {
	lex := loadReal(t)
	check := func(raw string, want Reason) {
		t.Helper()
		norm, reason := Normalize(raw)
		if reason == "" {
			reason = lex.Match(norm)
		}
		if reason != want {
			t.Fatalf("%q got %q want %q norm %q", raw, reason, want, norm)
		}
	}
	check("Wonderful!", "")
	check("wonderful", "")
	check("Nice work!\nNow please update the Terraform module and rerun the plan.", "")
	check("Nice work!\tplease continue", "")
	long := "Nice work! Now please update the Terraform module and " + strings.Repeat("then check the next service carefully. ", 12)
	if utf8.RuneCountInString(long) <= 240 {
		t.Fatalf("fixture too short: %d", utf8.RuneCountInString(long))
	}
	check(long, "")
	check("Perfect the pipeline python code before merging.", ReasonNoPhrase)
	check("please perfect this function", ReasonNoPhrase)
	check("perfect our docs", ReasonNoPhrase)
	check("perfect!", "")
	check("That's perfect!", "")
	check("looks perfect", "")
	check("perfect, thanks", "")
	check(strings.Repeat("nice ", 500), ReasonTooLong)
}

func TestSingleWordCompliments(t *testing.T) {
	lex := loadReal(t)
	for _, raw := range []string{
		"Excellent!", "Great!", "Nice!", "Fantastic!", "Superb!",
		"Outstanding!", "Terrific", "Impressive!", "Stellar!", "Incredible!",
		"Lovely!", "Beautiful!", "Splendid!", "Marvelous!", "Phenomenal!",
		"Sweet!", "Solid!",
	} {
		if got := lex.Match(mustNorm(t, raw)); got != "" {
			t.Errorf("Match(%q) = %q, want award", raw, got)
		}
	}
	refused := []struct {
		raw  string
		want Reason
	}{
		{"not great", ReasonNegated},
		{"not excellent!", ReasonNegated},
		{"never nice", ReasonNegated},
		{"great job losing my work", ReasonNullified},
		{"nice work crashing prod", ReasonNullified},
		{"excellent, but this is broken", ReasonNullified},
		{"looks great if you like broken builds", ReasonNullified},
		{"good", ReasonNoPhrase},
		{"cool", ReasonNoPhrase},
		{"hello", ReasonNoPhrase},
	}
	for _, tc := range refused {
		if got := lex.Match(mustNorm(t, tc.raw)); got != tc.want {
			t.Errorf("Match(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}
