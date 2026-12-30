package positive

import (
	"strings"
	"unicode"
)

// Expanded praise: token canonicalization (curly apostrophes, stretched
// letters, common typos, glued emoji), a curated combo grammar, and extra
// sarcasm and complaint guards. Every rule is mirrored in
// registry/src/positive.js and checked by registry/test/parity.mjs.

func set(words ...string) map[string]struct{} {
	m := make(map[string]struct{}, len(words))
	for _, w := range words {
		m[w] = struct{}{}
	}
	return m
}

func has(m map[string]struct{}, w string) bool {
	_, ok := m[w]
	return ok
}

// ---------------------------------------------------------------- vocabulary

// strongAdj are clearly positive quality words.
var strongAdj = set(
	"great", "excellent", "amazing", "awesome", "fantastic", "brilliant", "wonderful", "superb",
	"outstanding", "incredible", "phenomenal", "magnificent", "marvelous", "marvellous", "splendid",
	"terrific", "fabulous", "stellar", "exceptional", "remarkable", "extraordinary", "impressive",
	"perfect", "flawless", "beautiful", "gorgeous", "lovely", "legendary", "epic", "glorious",
	"spectacular", "sensational", "stupendous", "tremendous", "masterful", "elegant", "seamless",
	"polished", "impeccable", "immaculate", "pristine", "exquisite", "sublime", "delightful",
	"admirable", "smashing", "nifty", "splendiferous", "fantabulous", "breathtaking", "unreal",
	"fab", "grand", "divine", "heavenly", "majestic", "top-notch", "topnotch", "first-rate",
	"first-class", "world-class", "mind-blowing", "mindblowing", "jaw-dropping", "awe-inspiring",
	"beautiful", "bravo", "perfect", "ace", "lovely", "sweet", "legendary",
)

// mildAdj are positive only when intensified or inside a richer phrase.
var mildAdj = set(
	"good", "cool", "nice", "solid", "fine", "neat", "decent", "slick", "clean", "sharp", "smooth",
	"clever", "smart", "helpful", "useful", "handy", "clear", "tidy", "snazzy", "crisp", "fresh",
)

// slangAdj are informal praise words that count only inside a praise frame.
var slangAdj = set(
	"sick", "fire", "lit", "dope", "killer", "dank", "goated", "cracked", "based", "rad", "tubular",
	"groovy", "bussin", "poggers", "savage", "filthy", "clutch", "tight", "badass", "kickass",
)

var intensifiers = set(
	"so", "very", "really", "super", "extremely", "incredibly", "absolutely", "truly", "totally",
	"quite", "pretty", "ultra", "mega", "insanely", "ridiculously", "remarkably", "exceptionally",
	"especially", "particularly", "amazingly", "mighty", "real", "seriously", "genuinely",
	"honestly", "simply", "wicked", "crazy", "mad", "hella", "proper", "too",
)

var identityNouns = set(
	"rockstar", "rockstars", "rock-star", "legend", "legends", "genius", "geniuses", "wizard",
	"wizards", "hero", "heroes", "star", "superstar", "superstars", "beast", "mvp", "gem",
	"lifesaver", "life-saver", "champion", "champ", "goat", "ace", "pro", "master", "maestro",
	"icon", "boss", "king", "queen", "treasure", "angel", "saint", "magician", "ninja", "guru",
	"expert", "whiz", "wiz", "prodigy", "machine", "all-star", "allstar", "winner", "marvel",
	"wonder", "star", "heroine", "virtuoso", "brainiac", "einstein", "sheriff",
)

var identityStandalone = set(
	"rockstar", "legend", "genius", "superstar", "mvp", "goat", "goated", "champ", "champion", "lifesaver",
)

var praiseEmoji = set(
	"🎉", "🙌", "🔥", "❤", "👏", "💯", "⭐", "🚀", "✨", "🥳", "🎊", "👍", "💪", "🏆", "😍", "🤩",
	"💖", "💕", "💗", "💙", "💚", "💛", "🧡", "💜", "🥰", "😘", "😎", "🎂", "🍰", "✅", "🌟", "💫",
	"🫶", "😻", "🤗", "😀", "😃", "😄", "😁", "😊", "👌", "🥇", "🎈", "🍾", "🥂", "🤟", "💓", "💞",
	"💘", "💝", "♥", "🙏", "💐", "🌹", "⚡", "🌈", "🦄", "💃", "🕺", "🎶", "🌸", "😋", "🙂",
)

