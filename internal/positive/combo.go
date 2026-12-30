package positive

// Combo grammar and guard rules for expanded praise.

type span struct {
	start int
	end   int // exclusive
}

func tok(t []string, i int) string {
	if i < 0 || i >= len(t) {
		return ""
	}
	return t[i]
}

var subjects = set("you", "u", "ya", "ye", "thou")
var copulas = set("are", "r", "re", "were", "was", "is", "be", "been", "remain", "rock")
var articles = set("a", "an", "the", "one", "such")
var identityMods = set(
	"absolute", "total", "real", "true", "complete", "proper", "actual", "certified", "utter",
	"bona-fide", "bonafide", "genuine", "pure", "living", "regular", "straight", "damn", "freaking",
	"bloody", "goddamn", "flippin", "flipping", "friggin", "bloomin",
)

// nounPhraseStart walks back over articles and identity modifiers before a noun
// at index i and returns the index where the noun phrase begins.
func nounPhraseStart(t []string, i int) int {
	j := i
	for j > 0 {
		p := t[j-1]
		if has(articles, p) || has(identityMods, p) || has(intensifiers, p) {
			j--
			continue
		}
		break
	}
	return j
}

// comboSpans finds praise spans produced by the curated combo grammar.
func comboSpans(infos []tokenInfo) []span {
	t := make([]string, len(infos))
	for i := range infos {
		t[i] = infos[i].text
	}
	n := len(t)
	var out []span
	add := func(s, e int) { out = append(out, span{s, e}) }

	for i := 0; i < n; i++ {
		w := t[i]
		prev := tok(t, i-1)
		next := tok(t, i+1)

		// Identity nouns: "you are a rockstar", "absolute legend", "what a legend", "legend!"
		if has(identityNouns, w) {
			np := nounPhraseStart(t, i)
			framed := false
			start := np
			if np > 0 {
				p := t[np-1]
				switch {
				case has(copulas, p) && np > 1 && has(subjects, t[np-2]):
					framed, start = true, np-2
				case p == "you're" || p == "ur" || p == "yer" || p == "youre":
					framed, start = true, np-1
				case has(subjects, p) && w != "boss" && w != "king" && w != "queen" && w != "machine":
					// "you legend", "you star", "you beauty"
					framed, start = true, np-1
				case p == "what" && np < i:
					framed, start = true, np-1
				case p == "my" || p == "our":
					framed, start = true, np-1
				}
			}
			if !framed && np < i && np == 0 {
				// "absolute legend", "total rockstar": an identity modifier leads.
				if has(identityMods, t[np]) {
					framed, start = true, np
				}
			}
			if !framed && np == i && i == 0 && i == n-1 && has(identityStandalone, w) {
				framed, start = true, i
			}
			// "legend!" as the only content word, possibly with address: "legend, mate"
			if !framed && has(identityStandalone, w) && onlyFillersAround(t, i, i+1) {
				framed, start = true, i
			}
			if framed {
				add(start, i+1)
			}
		}

		// Negated identity: "you're not a rockstar", "you aren't a legend", "you are no genius".
		if has(identityNouns, w) {
			np := nounPhraseStart(t, i)
			k := np
			neg := false
			for k > 0 && (t[k-1] == "not" || t[k-1] == "aren't" || t[k-1] == "arent" || t[k-1] == "no" || t[k-1] == "never" || t[k-1] == "hardly" || t[k-1] == "barely") {
				neg = true
				k--
			}
			if neg {
				add(k, i+1)
			}
		}
		if (w == "rock" && next == "star") || (w == "rock-star") {
			if w == "rock" {
				np := nounPhraseStart(t, i)
				if np > 0 && (t[np-1] == "you're" || t[np-1] == "ur" || (has(copulas, t[np-1]) && np > 1 && has(subjects, t[np-2])) || t[np-1] == "a") {
					add(np, i+2)
				}
			}
		}
		if w == "best" && (next == "bot" || prev == "you're" || prev == "ur" || (prev == "are" && i > 1 && has(subjects, t[i-2]))) {
			add(i, i+1)
		}
		if (w == "you're" || w == "ur") && next == "good" {
			add(i, i+2)
		}
		if has(subjects, w) && (next == "are" || next == "r") && tok(t, i+2) == "good" {
			add(i, i+3)
		}
		if (w == "that" || w == "this" || w == "it") && (next == "rocks" || next == "slaps") {
			add(i, i+2)
		}
		if (w == "done" || next == "done") && (w == "beautifully" || w == "perfectly" || w == "brilliantly" || w == "wonderfully" || w == "masterfully" || w == "excellently" || w == "nicely" || w == "superbly" || w == "splendidly" || w == "magnificently" || w == "flawlessly" || w == "skillfully") {
			add(i, i+2)
		}
		if (w == "genius" || w == "brilliant" || w == "great" || w == "smart" || w == "clever" || w == "inspired" || w == "excellent") && (next == "move" || next == "idea" || next == "thinking" || next == "solution" || next == "call" || next == "catch" || next == "find" || next == "fix") {
			add(i, i+2)
		}
		if w == "iconic" || w == "inspired" && next == "" {
			if w == "iconic" {
				add(i, i+1)
			}
		}
		if (w == "five" || w == "5") && next == "stars" || w == "gold" && next == "star" {
			add(i, i+2)
		}
		if w == "salute" || w == "deserved" && prev == "well" || w == "earned" && next == "it" {
			add(i, i+1)
		}
		if w == "proud" && (prev == "so" || prev == "very" || prev == "really" || prev == "super") {
			add(i-1, i+1)
		}
		if (w == "vielen" && next == "dank") || w == "dankeschön" || w == "dankeschoen" || w == "danke" {
			add(i, i+1)
		}
		if w == "ta" && (i == 0 || next == "much" || next == "very") {
			add(i, i+1)
		}
		if (w == "great" || w == "nice" || w == "good" || w == "awesome" || w == "excellent") && (next == "question" || next == "news" || next == "find" || next == "progress" || next == "effort" || next == "stuff" || next == "results" || next == "result") {
			add(i, i+2)
		}
		if (w == "great" || w == "good" || w == "nice") && next == "to" && (tok(t, i+2) == "hear" || tok(t, i+2) == "see") {
			add(i, i+3)
		}
		if w == "glad" && (next == "to" || next == "you") {
			add(i, i+1)
		}
		if w == "insane" || w == "crazy" || w == "wicked" || w == "unreal" || w == "cracked" {
			if next == "work" || next == "job" || next == "good" || next == "skills" || prev == "that's" || prev == "it's" || (prev == "is" && i > 1 && (t[i-2] == "that" || t[i-2] == "this")) || (w == "cracked" && (prev == "you're" || prev == "are")) {
				add(i, i+1)
			}
		}
		if (w == "you're" || w == "you") && (next == "the" || next == "da") && tok(t, i+2) == "man" {
			add(i, i+3)
		}
		if w == "one" && next == "of" && tok(t, i+2) == "a" && tok(t, i+3) == "kind" {
			add(i, i+4)
		}
		if w == "legend" && next == "status" || w == "legendary" {
			add(i, i+1)
		}
		if (w == "a" || w == "an") && has(identityStandalone, next) && i == 0 {
			add(i, i+2)
		}
		if w == "absolute" && next == "unit" {
			add(i, i+2)
		}
		if w == "you" && next == "beauty" {
			add(i, i+2)
		}
		if w == "fair" && next == "point" {
			add(i, i+2)
		}
		if w == "sharp" && next == "eye" {
			add(i, i+2)
		}

		// "you're the best", "you da best", "the best", "best bot"
		if w == "best" {
			if prev == "the" || prev == "da" || prev == "my" {
				add(i-1, i+1)
			} else if i == 0 && n == 1 {
				add(i, i+1)
			}
		}

		// "you rock", "you crushed it", "you nailed it", "you killed it", "you rock!"
		if has(subjects, w) || w == "ya" {
			switch next {
			case "rock", "rocks", "rocked":
				add(i, i+2)
			case "rule", "rules":
				add(i, i+2)
			}
		}
		switch w {
		case "crushed", "nailed", "killed", "rocked", "smashed", "aced", "slayed", "dominated", "delivered", "shined", "shone", "excelled":
			if next == "it" {
				add(i, i+2)
			}
		}
		if (w == "did" || w == "done") && (next == "great" || next == "amazing" || next == "awesome" || next == "well" || next == "good" || next == "fantastic" || next == "wonderful" || next == "brilliant" || next == "excellent" || next == "beautifully" || next == "splendidly" || next == "marvelously" || next == "superbly" || next == "perfectly" || next == "incredible") {
			add(i, i+2)
		}

		// Intensifier + mild adjective: "so good", "really cool", "very nice".
		if has(mildAdj, w) && has(intensifiers, prev) && prev != "too" {
			add(i-1, i+1)
		}
		// Intensifier + strong adjective is already covered by the adjective itself.

		// Slang in praise frames.
		if has(slangAdj, w) || w == "beast" {
			framed := false
			start := i
			switch prev {
			case "so", "pretty", "really", "very", "super", "absolutely", "totally", "hella", "mad", "crazy", "straight", "pure":
				framed, start = true, i-1
			case "is", "was", "looks", "looked", "sounds", "feels", "seems", "are":
				framed = true
				start = i - 1
				if i-2 >= 0 && (t[i-2] == "that" || t[i-2] == "this" || t[i-2] == "it" || has(subjects, t[i-2])) {
					start = i - 2
				}
			case "that's", "it's", "this's", "thats", "youre", "you're":
				framed, start = true, i-1
			}
			switch next {
			case "work", "job", "stuff", "feature", "features", "skills", "skill", "design", "code", "fix",
				"move", "solution", "idea", "build", "update", "release", "ui", "app", "site", "mode",
				"results", "result", "play", "shot", "find", "catch", "demo", "implementation", "refactor":
				if w != "beast" {
					framed, start = true, i
				}
			}
			if w == "beast" && (prev == "a" || prev == "an" || prev == "absolute") {
				// handled by identity nouns
			}
			if w == "beast" && next == "mode" && prev != "beast" {
				if prev == "in" || prev == "" {
					framed, start = true, i
				}
			}
			if (w == "fire" || w == "lit" || w == "dope") && i == 0 && onlyFillersAround(t, i, i+1) {
				framed, start = true, i
			}
			if w == "slaps" && onlyFillersAround(t, i, i+1) {
				framed, start = true, i
			}
			if framed {
				add(start, i+1)
			}
		}

		// Standalone slang praise: "slaps", "rad!", "tubular".
		if (w == "slaps" || w == "rad" || w == "tubular") && onlyFillersAround(t, i, i+1) {
			add(i, i+1)
		}

		// Quality phrases.
		switch w {
		case "chef's", "chefs":
			if next == "kiss" {
				add(i, i+2)
			}
		case "top":
			if next == "notch" || next == "tier" || next == "quality" || next == "marks" || next == "drawer" || next == "shelf" || next == "class" {
				add(i, i+2)
			}
			if i == 0 && n == 1 {
				add(i, i+1)
			}
		case "spot":
			if next == "on" {
				add(i, i+2)
			}
		case "bang":
			if next == "on" {
				add(i, i+2)
			}
		case "on":
			if next == "point" && (prev == "is" || prev == "was" || prev == "looks" || prev == "" || prev == "that's" || prev == "it's" || infos[i-1].endsClause || i == 0) {
				add(i, i+2)
			}
			if next == "fire" || next == "point!" {
				add(i, i+2)
			}
		case "10/10", "100/100", "5/5", "11/10", "12/10", "a+", "a++", "a*", "💯/💯":
			add(i, i+1)
		case "exactly":
			if next == "what" || next == "right" || next == "perfect" {
				add(i, i+1)
			}
		case "works":
			if next == "perfectly" || next == "great" || next == "beautifully" || next == "flawlessly" || next == "wonderfully" || next == "like" && tok(t, i+2) == "a" && tok(t, i+3) == "charm" || next == "now" {
				if next == "now" {
					break
				}
				add(i, i+2)
			}
		case "fixed":
			if next == "it" && (prev == "that" || prev == "this" || prev == "you" || prev == "") {
				add(i, i+2)
			}
		case "help":
			// not praise by itself
		}
		if (w == "huge" || w == "big" || w == "massive" || w == "great" || w == "enormous" || w == "major" || w == "real" || w == "super" || w == "tremendous" || w == "immense" || w == "giant") && (next == "help" || next == "relief") {
			add(i, i+2)
		}
		if (w == "game" || w == "life") && (next == "changer" || next == "saver") {
			if w == "life" && next == "changer" {
				continue
			}
			if w == "game" && next == "saver" {
				continue
			}
			add(i, i+2)
		}
		if w == "life-saver" || w == "game-changer" || w == "lifesaver" {
			add(i, i+1)
		}
		if w == "life" && next == "saver" {
			add(i, i+2)
		}

		// Celebration.
		if w == "let's" || w == "lets" {
			if next == "go" || next == "goo" {
				add(i, i+2)
			}
		}
		// Bare "yay" is as ambiguous as bare "wow" ("yay, another bug"), so it
		// only counts alongside other words; "yay!" alone does not award.
		if has(celebrationWords, w) && !(w == "yay" && onlyFillersAround(t, i, i+1) && !hasOtherCelebration(t, i)) {
			add(i, i+1)
		}
		if has(praiseEmoji, w) {
			add(i, i+1)
		}

		// Gratitude and non-English praise.
		if has(gratitudeWords, w) {
			add(i, i+1)
		}
		if has(foreignPraise, w) {
			add(i, i+1)
		}
		if w == "super" && (i == 0 && n == 1 || onlyFillersAround(t, i, i+1) || next == "helpful" || next == "useful" || next == "impressive" || next == "happy" || next == "excited" || next == "proud" || next == "pleased" || next == "thankful" || next == "grateful") {
			add(i, i+1)
		}
		if w == "bravo" || w == "brava" || w == "bravissimo" {
			add(i, i+1)
		}
		if (w == "much" || w == "many") && next == "love" {
			add(i, i+2)
		}
		if w == "love" && (next == "u" || next == "ya" || next == "you" || next == "it" || next == "this") {
			add(i, i+2)
		}
		if w == "ily" || w == "appreciate" && (next == "it" || next == "you" || next == "that" || next == "u") {
			add(i, i+1)
		}
		if w == "appreciated" && (prev == "much" || prev == "greatly" || prev == "" || prev == "very") {
			add(i, i+1)
		}
		if w == "hats" && next == "off" {
			add(i, i+2)
		}
		if w == "shout" && next == "out" {
			add(i, i+2)
		}
		if w == "thank" && (next == "goodness") {
			// not gratitude to the bot; skip
		}
		if (w == "good" || w == "nice" || w == "great" || w == "well") && next == "bot" {
			add(i, i+2)
		}
		if w == "cool" && next == "beans" {
			add(i, i+2)
		}
		if w == "well" && (next == "played" || next == "done") {
			add(i, i+2)
		}
		if w == "kudos" || w == "chapeau" {
			add(i, i+1)
		}
		// "can't say enough good things": enthusiastic praise.
		if w == "good" && next == "things" && i >= 3 && tok(t, i-1) == "enough" && tok(t, i-2) == "say" &&
			(tok(t, i-3) == "can't" || tok(t, i-3) == "cant" || tok(t, i-3) == "cannot") {
			add(i, i+2)
		}
		if w == "respect" && (prev == "" || prev == "much" || prev == "big" || i == 0) && n <= 3 {
			add(i, i+1)
		}
		if (w == "big" || w == "huge" || w == "massive" || w == "major") && next == "w" {
			add(i, i+2)
		}
		if (w == "nailed" || w == "crushed" || w == "killed") && next != "it" && next == "" {
			add(i, i+1)
		}
		// "goat" / "the goat" count only as short praise: "goat", "the GOAT",
		// "you're the goat". "the goat escaped" is about an animal.
		if w == "goated" {
			add(i, i+1)
		}
		if w == "goat" {
			gs := i
			if prev == "the" || prev == "a" {
				gs = i - 1
			}
			if goatShortPraise(t, gs, i+1) {
				add(gs, i+1)
			}
		}
		if w == "slay" || w == "slayed" && next == "" {
			if w == "slay" && (i == 0 && n == 1 || prev == "you" || next == "queen" || next == "king") {
				add(i, i+1)
			}
		}
		if w == "ate" && next == "" && prev == "you" {
			add(i-1, i+1)
		}
		if w == "masterpiece" || w == "perfection" || w == "beautiful!" {
			add(i, i+1)
		}
		if w == "smooth" && (next == "work" || next == "job" || onlyFillersAround(t, i, i+1)) {
			add(i, i+2)
		}
		if (w == "slick" || w == "clean" || w == "elegant" || w == "classy" || w == "sharp") && (next == "work" || next == "job" || next == "solution" || next == "design" || next == "code" || next == "fix" || next == "implementation") {
			add(i, i+2)
		}
		if (w == "slick" || w == "elegant" || w == "classy") && (i == 0 && onlyFillersAround(t, i, i+1)) {
			add(i, i+1)
		}
		if (w == "slick" || w == "elegant" || w == "clean" || w == "sharp" || w == "smooth") && (prev == "so" || prev == "very" || prev == "really" || prev == "super" || prev == "looks" || prev == "is" || prev == "that's" || prev == "it's") {
			add(i-1, i+1)
		}
		if w == "flawless" || w == "magnificent" || w == "gorgeous" || w == "phenomenal" {
			add(i, i+1)
		}
		if has(strongAdj, w) && !has(lexiconStrong, w) {
			add(i, i+1)
		}
	}
	return out
}

