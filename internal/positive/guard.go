package positive

// Guard rules: sarcasm markers, dismissive idioms, trailing complaints, and
// negated opinions that sit further than two tokens before the praise.

var dismissivePhrases = [][]string{
	{"nice", "try"},
	{"good", "try"},
	{"good", "grief"},
	{"yeah", "right"},
	{"yea", "right"},
	{"ya", "right"},
	{"yes", "right"},
	{"cool", "story"},
	{"good", "luck", "with", "that"},
	{"as", "if"},
	{"big", "deal"},
	{"who", "cares"},
	{"whatever", "you", "say"},
	{"if", "you", "say", "so"},
	{"sure", "jan"},
	{"wow", "just", "wow"},
	{"for", "nothing"},
	{"einstein"},
	{"thanks", "for", "nothing"},
	{"thank", "you", "for", "nothing"},
	{"thanks", "for", "wasting"},
	{"thank", "you", "for", "wasting"},
	{"good", "job", "einstein"},
	{"nice", "job", "einstein"},
	{"great", "job", "einstein"},
	{"thanks", "einstein"},
	{"way", "to", "go", "genius"},
	{"nice", "going", "genius"},
	{"good", "going"},
	{"smooth", "move"},
	{"real", "genius"},
	{"oh", "joy"},
	{"oh", "great"},
	{"oh", "wonderful"},
	{"oh", "fantastic"},
	{"oh", "perfect"},
	{"oh", "goodie"},
	{"oh", "good"},
	{"oh", "lovely"},
	{"oh", "brilliant"},
	{"oh", "nice"},
	{"oh", "awesome"},
	{"oh", "amazing"},
	{"just", "great"},
	{"just", "perfect"},
	{"just", "wonderful"},
	{"just", "fantastic"},
	{"just", "lovely"},
	{"just", "brilliant"},
	{"just", "awesome"},
	{"just", "what", "i", "needed"},
	{"love", "it", "when"},
	{"love", "that", "when"},
	{"i", "love", "when"},
}

// sarcasmMarkers anywhere in the message nullify it.
var dismissiveSuffixes = [][]string{
	{"thanks", "for", "the", "bug"},
	{"thanks", "for", "the", "bugs"},
	{"thank", "you", "for", "the", "bug"},
}

var sarcasmMarkers = set("/s", "\\s", "jk", "j/k", "kidding", "sarcasm", "sarcastic", "not!", "/sarcasm", "#sarcasm", "s/")

var complaintOpeners = set("oh", "ugh", "meh", "sigh", "sighs", "whatever", "sure", "yeah", "yea", "k", "kk", "fine", "mhm", "hmm", "welp", "yay", "wow")

var defectNouns = set(
	"bug", "bugs", "error", "errors", "regression", "regressions", "crash", "crashes", "issue", "issues",
	"problem", "problems", "failure", "failures", "mess", "disaster", "mistake", "mistakes", "delay",
	"outage", "downtime", "glitch", "glitches", "typo", "typos", "broken", "fail",
)

// mildCritique are soft notes ("but slow", "the docs are missing") that may
// follow genuine praise across a contrast word. Without "but"/"though" they
// still count as complaints ("awesome, it's slow again").
var mildCritique = set("slow", "missing", "ugly", "annoying", "confusing", "laggy", "poor", "disappointing", "disappointed", "odd")

var contrastBefore = set("but", "though", "although", "however", "yet")

func mildCritiqueAfterContrast(t []string, i int) bool {
	if !has(mildCritique, t[i]) {
		return false
	}
	for j := i - 1; j >= 0; j-- {
		if has(contrastBefore, t[j]) {
			return true
		}
	}
	return false
}

var complaintWords = set(
	"broken", "fails", "failing", "failed", "fail", "buggy", "useless", "worse", "worst", "crashed",
	"crashing", "crash", "garbage", "trash", "terrible", "awful", "horrible", "sucks", "suck",
	"unusable", "wrong", "bug", "bugs", "error", "errors", "regression", "regressions", "broke",
	"ruined", "messed", "slow", "ugly", "annoying", "bad", "poor", "disappointing", "disappointed",
	"missing", "lost", "deleted", "stuck", "hangs", "frozen", "laggy", "confusing", "hate", "hated",
)

var rescueAnywhere = rescueVerbs

func containsSpan(t, phrase []string) int {
	s := spanStarts(t, phrase)
	if len(s) == 0 {
		return -1
	}
	return s[0]
}

