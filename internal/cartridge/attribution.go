package cartridge

import (
	"fmt"
	"hash/fnv"
	"strings"

	"llmcake/internal/catalog"
	"llmcake/internal/ledger"
)

type signatureTheme struct {
	wing       string
	relic      string
	relicDesc  string
	boss       string
	shrine     string
	consumable string
}

var iconicCakeThemes = map[string]signatureTheme{
	"black-forest": {
		wing:       "Black Forest Catacombs",
		relic:      "Kirschwasser Claymore",
		relicDesc:  "Drips dark chocolate and cherry spirits on every critical strike.",
		boss:       "Count Kirsch of the Dark Sponge",
		shrine:     "Altar of Whipped Shadows",
		consumable: "Kirsch Flask",
	},
	"devils-food": {
		wing:       "Devil's Food Foundry",
		relic:      "Ganache Blade",
		relicDesc:  "Forged in molten cocoa; deals bonus insult damage to evil sweets.",
		boss:       "Malakor the Unfrosted",
		shrine:     "Brimstone Cocoa Brazier",
		consumable: "Sinful Ganache Vial",
	},
	"pound-cake": {
		wing:       "Pound Cake Vault",
		relic:      "The Pounder",
		relicDesc:  "One pound butter, one pound sugar, one pound blunt-force trauma.",
		boss:       "Lord Densecrumb the Immovable",
		shrine:     "Golden Loaf Obelisk",
		consumable: "Heavy Butter Wedge",
	},
	"baked-alaska": {
		wing:       "Baked Alaska Glacier",
		relic:      "Torched Meringue Aegis",
		relicDesc:  "Frozen core, scorched exterior — shrugs off oven-balrog fire.",
		boss:       "Cryo-Meringue Leviathan",
		shrine:     "Frostfire Flambe Pillar",
		consumable: "Sub-Zero Scoop",
	},
	"basque-cheesecake": {
		wing:       "Basque Burnt Sanctum",
		relic:      "Caramelized Crust Cleaver",
		relicDesc:  "Intentionally burnt to perfection; cuts straight through scope creep.",
		boss:       "The Charred Custardian",
		shrine:     "San Sebastian Hearth",
		consumable: "Molten Custard Spoon",
	},
	"tiramisu": {
		wing:       "Tiramisu Sleepless Crypt",
		relic:      "Espresso Haste Boots",
		relicDesc:  "Caffeinated mascarpone treads that vibrate at 60Hz.",
		boss:       "Arch-Barista of the 3AM Deploy",
		shrine:     "Ladyfinger Espresso Font",
		consumable: "Double-Shot Elixir",
	},
	"fruitcake": {
		wing:       "Eternal Fruitcake Bastion",
		relic:      "Indestructible Fruitcake Buckler",
		relicDesc:  "Re-gifted since 1987; literally cannot be dented by demons.",
		boss:       "The Re-Gifted Behemoth",
		shrine:     "Candied Citron Monolith",
		consumable: "Rum-Soaked Ration",
	},
	"red-velvet": {
		wing:       "Crimson Velvet Keep",
		relic:      "Cream Cheese Halberd",
		relicDesc:  "Suspiciously bright red; intimidates macarons on sight.",
		boss:       "Baron Von Buttermilk",
		shrine:     "Velvet Frosting Fountain",
		consumable: "Tangy Swirl Tonic",
	},
	"carrot-cake": {
		wing:       "Spiced Carrot Warren",
		relic:      "Walnut War-Mace",
		relicDesc:  "Technically counts as a vegetable if nobody checks the frosting.",
		boss:       "The Cinnamon Bunnicula",
		shrine:     "Nutmeg Root Shrine",
		consumable: "Cream-Cheese Carrot Juice",
	},
	"cheesecake": {
		wing:       "Graham Cracker Citadel",
		relic:      "Springform Pan Shield",
		relicDesc:  "Unclips to launch high-velocity cheesecake wedges.",
		boss:       "Duke Ricotta of the Pan",
		shrine:     "Golden Graham Pedestal",
		consumable: "Berry Compote Draught",
	},
}

