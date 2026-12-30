package positive

import "strings"

const (
	punctTrim   = ".,!?;:'\"()[]{}"
	clausePunct = ",;.!?"
)

type tokenInfo struct {
	text       string
	endsClause bool
}

// litotesPairs are benign negated-negative idioms ("not bad", "not wrong",
// "no worries") whose leading negate token modifies the immediately following
// word rather than a subsequent praise phrase.
var litotesPairs = map[[2]string]struct{}{
	{"not", "bad"}:       {},
	{"not", "wrong"}:     {},
	{"not", "shabby"}:    {},
	{"not", "half"}:      {},
	{"no", "worries"}:    {},
	{"no", "problem"}:    {},
	{"no", "doubt"}:      {},
	{"nothing", "wrong"}: {},
}

// rhetoricalFrames are contiguous token prefixes/spans that turn gratitude into
// a rhetorical question rather than genuine praise.
var rhetoricalFrames = [][]string{
	{"why", "would", "i", "thank"},
	{"why", "should", "i", "thank"},
	{"who", "would", "thank"},
	{"should", "i", "say", "thanks"},
	{"should", "i", "say", "thank"},
	{"should", "i", "thank"},
	{"am", "i", "supposed", "to", "thank"},
	{"am", "i", "supposed", "to", "say", "thanks"},
	{"do", "i", "have", "to", "thank"},
	{"do", "i", "have", "to", "say", "thanks"},
}

// blameVerbs are destructive/failure actions that indicate sarcasm when they
// appear after a praise phrase without an intervening rescue/fix verb.
var blameVerbs = map[string]struct{}{
	"breaking":   {},
	"broke":      {},
	"losing":     {},
	"lost":       {},
	"deleting":   {},
	"deleted":    {},
	"destroying": {},
	"destroyed":  {},
	"ruining":    {},
	"ruined":     {},
	"wiping":     {},
	"wiped":      {},
	"crashing":   {},
	"crashed":    {},
	"corrupting": {},
	"corrupted":  {},
	"wrecking":   {},
	"wrecked":    {},
	"nuking":     {},
	"nuked":      {},
	"failing":    {},
	"failed":     {},
}

// rescueVerbs indicate the bot fixed or prevented a problem rather than causing it.
var rescueVerbs = map[string]struct{}{
	"fixing":     {},
	"fixed":      {},
	"solving":    {},
	"solved":     {},
	"preventing": {},
	"prevented":  {},
	"catching":   {},
	"caught":     {},
	"avoiding":   {},
	"avoided":    {},
	"recovering": {},
	"recovered":  {},
	"restoring":  {},
	"restored":   {},
	"debugging":  {},
	"debugged":   {},
	"finding":    {},
	"found":      {},
	"spotting":   {},
	"spotted":    {},
	"stopping":   {},
	"stopped":    {},
	"resolving":  {},
	"resolved":   {},
	"undoing":    {},
	"undid":      {},
	"saving":     {},
	"saved":      {},
}

// contrastWords introduce a contrasting clause that may carry a complaint.
var contrastWords = map[string]struct{}{
	"but":      {},
	"however":  {},
	"though":   {},
	"although": {},
	"yet":      {},
}

// defectWords are clear complaints in a contrasting clause ("thanks but this is broken").
var defectWords = map[string]struct{}{
	"broken":   {},
	"fails":    {},
	"failing":  {},
	"failed":   {},
	"buggy":    {},
	"useless":  {},
	"worse":    {},
	"crashed":  {},
	"crashing": {},
	"garbage":  {},
	"trash":    {},
	"terrible": {},
	"awful":    {},
	"horrible": {},
	"sucks":    {},
	"unusable": {},
}

var defectBigrams = [][2]string{
	{"doesn't", "work"},
	{"doesnt", "work"},
	{"not", "working"},
	{"doesn't", "build"},
	{"doesnt", "build"},
	{"not", "fixed"},
	{"still", "wrong"},
}

// Tokens splits feedback_norm on ASCII spaces and trims leading and trailing punctuation.
// An interior apostrophe is kept. Empty tokens are dropped.
func Tokens(norm string) []string {
	infos := tokenize(norm)
	if len(infos) == 0 {
		return nil
	}
	out := make([]string, len(infos))
	for i, info := range infos {
		out[i] = info.text
	}
	return out
}

