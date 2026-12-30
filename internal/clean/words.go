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

	// Harassment aimed at the bot, sometimes mixed with praise ("thanks shithead").
	"shithead", "shitheads", "jackass", "jackasses", "asshat", "asshats", "douche",
	"douchebag", "douchebags", "scumbag", "scumbags", "prick", "pricks", "dipshit",
	"bullshit", "wtf", "stfu", "imbecile", "imbeciles", "cretin", "dimwit", "dunce",
	"twit", "nitwit", "numbskull", "bonehead", "scammer",

	// Profanity, slurs and sexual terms from the shared public name wordlist
	// (shared/name-wordlist.json, LDNOOBW, CC-BY-4.0), so praise sent straight to
	// the public registry is refused the same way as on the local bakery.
	"2g1c", "anal", "anilingus", "anus", "apeshit", "arsehole", "assmunch", "autoerotic", "bangbros", "bangbus",
	"bareback", "barenaked", "bastardo", "bbw", "bdsm", "beaner", "beaners", "beastiality", "bestiality", "bimbos",
	"blowjob", "blumpkin", "boner", "boob", "boobs", "bukkake", "bulldyke", "bunghole", "buttcheeks", "butthole",
	"camgirl", "camslut", "camwhore", "carpetmuncher", "circlejerk", "clit", "clitoris", "clusterfuck", "cock", "cocks",
	"cocksucker", "coon", "coons", "cornhole", "creampie", "cum", "cumming", "cumshot", "cumshots", "cunnilingus",
	"darkie", "daterape", "deepthroat", "dildo", "dingleberries", "dingleberry", "doggiestyle", "doggystyle", "dominatrix", "ejaculation",
	"eunuch", "fatass", "fck", "fecal", "fellatio", "fingerbang", "fingering", "fisting", "footjob", "frotting",
	"fuckface", "fuckhead", "fuckin", "fucktards", "fudgepacker", "fuk", "gangbang", "genitals", "goatcx", "goatse",
	"goodpoop", "grope", "gspot", "handjob", "hitler", "homoerotic", "honkey", "hooker", "horny", "humping",
	"incest", "jailbait", "jigaboo", "jiggaboo", "jiggerboo", "jizz", "juggs", "kkk", "livesex", "masturbate",
	"masturbating", "masturbation", "milf", "molest", "molester", "motherfucker", "motherfucking", "muffdiving", "nambla", "nazi",
	"nazis", "negro", "neonazi", "nimphomania", "nipple", "nipples", "nutten", "nympho", "nymphomania", "octopussy",
	"orgasm", "orgy", "paedo", "paedophile", "paki", "pedo", "pedobear", "pedophile", "pegging", "penis",
	"pikey", "pissing", "pisspig", "poopchute", "pornography", "pubes", "punany", "pussy", "queef", "quim",
	"raghead", "rape", "raping", "rapist", "rectum", "rimjob", "rimming", "sadism", "scat", "schlong",
	"scissoring", "semen", "sexcam", "sexo", "shemale", "shitblimp", "skeet", "slanteye", "smut", "snatch",
	"snowballing", "sodomize", "sodomy", "splooge", "spooge", "spunk", "strapon", "swastika", "threesome", "thumbzilla",
	"tosser", "towelhead", "tranny", "tribadism", "tubgirl", "twink", "upskirt", "vagina", "vibrator", "voyeur",
	"voyeurweb", "voyuer", "vulva", "wank", "wetback", "worldsex", "xxx",
}