var gratitudeWords = set(
	"gracias", "merci", "danke", "obrigado", "obrigada", "arigato", "arigatou", "grazie",
	"dankjewel", "tack", "kiitos", "spasibo", "shukran", "dhanyavad", "dhanyavaad", "xiexie",
	"mahalo", "salamat", "dziekuje", "dzieki", "hvala", "gamsahamnida", "kamusta",
	"tysm", "tyvm", "tyty", "thanx", "thnx", "tnx", "thankies", "props", "shoutout",
)

var celebrationWords = set(
	"woohoo", "wohoo", "woo", "yay", "hooray", "hurray", "hurrah", "huzzah", "yippee", "yahoo",
	"woot", "whoopee", "eureka", "bravo", "encore",
)

// foreignPraise are non-English quality words that are praise on their own.
var foreignPraise = set(
	"genial", "estupendo", "excelente", "perfecto", "fantastico", "fantástico", "magnifico",
	"magnífico", "maravillo", "maravilloso", "bellissimo", "benissimo", "bravissimo", "wunderbar",
	"wunderbare", "fantastisch", "superbe", "magnifique", "parfait", "formidable", "fantastique",
	"génial", "ótimo", "otimo", "incrível", "incrivel", "perfeito", "maravilhoso", "sugoi",
	"subarashii", "kudos",
)

var typoMap = map[string]string{
	"awsome": "awesome", "awesom": "awesome", "awesone": "awesome", "awsum": "awesome",
	"excelent": "excellent", "exellent": "excellent", "excellant": "excellent",
	"thnaks": "thanks", "thansk": "thanks", "tnanks": "thanks", "thaks": "thanks", "tahanks": "thanks",
	"thanx": "thanks", "thnx": "thanks", "tnx": "thanks",
	"amzing": "amazing", "amazng": "amazing", "amazaing": "amazing",
	"briliant": "brilliant", "brillant": "brilliant",
	"fantastc": "fantastic",
	"beatiful": "beautiful", "beutiful": "beautiful", "beautifull": "beautiful",
	"wonderfull": "wonderful", "woderful": "wonderful",
	"incredable": "incredible", "increadible": "incredible",
	"impresive": "impressive", "oustanding": "outstanding",
	"perfet": "perfect", "perect": "perfect", "perferct": "perfect",
	"apreciate": "appreciate", "appreicate": "appreciate", "appriciate": "appreciate",
	"apreciated": "appreciated", "appreiciated": "appreciated",
	"greate": "great", "graet": "great", "gerat": "great", "gr8": "great",
	"ncie": "nice", "noice": "nice",
	"rocksatr": "rockstar", "genuis": "genius", "stelular": "stellar",
	"youre": "you're", "thankyou": "thankyou", "thanku": "thanku",
	"luv": "love", "luvs": "love",
	"epicc": "epic", "goood": "good",
}

var splitTokens = map[string][]string{
	"thankyou": {"thank", "you"},
	"thanku":   {"thank", "u"},
	"goodjob":  {"good", "job"},
	"welldone": {"well", "done"},
	"greatjob": {"great", "job"},
	"nicework": {"nice", "work"},
	"tyvm":     {"tyvm"},
}

var knownVocab = set()

func init() {
	for _, m := range []map[string]struct{}{
		strongAdj, mildAdj, slangAdj, intensifiers, identityNouns, gratitudeWords, celebrationWords, foreignPraise,
	} {
		for w := range m {
			knownVocab[w] = struct{}{}
		}
	}
	for _, w := range strings.Fields(`
		thanks thank you you're your good cool nice work job done well love loved loving it this that the
		best cheers appreciate sweet perfect awesome amazing excellent wonderful brilliant great clean solid
		congratulations congrats hooray huzzah yay woohoo lets let's go yes yeah please and for help very much
		really so too top notch spot on point bang props shoutout kudos hats off legend rockstar genius star
		hero smooth slick sharp clever smart helpful beautiful gorgeous lovely flawless impressive outstanding
		superb stellar fantastic incredible phenomenal magnificent marvelous splendid terrific fabulous
		exceptional remarkable bravo neat rad clutch goat boss ace fine ok okay sure wow lol team all everyone
		buddy mate pal dude bro man folks guys again lot bunch million ton heaps tons kindly appreciated
		grateful saved day life lifesaver fixed works working perfectly exactly needed huge big help game
		changer nailed crushed killed rocked smashed aced slayed delivered rock rocks call idea move catch
		thinking played said one stuff effort result results solution fix design code feature update release
		build test tests docs documentation app site page change changes improvement progress super genial
		gracias merci danke grazie obrigado arigato are is was were be been am i we they he she my me our us
		a an of in to with at by from as if but or not no what how who why there here now then just like
		looks look seems sound sounds feel feels made make did do does can could will would should have has
		had got get keep kept going went came come see saw seen know knew think thought want need right
		true good-looking way ways thing things time times today always ever more most much many some any
		each every other another such own same new old first last next also even still yet about over up
		down out off only both few own too very can just don should now
	`) {
		knownVocab[w] = struct{}{}
	}
}