func tokenize(norm string) []tokenInfo {
	if norm == "" {
		return nil
	}
	parts := strings.Split(norm, " ")
	out := make([]tokenInfo, 0, len(parts))
	for _, p := range parts {
		endsClause := hasTrailingClausePunct(p)
		trimmed := strings.Trim(p, punctTrim)
		if trimmed != "" {
			out = append(out, tokenInfo{text: trimmed, endsClause: endsClause})
		}
	}
	return out
}

func hasTrailingClausePunct(raw string) bool {
	trimmedQuotes := strings.TrimRight(raw, "'\"()[]{}")
	if trimmedQuotes == "" {
		return false
	}
	last := trimmedQuotes[len(trimmedQuotes)-1]
	return strings.IndexByte(clausePunct, last) >= 0
}

// Match applies the lexicon. A nullify phrase must be a suffix of the tokens.
// Rhetorical gratitude, sarcastic blame, and contrastive complaints are also
// nullified. An accept phrase must be a contiguous token span. The span is
// negated when either of the two tokens immediately before its first token is
// a negate token in the same clause (excluding benign litotes like "not bad").
// Any unnegated accept span awards. The empty reason means award.
func (l *Lexicon) Match(norm string) Reason {
	if l == nil {
		return ReasonNoPhrase
	}
	infos := canonicalInfos(tokenize(norm))
	tokens := make([]string, len(infos))
	for i, info := range infos {
		tokens[i] = info.text
	}
	if guardNullified(infos) {
		return ReasonNullified
	}
	for _, phrase := range l.nullify {
		if isSuffix(tokens, phrase) {
			return ReasonNullified
		}
	}
	if isRhetorical(tokens) || hasContrastiveComplaint(tokens) {
		return ReasonNullified
	}
	matched := false
	sarcastic := false
	for i := range l.accept {
		phrase := l.accept[i].tokens
		for _, start := range spanStarts(tokens, phrase) {
			if imperativePerfect(infos, start, phrase) {
				continue
			}
			matched = true
			if negatedAt(infos, start, l.negate) || leadingNegation(infos, start) {
				continue
			}
			if hasSarcasticBlame(tokens, start+len(phrase)) {
				sarcastic = true
				continue
			}
			return ""
		}
	}
	for _, sp := range comboSpans(infos) {
		matched = true
		if negatedAt(infos, sp.start, l.negate) || leadingNegation(infos, sp.start) || negatedWithin(infos, sp) {
			continue
		}
		if hasSarcasticBlame(tokens, sp.end) {
			sarcastic = true
			continue
		}
		return ""
	}
	if sarcastic {
		return ReasonNullified
	}
	if matched {
		return ReasonNegated
	}
	return ReasonNoPhrase
}

// honestyNoCap reports the idiom "no cap" ("honestly", "no lie"), whose "no"
// does not negate the praise that follows: "no cap great", "no cap you're a legend".
// leadingNegation handles a negator at the very start of a message that negates
// the praise clause right after it ("not you are the best"). Its scope ends at
// "but" or another contrast, and at the end of the clause.
func leadingNegation(infos []tokenInfo, start int) bool {
	if start <= 0 || len(infos) < 2 {
		return false
	}
	switch infos[0].text {
	case "not", "never", "hardly", "isn't", "isnt":
	default:
		return false
	}
	if _, ok := litotesPairs[[2]string{infos[0].text, infos[1].text}]; ok {
		return false
	}
	if infos[0].text == "not" && infos[1].text == "only" {
		return false
	}
	for i := 0; i < start && i < len(infos); i++ {
		if infos[i].endsClause {
			return false
		}
		switch infos[i].text {
		case "but", "however", "though", "although":
			return false
		}
	}
	return true
}

// beliefCant reports "can't believe", which expresses enthusiasm rather than negation.
func beliefCant(infos []tokenInfo, i int) bool {
	switch infos[i].text {
	case "can't", "cant", "cannot":
		return i+1 < len(infos) && infos[i+1].text == "believe"
	}
	return false
}

func honestyNoCap(infos []tokenInfo, i int) bool {
	return infos[i].text == "no" && i+1 < len(infos) && infos[i+1].text == "cap"
}

// negatedWithin reports a negate token inside a combo span ("you are not a
// rockstar" spans from "you").
func negatedWithin(infos []tokenInfo, sp span) bool {
	for i := sp.start; i < sp.end && i < len(infos); i++ {
		if _, ok := l_negateWord(infos[i].text); ok && !honestyNoCap(infos, i) && !beliefCant(infos, i) {
			return true
		}
	}
	return false
}