var (
	wingSuffixes = []string{"Catacombs", "Foundry", "Vault", "Sanctum", "Labyrinth", "Citadel", "Cellar", "Spire"}
	relicNouns   = []string{"Blade", "Spatula", "Buckler", "Scepter", "Hammer", "Whisk", "Aegis", "Cleaver"}
	bossTitles   = []string{"the Unfrosted", "of Burnt Edges", "the Overbaked", "Lord of Crumbs", "the Soggy Bottom", "Arch-Confectioner"}
	shrineNouns  = []string{"Shrine", "Altar", "Brazier", "Fountain", "Obelisk", "Hearth"}
	potionNouns  = []string{"Elixir", "Draught", "Tonic", "Glaze Vial", "Espresso Shot", "Compote Flask"}
)

// BuildAttribution deterministically maps a player's claimed cake slices into
// unique run themes, relics, bosses, shrines, and consumables.
func BuildAttribution(records []ledger.Record, cat *catalog.Catalog, seedOverride int64, hasSeed bool) (int64, []AttributedCake) {
	if len(records) == 0 {
		seed := seedOverride
		if !hasSeed {
			seed = 19890421
		}
		return seed, []AttributedCake{
			{
				SliceID:     "crumbless-0",
				Seq:         0,
				CakeID:      "crumbless-void",
				CakeName:    "The Crumbless Void",
				Origin:      "Nowhere Yet",
				Role:        "wing_theme",
				Title:       "The Crumbless Void",
				Description: "Zero slices claimed so far — go earn a compliment first, brave baker!",
				AccentColor: "#ff4d8d",
			},
			{
				SliceID:     "crumbless-1",
				Seq:         0,
				CakeID:      "crumbless-void",
				CakeName:    "Borrowed Rolling Pin",
				Origin:      "Bakery Lost & Found",
				Role:        "relic",
				Title:       "Borrowed Rolling Pin",
				Description: "A humble starter weapon until you claim real cake slices.",
				AccentColor: "#ffc82c",
			},
			{
				SliceID:     "crumbless-2",
				Seq:         0,
				CakeID:      "crumbless-void",
				CakeName:    "Malakor the Unfrosted",
				Origin:      "The Empty Plate",
				Role:        "boss",
				Title:       "Malakor the Unfrosted",
				Description: "Mocks players who arrive without a single claimed slice.",
				AccentColor: "#2ec4ff",
			},
		}
	}

	h := fnv.New64a()
	for _, rec := range records {
		_, _ = h.Write([]byte(rec.ID))
		_, _ = h.Write([]byte{0})
		_, _ = h.Write([]byte(rec.CakeID))
		_, _ = h.Write([]byte{0})
	}
	seed := int64(h.Sum64() & 0x7fffffffffffffff) // #nosec G115 -- masked to positive int64
	if hasSeed {
		seed = seedOverride
	}

	roles := []string{"wing_theme", "relic", "boss", "shrine", "consumable"}
	selected := selectDistinctSlices(records, len(roles))
	attributed := make([]AttributedCake, 0, len(roles))
	for i, role := range roles {
		rec := selected[i%len(selected)]
		var cakeMeta *catalog.Cake
		if cat != nil {
			if c, ok := cat.Get(rec.CakeID); ok {
				cp := c
				cakeMeta = &cp
			}
		}
		attributed = append(attributed, buildRoleAttribution(rec, cakeMeta, role))
	}
	return seed, attributed
}

func selectDistinctSlices(records []ledger.Record, count int) []ledger.Record {
	seen := make(map[string]bool, count)
	out := make([]ledger.Record, 0, count)
	for i := len(records) - 1; i >= 0 && len(out) < count; i-- {
		r := records[i]
		if !seen[r.CakeID] {
			seen[r.CakeID] = true
			out = append(out, r)
		}
	}
	for i := len(records) - 1; i >= 0 && len(out) < count; i-- {
		out = append(out, records[i])
	}
	return out
}

