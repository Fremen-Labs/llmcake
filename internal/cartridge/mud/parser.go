package mud

import (
	"fmt"
	"strings"
)

var canonicalVerbs = map[string]string{
	"l": "look", "look": "look",
	"scan": "scan",
	"n":    "north", "north": "north",
	"s": "south", "south": "south",
	"e": "east", "east": "east",
	"w": "west", "west": "west",
	"u": "up", "up": "up",
	"d": "down", "down": "down",
	"sc": "scavenge", "scavenge": "scavenge",
	"search": "search",
	"ex":     "examine", "exam": "examine", "examine": "examine", "inspect": "examine",
	"con": "consider", "consider": "consider",
	"k": "attack", "kill": "attack", "att": "attack", "attack": "attack", "hit": "attack",
	"guard":  "guard",
	"defend": "defend",
	"flee":   "flee", "run": "flee",
	"sneak": "sneak",
	"loot":  "loot",
	"take":  "take", "get": "take",
	"equip": "equip", "wield": "equip", "wear": "equip",
	"eq": "equipment", "equipment": "equipment",
	"use": "use", "drink": "use", "eat": "use", "cure": "use",
	"rec": "recipes", "recipes": "recipes",
	"craft":  "craft",
	"unlock": "unlock", "open": "unlock",
	"claim":     "claim",
	"barricade": "barricade", "fortify": "barricade",
	"build": "build",
	"talk":  "talk", "chat": "talk",
	"q": "quests", "quest": "quests", "quests": "quests",
	"perk": "perks", "perks": "perks",
	"rescue": "rescue", "trade": "trade", "raid": "raid",
	"supply": "supply",
	"puzzle": "puzzle", "solve": "solve",
	"broadcast": "broadcast",
	"i":         "inventory", "inv": "inventory", "inventory": "inventory",
	"st": "status", "status": "status", "score": "status",
	"avatar": "avatar",
	"cakes":  "cakes", "attribution": "cakes",
	"lore": "lore", "chronicle": "lore",
	"awards": "awards", "trophies": "awards",
	"who":      "who",
	"say":      "say",
	"graffiti": "graffiti", "write": "graffiti", "note": "graffiti",
	"skip": "skip",
	"tick": "tick",
	"?":    "help", "help": "help",
}

var suggestionVocab = []string{
	"look", "scan", "north", "south", "east", "west", "up", "down",
	"scavenge", "search", "examine", "consider", "attack", "guard", "defend",
	"flee", "sneak", "loot", "take", "equip", "equipment", "use", "cure",
	"recipes", "craft", "unlock", "claim", "barricade", "build", "talk",
	"quests", "perks", "rescue", "trade", "raid", "supply", "puzzle", "solve",
	"broadcast", "inventory", "status", "avatar", "cakes", "lore", "awards",
	"who", "say", "graffiti", "skip", "help",
}

func resolveVerb(raw string) (string, bool) {
	v, ok := canonicalVerbs[strings.ToLower(strings.TrimSpace(raw))]
	return v, ok
}

func levenshtein(a, b string) int {
	ar := []rune(a)
	br := []rune(b)
	if len(ar) == 0 {
		return len(br)
	}
	if len(br) == 0 {
		return len(ar)
	}
	prev := make([]int, len(br)+1)
	curr := make([]int, len(br)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ar); i++ {
		curr[0] = i
		for j := 1; j <= len(br); j++ {
			cost := 1
			if ar[i-1] == br[j-1] {
				cost = 0
			}
			del := prev[j] + 1
			ins := curr[j-1] + 1
			sub := prev[j-1] + cost
			best := del
			if ins < best {
				best = ins
			}
			if sub < best {
				best = sub
			}
			curr[j] = best
		}
		prev, curr = curr, prev
	}
	return prev[len(br)]
}

func suggestCommand(verb string) string {
	v := strings.ToLower(strings.TrimSpace(verb))
	if v == "" {
		return ""
	}
	best := ""
	bestDist := 3
	for _, cand := range suggestionVocab {
		d := levenshtein(v, cand)
		if d < bestDist {
			bestDist = d
			best = cand
		}
	}
	if best == "" {
		return fmt.Sprintf("Unknown command '%s'. Type 'help' for the Crumb Zero survival guide.", verb)
	}
	return fmt.Sprintf("Unknown command '%s'. Did you mean '%s'? (Type 'help' for all commands.)", verb, best)
}