// ---------------------------------------------------------------- canonical

func isEmojiRune(r rune) bool {
	switch {
	case r >= 0x1F000 && r <= 0x1FAFF:
		return true
	case r >= 0x2600 && r <= 0x27BF:
		return true
	case r >= 0x2B00 && r <= 0x2BFF:
		return true
	}
	return false
}

func isEmojiJoiner(r rune) bool {
	return r == 0xFE0F || r == 0xFE0E || r == 0x200D || (r >= 0x1F3FB && r <= 0x1F3FF)
}

// splitEmoji separates emoji glued to words or each other and drops variation
// selectors and skin-tone modifiers.
func splitEmoji(tok string) []string {
	var out []string
	var cur []rune
	flush := func() {
		if len(cur) > 0 {
			out = append(out, string(cur))
			cur = nil
		}
	}
	for _, r := range tok {
		if isEmojiJoiner(r) {
			continue
		}
		if isEmojiRune(r) {
			flush()
			out = append(out, string(r))
			continue
		}
		if len(cur) > 0 && isEmojiRune(cur[0]) {
			flush()
		}
		cur = append(cur, r)
	}
	flush()
	return out
}

func collapseRunsTo(tok string, keep int) string {
	rs := []rune(tok)
	var b []rune
	for i := 0; i < len(rs); {
		j := i
		for j < len(rs) && rs[j] == rs[i] {
			j++
		}
		n := j - i
		if n >= 3 && n > keep {
			n = keep
		}
		for k := 0; k < n; k++ {
			b = append(b, rs[i])
		}
		i = j
	}
	return string(b)
}

func collapseDoubles(tok string) string {
	rs := []rune(tok)
	var b []rune
	for i, r := range rs {
		if i > 0 && r == rs[i-1] && unicode.IsLetter(r) {
			continue
		}
		b = append(b, r)
	}
	return string(b)
}

func fixApostrophes(tok string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '’', '‘', 'ʼ', '`', '´':
			return '\''
		}
		return r
	}, tok)
}

func canonicalToken(tok string) string {
	tok = fixApostrophes(tok)
	if _, ok := knownVocab[tok]; ok {
		return tok
	}
	if m, ok := typoMap[tok]; ok {
		return m
	}
	for _, keep := range []int{2, 1} {
		c := collapseRunsTo(tok, keep)
		if c == tok {
			continue
		}
		if _, ok := knownVocab[c]; ok {
			return c
		}
		if m, ok := typoMap[c]; ok {
			return m
		}
	}
	if c := collapseDoubles(tok); c != tok {
		if _, ok := knownVocab[c]; ok {
			return c
		}
	}
	return tok
}

// canonicalInfos rewrites tokens for matching only. The stored norm is unchanged.
func canonicalInfos(infos []tokenInfo) []tokenInfo {
	out := make([]tokenInfo, 0, len(infos)+2)
	for _, info := range infos {
		parts := splitEmoji(info.text)
		if len(parts) == 0 {
			continue
		}
		for pi, p := range parts {
			last := pi == len(parts)-1
			p = canonicalToken(p)
			if sp, ok := splitTokens[p]; ok {
				for si, s := range sp {
					out = append(out, tokenInfo{text: s, endsClause: last && si == len(sp)-1 && info.endsClause})
				}
				continue
			}
			out = append(out, tokenInfo{text: p, endsClause: last && info.endsClause})
		}
	}
	return out
}