func buildRoleAttribution(rec ledger.Record, c *catalog.Cake, role string) AttributedCake {
	origin := "The Grand Bakery"
	region := ""
	accent := "#ffc82c"
	frosting := ""
	if c != nil {
		if c.Origin != "" {
			origin = c.Origin
		}
		region = c.Region
		if c.Colors.Accent != "" {
			accent = c.Colors.Accent
		}
		frosting = c.Frosting
	}
	cakeName := rec.CakeName
	if cakeName == "" && c != nil {
		cakeName = c.Name
	}
	if cakeName == "" {
		cakeName = "Mystery Sponge"
	}

	ac := AttributedCake{
		SliceID:     rec.ID,
		Seq:         rec.Seq,
		CakeID:      rec.CakeID,
		CakeName:    cakeName,
		Origin:      origin,
		Region:      region,
		Role:        role,
		AccentColor: accent,
	}

	if sig, ok := iconicCakeThemes[rec.CakeID]; ok {
		switch role {
		case "wing_theme":
			ac.Title = sig.wing
			ac.Description = fmt.Sprintf("Carved from Slice #%d (%s, %s).", rec.Seq, cakeName, origin)
		case "relic":
			ac.Title = sig.relic
			ac.Description = fmt.Sprintf("%s (Attributed to Slice #%d: %s)", sig.relicDesc, rec.Seq, cakeName)
		case "boss":
			ac.Title = sig.boss
			ac.Description = fmt.Sprintf("Spawned from the sheer sugar density of Slice #%d (%s).", rec.Seq, cakeName)
		case "shrine":
			ac.Title = sig.shrine
			ac.Description = fmt.Sprintf("Radiates the aroma of Slice #%d (%s from %s).", rec.Seq, cakeName, origin)
		case "consumable":
			ac.Title = sig.consumable
			ac.Description = fmt.Sprintf("Distilled from Slice #%d (%s). Restores HP and dignity.", rec.Seq, cakeName)
		}
		return ac
	}

	h := fnv.New32a()
	_, _ = h.Write([]byte(rec.CakeID + ":" + role))
	idx := int(h.Sum32())
	shortName := trimCakeSuffix(cakeName)
	if shortName == "" {
		shortName = cakeName
	}
	flavorNote := frosting
	if flavorNote == "" || strings.EqualFold(flavorNote, "none") {
		if c != nil && c.Base != "" && !strings.EqualFold(c.Base, "none") {
			flavorNote = c.Base
		} else {
			flavorNote = origin
		}
	}

	switch role {
	case "wing_theme":
		ac.Title = fmt.Sprintf("%s %s", shortName, wingSuffixes[idx%len(wingSuffixes)])
		ac.Description = fmt.Sprintf("Baked directly from Slice #%d (%s, %s).", rec.Seq, cakeName, origin)
	case "relic":
		ac.Title = fmt.Sprintf("%s %s", shortName, relicNouns[idx%len(relicNouns)])
		ac.Description = fmt.Sprintf("Tempered in %s (Slice #%d: %s).", flavorNote, rec.Seq, cakeName)
	case "boss":
		ac.Title = fmt.Sprintf("%s %s", shortName, bossTitles[idx%len(bossTitles)])
		ac.Description = fmt.Sprintf("Risen from Slice #%d (%s, %s) to haunt your run.", rec.Seq, cakeName, origin)
	case "shrine":
		ac.Title = fmt.Sprintf("%s of %s", shrineNouns[idx%len(shrineNouns)], shortName)
		ac.Description = fmt.Sprintf("Blessed by Slice #%d (%s from %s).", rec.Seq, cakeName, origin)
	default:
		ac.Title = fmt.Sprintf("%s %s", shortName, potionNouns[idx%len(potionNouns)])
		ac.Description = fmt.Sprintf("Bottled from Slice #%d (%s). Tastes like victory.", rec.Seq, cakeName)
	}
	return ac
}

// FindAttribution returns the first AttributedCake matching role, or a fallback.
func FindAttribution(list []AttributedCake, role string) AttributedCake {
	for _, a := range list {
		if a.Role == role {
			return a
		}
	}
	if len(list) > 0 {
		return list[0]
	}
	return AttributedCake{
		CakeName: "The Crumbless Void",
		Title:    "The Crumbless Void",
		Origin:   "Nowhere",
		Role:     role,
	}
}

func trimCakeSuffix(name string) string {
	lower := strings.ToLower(name)
	if strings.HasSuffix(lower, " cake") && len(name) > 5 {
		return strings.TrimSpace(name[:len(name)-5])
	}
	return strings.TrimSpace(name)
}