// guardNullified reports sarcasm or complaint patterns that cancel praise.
func guardNullified(infos []tokenInfo) bool {
	if passiveAggressive(infos) {
		return true
	}
	t := make([]string, len(infos))
	for i := range infos {
		t[i] = infos[i].text
	}
	n := len(t)
	if n == 0 {
		return false
	}
	for _, w := range t {
		if has(sarcasmMarkers, w) {
			return true
		}
	}
	for _, p := range dismissivePhrases {
		if containsSpan(t, p) >= 0 {
			// "oh great" / "just great" are sarcastic only when they open the
			// message or are followed by a complaint; "oh great, thanks" is warm.
			if p[0] == "oh" || p[0] == "just" {
				at := containsSpan(t, p)
				if at != 0 {
					continue
				}
				if n == len(p) || followedByComplaint(t, len(p)) || endsWithNot(t) {
					return true
				}
				continue
			}
			// "real genius" and "a real genius" both read as sarcastic.
			return true
		}
	}
	for _, p := range dismissiveSuffixes {
		if isSuffix(t, p) {
			return true
		}
	}
	// Trailing "not": "great, not", "this is great... not".
	if endsWithNot(t) {
		return true
	}
	// Opener sarcasm: "sure, great", "yeah right", "meh great", "ugh great".
	if n >= 2 && has(complaintOpeners, t[0]) && infos[0].endsClause {
		if t[0] != "wow" && t[0] != "yay" && t[0] != "ok" && t[0] != "okay" && t[0] != "well" {
			return true
		}
	}
	if n >= 2 && (t[0] == "sure" || t[0] == "yeah" || t[0] == "meh" || t[0] == "ugh" || t[0] == "whatever" || t[0] == "sigh") {
		if t[0] == "yeah" && (t[1] == "great" || t[1] == "sure") && n == 2 && infos[0].endsClause {
			return true
		}
		if t[0] != "yeah" {
			return true
		}
	}
	// "great, another bug"
	for i := 0; i+1 < n; i++ {
		if t[i] == "another" && has(defectNouns, t[i+1]) {
			return true
		}
		if t[i] == "more" && has(defectNouns, t[i+1]) && i > 0 && (t[i-1] == "and" || infos[i-1].endsClause) {
			return true
		}
	}
	// Complaint after praise without a rescue verb: "wonderful, now it's broken".
	if complaintAfterPraise(infos) {
		return true
	}
	// Negated opinion: "i don't think this is great", "i don't like it".
	for i := 0; i+1 < n; i++ {
		if t[i] == "don't" || t[i] == "dont" || t[i] == "do" && t[i+1] == "not" || t[i] == "didn't" || t[i] == "didnt" || t[i] == "cannot" || t[i] == "can't" || t[i] == "cant" {
			j := i + 1
			if t[i] == "do" {
				j = i + 2
			}
			if tok(t, j) == "say" && tok(t, j+1) != "enough" {
				return true // "can't say it's great", "i can't say this is amazing"
			}
			switch tok(t, j) {
			case "think", "like", "love", "see", "feel", "believe", "agree", "want", "care":
				if t[i] == "can't" || t[i] == "cant" || t[i] == "cannot" {
					if tok(t, j) == "believe" {
						continue // "can't believe how great"
					}
				}
				return true
			}
		}
	}
	return false
}

func endsWithNot(t []string) bool {
	if len(t) < 2 {
		return false
	}
	return t[len(t)-1] == "not" || t[len(t)-1] == "n't"
}

func followedByComplaint(t []string, from int) bool {
	for i := from; i < len(t); i++ {
		if has(complaintWords, t[i]) || t[i] == "another" {
			return true
		}
	}
	return false
}

var complaintSignals = set("still", "again", "now", "yet", "unfortunately", "sadly", "alas")
var stateVerbs = set("is", "it's", "its", "was", "are", "were", "it", "this", "that's", "be", "been", "got", "gets", "keeps", "kept", "looks", "seems", "feels", "has", "have")
var removalWords = set("gone", "fixed", "removed", "faster", "better", "resolved", "closed", "solved", "eliminated", "cleaned", "no", "zero", "without", "fewer", "less")

// complaintAfterPraise reports a defect stated after praise, such as
// "wonderful, now it's broken" or "amazing, still broken". Technical nouns
// ("great error handling", "nice work on the bug fix") are not complaints
// unless a state signal ("still", "again", "is", "it's") marks them as one.
func complaintAfterPraise(infos []tokenInfo) bool {
	t := make([]string, len(infos))
	for i := range infos {
		t[i] = infos[i].text
	}
	for i, w := range t {
		if i == 0 {
			continue
		}
		bad := has(complaintWords, w)
		bigram := false
		if !bad && i+1 < len(t) {
			pair := [2]string{w, t[i+1]}
			for _, bg := range defectBigrams {
				if pair == bg {
					bad, bigram = true, true
				}
			}
		}
		if !bad {
			continue
		}
		if _, ok := litotesPairs[[2]string{t[i-1], w}]; ok {
			continue
		}
		if mildCritiqueAfterContrast(t, i) {
			continue
		}
		if t[i-1] == "no" || t[i-1] == "not" || t[i-1] == "without" || t[i-1] == "never" || t[i-1] == "zero" {
			continue
		}
		// Removed or resolved problems are praise: "the ugly CSS is gone".
		removed := false
		for j := i + 1; j < len(t) && j <= i+3; j++ {
			if has(removalWords, t[j]) {
				removed = true
			}
		}
		if removed {
			continue
		}
		rescued := false
		for j := 0; j < len(t); j++ {
			if j != i && has(rescueAnywhere, t[j]) {
				rescued = true
				break
			}
		}
		if rescued {
			continue
		}
		signaled := bigram || has(blameVerbs, w)
		for j := i - 1; j >= 0 && j >= i-3; j-- {
			if has(complaintSignals, t[j]) || has(stateVerbs, t[j]) {
				signaled = true
			}
		}
		if infos[i-1].endsClause && (has(defectWords, w) || w == "broke" || w == "bad" || w == "wrong") {
			signaled = true
		}
		if signaled {
			return true
		}
	}
	return false
}
