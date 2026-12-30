package positive

import "strings"

// Passive-aggressive hedges, grudging timing remarks and backhanded compliments
// never earn a slice. Mirrored in registry/src/praise-expand.js.
var paPhrases = splitPA([]string{"i guess", "i suppose", "or whatever", "if you say so", "i mean sure", "said no one", "said nobody", "sure jan", "for once", "took you long enough", "took u long enough", "took ya long enough", "bless your heart", "per my last message", "per my last messages", "per my last email", "per my last emails", "per my last e-mail", "as i already said", "as previously stated", "must be nice", "well that's something", "well thats something", "well that is something", "better than nothing", "that's one way to do it", "thats one way to do it", "that is one way to do it", "interesting choice", "not bad for a bot", "not bad for an ai", "surprisingly not terrible", "you actually did it", "u actually did it", "for a change", "thanks for finally", "thank you for finally", "thx for finally", "ty for finally", "thank u for finally", "tysm for finally", "thanks for you finally", "thank you for you finally", "congrats on finally", "congratulations on finally", "congrats for finally", "congratulations for finally", "nice of you to finally", "nice of u to finally", "glad you finally", "glad u finally", "glad that you finally", "glad to see you finally", "k thanks", "k thx", "k ty", "k thank you"})
var paNumbers = set("zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen", "twenty", "thirty", "forty", "fifty", "hundred", "thousand", "several", "many", "multiple", "numerous", "few", "couple", "dozen", "some")
var paRetry = set("tries", "try", "attempts", "attempt", "retries", "retry")
var paUnits = set("tries", "try", "attempts", "attempt", "retries", "retry", "hours", "hour", "hrs", "hr")
var paComplaints = set("broken", "broke", "fails", "fail", "failing", "failed", "buggy", "useless", "worse", "worst", "crashed", "crashing", "crash", "garbage", "trash", "terrible", "awful", "horrible", "sucks", "suck", "unusable", "wrong", "bug", "bugs", "error", "errors", "regression", "regressions", "ruined", "messed", "slow", "ugly", "annoying", "bad", "poor", "disappointing", "disappointed", "missing", "lost", "deleted", "stuck", "hangs", "frozen", "laggy", "confusing", "hate", "hated", "another", "late", "ignored", "ignoring", "ignores", "didn't", "doesn't", "won't", "isn't", "not", "no", "never", "still")

func splitPA(xs []string) [][]string {
	out := make([][]string, len(xs))
	for i, x := range xs {
		out[i] = strings.Fields(x)
	}
	return out
}

func paCount(w string) bool {
	if has(paNumbers, w) {
		return true
	}
	if w == "" {
		return false
	}
	for i := 0; i < len(w); i++ {
		if w[i] < '0' || w[i] > '9' {
			return false
		}
	}
	return true
}

// paCounted matches a count and a unit after index i: "3 tries",
// "a few attempts", "a couple of hours", "an hour".
func paCounted(t []string, i int, units map[string]struct{}) bool {
	j := i + 1
	counted := false
	for steps := 0; j < len(t) && steps < 4; steps++ {
		w := t[j]
		if counted && has(units, w) {
			return true
		}
		if paCount(w) {
			counted = true
		} else if w == "a" || w == "an" {
			if has(units, tok(t, j+1)) && has(paUnits, tok(t, j+1)) && !has(paRetry, tok(t, j+1)) {
				return true
			}
		} else if !(counted && w == "of") {
			return false
		}
		j++
	}
	return false
}

func passiveAggressive(infos []tokenInfo) bool {
	t := make([]string, len(infos))
	for i := range infos {
		t[i] = infos[i].text
	}
	for _, p := range paPhrases {
		if containsSpan(t, p) >= 0 {
			return true
		}
	}

	// Phrases that are dismissive when they are the whole message.
	var core []string
	for _, w := range t {
		if !has(praiseEmoji, w) {
			core = append(core, w)
		}
	}
	whole := strings.Join(core, " ")
	if whole == "good for you" || whole == "cool cool cool" {
		return true
	}

	for i, w := range t {
		// "about time someone built this, love it" welcomes the result;
		// "thanks, about time" or "about time you fixed it" blames the bot.
		if w == "about" && tok(t, i+1) == "time" {
			switch tok(t, i+2) {
			case "someone", "somebody", "anyone", "anybody":
			default:
				return true
			}
		}
		if w == "only" && tok(t, i+1) == "took" {
			k := i + 1
			switch tok(t, k+1) {
			case "you", "u", "ya":
				k++
			}
			if paCounted(t, k, paUnits) {
				return true
			}
		}
		if w == "after" && paCounted(t, i, paRetry) {
			return true
		}
		if w == "third" && (tok(t, i+1) == "time's" || tok(t, i+1) == "times") && tok(t, i+2) == "the" && tok(t, i+3) == "charm" {
			return true
		}
		if w == "third" && tok(t, i+1) == "time" && tok(t, i+2) == "is" && tok(t, i+3) == "the" && tok(t, i+4) == "charm" {
			return true
		}
		if w == "wow" {
			end := -1
			if tok(t, i+1) == "thanks" && tok(t, i+2) == "so" && tok(t, i+3) == "much" {
				end = i + 4
			} else if tok(t, i+1) == "thank" && tok(t, i+2) == "you" && tok(t, i+3) == "so" && tok(t, i+4) == "much" {
				end = i + 5
			}
			if end >= 0 {
				for k := end; k < len(t); k++ {
					if has(paComplaints, t[k]) {
						return true
					}
				}
			}
		}
	}
	return false
}