func l_negateWord(w string) (struct{}, bool) {
	_, ok := negateWords[w]
	return struct{}{}, ok
}

var negateWords = set(
	"not", "no", "never", "isn't", "isnt", "aren't", "arent", "don't", "dont", "cannot", "cant", "can't", "without",
	"hardly", "neither", "nor", "none", "nothing", "nobody", "nowhere", "nope", "nah", "won't", "wont",
	"wouldn't", "wouldnt", "couldn't", "couldnt", "shouldn't", "shouldnt", "didn't", "didnt",
	"doesn't", "doesnt", "hasn't", "hasnt", "haven't", "havent", "wasn't", "wasnt", "weren't",
	"werent", "ain't", "aint", "barely", "scarcely", "rarely", "mustn't", "mustnt",
)

func isSuffix(tokens, phrase []string) bool {
	if len(phrase) == 0 || len(phrase) > len(tokens) {
		return false
	}
	off := len(tokens) - len(phrase)
	for i := range phrase {
		if tokens[off+i] != phrase[i] {
			return false
		}
	}
	return true
}

func spanStarts(tokens, phrase []string) []int {
	if len(phrase) == 0 || len(phrase) > len(tokens) {
		return nil
	}
	var starts []int
	for i := 0; i+len(phrase) <= len(tokens); i++ {
		ok := true
		for j := range phrase {
			if tokens[i+j] != phrase[j] {
				ok = false
				break
			}
		}
		if ok {
			starts = append(starts, i)
		}
	}
	return starts
}

func negatedAt(infos []tokenInfo, start int, negate map[string]struct{}) bool {
	from := start - 2
	if from < 0 {
		from = 0
	}
	for i := start - 1; i >= from; i-- {
		if infos[i].endsClause {
			return false
		}
		if _, ok := negate[infos[i].text]; !ok {
			continue
		}
		if honestyNoCap(infos, i) || beliefCant(infos, i) {
			continue
		}
		if i+1 < start {
			if _, benign := litotesPairs[[2]string{infos[i].text, infos[i+1].text}]; benign {
				continue
			}
		}
		return true
	}
	return false
}

func isRhetorical(tokens []string) bool {
	for _, frame := range rhetoricalFrames {
		if len(spanStarts(tokens, frame)) > 0 {
			return true
		}
	}
	return false
}

func hasSarcasticBlame(tokens []string, after int) bool {
	end := after + 5
	if end > len(tokens) {
		end = len(tokens)
	}
	for i := after; i < end; i++ {
		if _, rescue := rescueVerbs[tokens[i]]; rescue {
			return false
		}
		if _, blame := blameVerbs[tokens[i]]; blame {
			return true
		}
	}
	return false
}

func hasDefect(rest []string) bool {
	for j, w := range rest {
		if _, defect := defectWords[w]; defect {
			return true
		}
		if j+1 < len(rest) {
			pair := [2]string{w, rest[j+1]}
			for _, bg := range defectBigrams {
				if pair == bg {
					return true
				}
			}
		}
	}
	return false
}

func hasContrastiveComplaint(tokens []string) bool {
	for i, tok := range tokens {
		if _, ok := contrastWords[tok]; ok {
			if hasDefect(tokens[i+1:]) {
				return true
			}
			continue
		}
		// Conditional sarcasm: "looks great if you like broken builds"
		if tok == "if" && i+2 < len(tokens) && tokens[i+1] == "you" {
			switch tokens[i+2] {
			case "like", "love", "enjoy", "want":
				if hasDefect(tokens[i+3:]) {
					return true
				}
			}
		}
	}
	return false
}

// perfectObjects are determiners that mark "perfect" as an imperative verb
// ("perfect the pipeline") rather than praise ("perfect!", "that's perfect").
var perfectObjects = map[string]struct{}{
	"the": {}, "this": {}, "that": {}, "these": {}, "those": {},
	"our": {}, "my": {}, "your": {}, "a": {}, "an": {},
	"his": {}, "her": {}, "their": {}, "its": {},
}

// imperativePerfect reports a bare "perfect" span used as a verb. A clause-ending
// "perfect" ("perfect! the rest...") stays praise.
func imperativePerfect(infos []tokenInfo, start int, phrase []string) bool {
	if len(phrase) != 1 || phrase[0] != "perfect" {
		return false
	}
	if start < 0 || start >= len(infos) || infos[start].endsClause {
		return false
	}
	if start+1 >= len(infos) {
		return false
	}
	_, ok := perfectObjects[infos[start+1].text]
	return ok
}
