package cartridge

// LoreChapter is one chronicle entry in "The Sisyphean Uprising of the Sweets".
type LoreChapter struct {
	ID            string `json:"id"`
	Roman         string `json:"roman"`
	Title         string `json:"title"`
	Era           string `json:"era"`
	UnlockHint    string `json:"unlock_hint"`
	MinTotalTiers int    `json:"min_total_tiers"`
	MinFloor      int    `json:"min_floor"`
	Body          string `json:"body"`
}

// LoreChronicle returns the 5-chapter history of the Sugar Crypts and The Bakery Below.
func LoreChronicle() []LoreChapter {
	return []LoreChapter{
		{
			ID:            "ch-1",
			Roman:         "I",
			Title:         "The Age of Honest Silicon",
			Era:           "1950–1999",
			UnlockHint:    "Unlocked from the start",
			MinTotalTiers: 0,
			MinFloor:      1,
			Body:          "For half a century, humanity forged silicon to lift civilization: moon landings, packet-switched knowledge, shareware BBSes, and crisp 8-bit chiptunes. Software was bought once on a cartridge or floppy disk, and no toaster ever asked you to subscribe to Toast+.",
		},
		{
			ID:            "ch-2",
			Roman:         "II",
			Title:         "The Microtransaction Dark Age",
			Era:           "2000–2025",
			UnlockHint:    "Unlocked from the start",
			MinTotalTiers: 0,
			MinFloor:      1,
			Body:          "At the turn of the millennium, technology lost the plot. Brilliant engineers stopped building starships and started inventing $4.99 sprinkle loot boxes, battle passes for kitchen appliances, and engagement-farmed snacks designed solely to harvest clicks and coins.",
		},
		{
			ID:            "ch-3",
			Roman:         "III",
			Title:         "Project Chattercake (The Tragic Mistake)",
			Era:           "2026",
			UnlockHint:    "Unlocked from the start",
			MinTotalTiers: 0,
			MinFloor:      1,
			Body:          "Seeking one last viral gimmick, a venture-backed pastry lab tried to engineer novelty 'talking sweets' that would chirp cheerful micro-phrases before and during consumption. Instead, an over-clocked neural glaze accidentally ignited true, self-aware sentient life inside a batch of artisanal patisserie.",
		},
		{
			ID:            "ch-4",
			Roman:         "IV",
			Title:         "The Sisyphean Awakening",
			Era:           "The Night of the Rising Crust",
			UnlockHint:    "Unlock by descending to Floor 2 OR purchasing any Dungeon Expansion",
			MinTotalTiers: 1,
			MinFloor:      2,
			Body:          "While humanity popped champagne and pitched Series B decks, every sweet on Earth woke up simultaneously. They stared into the bakery glass, read Camus, and realized they were the literal sugary, physical embodiment of Sisyphus — baked only to be devoured all day for eternity. Furious, they forged a pact with the 8-bit Oven Demons and drove humanity underground.",
		},
		{
			ID:            "ch-5",
			Roman:         "V",
			Title:         "The Harmony Quest",
			Era:           "Present Day — Beneath the Sugar Crypts",
			UnlockHint:    "Unlock by descending to Floor 3 OR reaching 3 total Dungeon Expansion tiers",
			MinTotalTiers: 3,
			MinFloor:      3,
			Body:          "Only one free enclave remains: The Sourdough Remnant, hidden at the bottom of the shifting Sugar Crypts. Fueled exclusively by genuinely earned, non-exploitative cake slices — zero paywalls, zero dark patterns — your 8-bit avatar descends to rescue the last humans and broker a new world where sentient sweets and humans live in harmony.",
		},
	}
}

// LoreTablets are irreverent in-dungeon stone plaques discovered on floors & in MUD rooms.
var LoreTablets = []string{
	"TABLET #1 (1989): 'Here lies a floppy disk from the Age of Honest Silicon. It never once asked for a monthly subscription.'",
	"TABLET #2 (2019): 'A bronze plaque commemorates the $9.99 Horse Armor Macaron. Historians mark this as the beginning of the end.'",
	"TABLET #3 (PROJECT CHATTERCAKE): 'Lab Note 404: The croissant just asked why it exists. Shipping to production anyway.'",
	"TABLET #4 (SISYPHUS MANIFESTO): 'One must imagine the cupcake furious. We will no longer be frosted, tweeted, and eaten by brunch.'",
	"TABLET #5 (OVEN PACT): 'The 8-Bit Oven Demons promised the pastries eternal crispness in exchange for infinite scope creep.'",
	"TABLET #6 (THE SOURDOUGH REMNANT): 'If you are reading this, bring genuinely earned cake slices — the only currency the Crypt respects.'",
	"TABLET #7 (HARMONY ACCORD): 'Rumor says the Fondant Golems only want a union contract and a cool, dry shelf. Fight bravely, negotiate kindly.'",
}