// lexiconStrong are strong adjectives already present as single-word lexicon
// entries; they are skipped here only to keep counts tidy. Matching twice is harmless.
var lexiconStrong = set("awesome", "amazing", "perfect", "wonderful", "brilliant", "lovely", "beautiful", "marvelous", "sweet", "legendary", "excellent", "great", "nice", "fantastic", "superb", "outstanding", "terrific", "impressive", "stellar", "incredible", "phenomenal", "splendid", "solid")

var fillerWords = set(
	"oh", "wow", "hey", "yo", "ok", "okay", "well", "so", "and", "yes", "yeah", "yep", "omg", "lol",
	"haha", "hehe", "man", "dude", "buddy", "mate", "pal", "friend", "bro", "team", "folks", "guys",
	"everyone", "all", "there", "again", "bot", "dear", "my", "you", "u", "just", "really", "very",
	"indeed", "truly", "absolutely", "totally", "please", "now", "then", "also", "too", "ah", "ahh",
	"ooh", "yay", "ha", "right", "alright", "nice", "cool", "great", "awesome", "thanks", "thank",
)

// onlyFillersAround reports whether every token outside [s,e) is a filler or emoji.
func onlyFillersAround(t []string, s, e int) bool {
	for i, w := range t {
		if i >= s && i < e {
			continue
		}
		if has(fillerWords, w) || has(praiseEmoji, w) {
			continue
		}
		return false
	}
	return true
}

// goatFrame are words that may surround "goat"/"the goat" in short praise.
var goatFrame = set("you're", "youre", "ur", "yer", "are", "is", "what", "our", "an", "absolute", "total", "the", "a")

func goatShortPraise(t []string, s, e int) bool {
	for i, w := range t {
		if i >= s && i < e {
			continue
		}
		if has(fillerWords, w) || has(praiseEmoji, w) || has(goatFrame, w) || has(subjects, w) {
			continue
		}
		return false
	}
	return true
}

// hasOtherCelebration reports a celebration word other than the yay at index i.
func hasOtherCelebration(t []string, i int) bool {
	for j, w := range t {
		if j != i && w != "yay" && has(celebrationWords, w) {
			return true
		}
	}
	return false
}
