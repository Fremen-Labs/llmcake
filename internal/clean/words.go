package clean

// blocked is matched as a whole folded token. Short culinary words that are
// also real cake names are listed in allowedPhrases and removed before the check.
var blocked = map[string]struct{}{}

func init() {
	for _, w := range blockedWords {
		blocked[w] = struct{}{}
		sq := squeeze(w)
		if len(sq) >= 3 {
			squeezed[sq] = struct{}{}
		}
	}
}

var squeezed = map[string]struct{}{}

var bannedPhrases = []string{
	"kill yourself",
}

var allowedPhrases = []string{
	"better than sex",
	"spotted dick",
	"devils food",
	"devil s food",
}

var blockedWords = []string{
	"ass", "asses", "asshole", "assholes",
	"bastard", "bastards",
	"bitch", "bitches", "bitchy",
	"bollocks",
	"crap", "crappy",
	"cunt", "cunts",
	"damn", "damned", "dammit",
	"dick", "dicks", "dickhead",
	"dumb", "dumbass",
	"dyke",
	"fag", "faggot", "faggots", "fags",
	"fuck", "fucked", "fucker", "fuckers", "fucking", "fucks",
	"hell",
	"idiot", "idiots", "idiotic",
	"jerk", "jerks",
	"kike",
	"loser", "losers",
	"moron", "morons",
	"nigger", "niggers", "nigga", "niggas",
	"piss", "pissed",
	"porn", "porno",
	"retard", "retarded",
	"sex", "sexual", "sexy",
	"shit", "shits", "shitty",
	"slut", "sluts",
	"spic",
	"stupid", "stupidly",
	"twat",
	"wanker",
	"whore", "whores",
	"kys",
}
