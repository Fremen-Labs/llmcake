package mud

import (
	"fmt"
	"sort"
	"strings"
)

var slotOrder = []string{"weapon", "armor", "head", "hands", "trinket"}

func isEquippableKind(kind string) bool {
	switch kind {
	case "weapon", "armor", "head", "hands", "trinket":
		return true
	default:
		return false
	}
}

func slotLabel(slot string) string {
	switch slot {
	case "weapon":
		return "WIELDED (Weapon)"
	case "armor":
		return "TORSO   (Armor) "
	case "head":
		return "HEAD    (Helm)  "
	case "hands":
		return "HANDS   (Gloves)"
	case "trinket":
		return "TRINKET (Charm) "
	default:
		return strings.ToUpper(slot)
	}
}

func recalcStats(st *State) {
	if st.BaseATK <= 0 {
		st.BaseATK = 7 + max(0, st.Level-1)*2
	}
	if st.BaseDEF <= 0 {
		st.BaseDEF = 2 + max(0, st.Level-1)/2
	}
	if st.Equipment == nil {
		st.Equipment = map[string]RoomItem{}
	}
	atk := st.BaseATK
	def := st.BaseDEF
	for _, slot := range slotOrder {
		if it, ok := st.Equipment[slot]; ok {
			atk += it.AtkBonus
			def += it.DefBonus
		}
	}
	if hasPerk(st, "heavy-hitter") {
		atk += 3
	}
	if hasPerk(st, "night-owl") && (st.TimeOfDay == "Night" || st.TimeOfDay == "Dusk") {
		def += 2
	}
	st.ATK = atk
	st.DEF = def

	if wep, ok := st.Equipment["weapon"]; ok {
		st.EquippedWep = wep.Name
		st.EquippedWepRarity = defaultRarity(wep.Rarity)
	}
	if arm, ok := st.Equipment["armor"]; ok {
		st.EquippedArm = arm.Name
		st.EquippedArmRarity = defaultRarity(arm.Rarity)
	}
}

func defaultRarity(r string) string {
	if r == "" {
		return "common"
	}
	return r
}

func hasHeadlamp(st *State) bool {
	if h, ok := st.Equipment["head"]; ok {
		n := strings.ToLower(h.Name + " " + h.ID + " " + h.Description)
		if strings.Contains(n, "headlamp") || strings.Contains(n, "visor") || strings.Contains(n, "lantern") || strings.Contains(n, "light") {
			return true
		}
	}
	return hasPerk(st, "night-owl")
}

func handleEquipment(st *State) []string {
	recalcStats(st)
	lines := []string{
		"=== EQUIPPED SURVIVAL GEAR (5 WEAR SLOTS) ===",
	}
	for _, slot := range slotOrder {
		if it, ok := st.Equipment[slot]; ok {
			bonuses := formatItemBonuses(it)
			lines = append(lines, fmt.Sprintf("  %s : [%s] %s %s", slotLabel(slot), strings.ToUpper(defaultRarity(it.Rarity)), it.Name, bonuses))
		} else {
			lines = append(lines, fmt.Sprintf("  %s : <empty>", slotLabel(slot)))
		}
	}
	lines = append(lines, fmt.Sprintf("  TOTAL STATS: ATK %d (Base %d) · DEF %d (Base %d) · Crit Bonus +%d%%", st.ATK, st.BaseATK, st.DEF, st.BaseDEF, calcCritBonus(st)))
	return lines
}

func formatItemBonuses(it RoomItem) string {
	parts := []string{}
	if it.AtkBonus != 0 {
		parts = append(parts, fmt.Sprintf("+%d ATK", it.AtkBonus))
	}
	if it.DefBonus != 0 {
		parts = append(parts, fmt.Sprintf("+%d DEF", it.DefBonus))
	}
	if it.CritBonus != 0 {
		parts = append(parts, fmt.Sprintf("+%d%% CRIT", it.CritBonus))
	}
	if len(parts) == 0 {
		return ""
	}
	return "(" + strings.Join(parts, ", ") + ")"
}

func handleEquip(st *State, arg string) ([]string, []string) {
	foundIdx := -1
	q := strings.ToLower(strings.TrimSpace(arg))
	for i, it := range st.Inventory {
		if isEquippableKind(it.Kind) && (q == "" || strings.Contains(strings.ToLower(it.Name), q) || strings.Contains(strings.ToLower(it.Kind), q) || strings.Contains(strings.ToLower(it.ID), q)) {
			foundIdx = i
			break
		}
	}
	if foundIdx < 0 {
		return []string{"No equippable gear (weapon/armor/head/hands/trinket) matching that in your backpack."}, nil
	}
	it := st.Inventory[foundIdx]
	slot := it.Kind
	if st.Equipment == nil {
		st.Equipment = map[string]RoomItem{}
	}
	prev, hadPrev := st.Equipment[slot]
	st.Equipment[slot] = it
	st.Inventory = append(st.Inventory[:foundIdx], st.Inventory[foundIdx+1:]...)
	if hadPrev && prev.ID != "starter-pin" && prev.ID != "starter-apron" {
		st.Inventory = append(st.Inventory, prev)
	}
	recalcStats(st)
	rar := strings.ToUpper(defaultRarity(it.Rarity))
	msg := fmt.Sprintf("Equipped [%s] %s in %s slot %s -> ATK %d, DEF %d.", rar, it.Name, strings.ToUpper(slot), formatItemBonuses(it), st.ATK, st.DEF)
	if hadPrev && prev.ID != "starter-pin" && prev.ID != "starter-apron" {
		msg += fmt.Sprintf(" (%s returned to backpack.)", prev.Name)
	}
	return []string{msg}, []string{"shrine"}
}

// CraftingRecipe defines a multi-part Crumb Zero crafting chain.
type CraftingRecipe struct {
	ID         string
	Name       string
	Summary    string
	Herbs      int
	Materials  int
	Parts      map[string]int
	NeedsLab   bool
	ResultItem RoomItem
	Score      int
	IsGreat    bool
}

func craftingRecipes() []CraftingRecipe {
	return []CraftingRecipe{
		{
			ID: "antidote", Name: "Ginger Antidote", Herbs: 2, Score: 45,
			Summary: "Purges 35% Infection & restores +10 HP",
			ResultItem: RoomItem{
				ID: "crafted-antidote", Name: "Ginger Antidote", Kind: "cure", Rarity: "common",
				Heal: 10, CureAmt: 35, Description: "Freshly brewed ginger-charcoal antidote (-35% Infection, +10 HP).",
			},
		},
		{
			ID: "medkit", Name: "Field Trauma Medkit", Herbs: 2, Parts: map[string]int{"flour-sack": 1}, Score: 65,
			Summary: "Restores +28 HP & purges 40% Infection",
			ResultItem: RoomItem{
				ID: "crafted-medkit", Name: "Field Trauma Medkit", Kind: "cure", Rarity: "magic",
				Heal: 28, CureAmt: 40, Description: "Sterile bandage wrap with concentrated ginger salve (+28 HP, -40% Infection).",
			},
		},
		{
			ID: "flashbang", Name: "Sugar-Flashbang", Materials: 2, Score: 50,
			Summary: "Blasts all zombies in room for 14 dmg",
			ResultItem: RoomItem{
				ID: "crafted-flashbang", Name: "Sugar-Flashbang", Kind: "consumable", Rarity: "common",
				AtkBonus: 14, Description: "Blinds and blasts every Sweets Zombie in the room for 14 damage.",
			},
		},
		{
			ID: "headlamp", Name: "Miner's Bakery Headlamp", Parts: map[string]int{"wiring": 1, "scrap": 1}, Score: 70,
			Summary: "[HEAD] +2 DEF & pierces Rolling Blackout darkness",
			ResultItem: RoomItem{
				ID: "crafted-headlamp", Name: "Miner's Bakery Headlamp", Kind: "head", Rarity: "magic",
				DefBonus: 2, Description: "Bright LED visor wired from emergency exit signs (+2 DEF, counters Rolling Blackout).",
			},
		},
		{
			ID: "sugar-cleaver", Name: "Tempered Sugar-Glass Cleaver", Parts: map[string]int{"scrap": 2, "sugar-glass": 2}, Score: 95,
			Summary: "[WEAPON] +7 ATK, +8% Crit serrated blade",
			ResultItem: RoomItem{
				ID: "crafted-cleaver", Name: "Tempered Sugar-Glass Cleaver", Kind: "weapon", Rarity: "magic",
				AtkBonus: 7, CritBonus: 8, Description: "Razor-honed sugar-glass edge bolted to cast-iron spine (+7 ATK, +8% Crit).",
			},
		},
		{
			ID: "insulated-gloves", Name: "Oven-Coil Insulated Gauntlets", Parts: map[string]int{"scrap": 2, "oven-coil": 1}, Score: 90,
			Summary: "[HANDS] +2 ATK, +2 DEF bite-resistant gloves",
			ResultItem: RoomItem{
				ID: "crafted-gloves", Name: "Oven-Coil Insulated Gauntlets", Kind: "hands", Rarity: "magic",
				AtkBonus: 2, DefBonus: 2, Description: "Heavy baker gauntlets laced with heated oven coils (+2 ATK, +2 DEF).",
			},
		},
		{
			ID: "kevlar-vest", Name: "Flour-Sack Ballistic Vest", Parts: map[string]int{"scrap": 3, "flour-sack": 1}, Score: 100,
			Summary: "[ARMOR] +5 DEF padded impact vest",
			ResultItem: RoomItem{
				ID: "crafted-vest", Name: "Flour-Sack Ballistic Vest", Kind: "armor", Rarity: "magic",
				DefBonus: 5, Description: "Layered canvas flour sacks packed with steel plates (+5 DEF).",
			},
		},
		{
			ID: "lucky-whisk", Name: "Golden Whisk Charm", Parts: map[string]int{"oven-coil": 1, "yeast-canister": 1}, Score: 110,
			Summary: "[TRINKET] +2 ATK, +1 DEF, +10% Crit",
			ResultItem: RoomItem{
				ID: "crafted-whisk", Name: "Golden Whisk Charm", Kind: "trinket", Rarity: "magic",
				AtkBonus: 2, DefBonus: 1, CritBonus: 10, Description: "Lucky brass pastry whisk humming with starter energy (+2 ATK, +1 DEF, +10% Crit).",
			},
		},
		{
			ID: "barricade-kit", Name: "Reinforced Barricade Kit", Parts: map[string]int{"scrap": 2, "wiring": 1}, Score: 75,
			Summary: "Consumable: adds +30 DefenseHP to current safehouse",
			ResultItem: RoomItem{
				ID: "crafted-barricade-kit", Name: "Reinforced Barricade Kit", Kind: "consumable", Rarity: "magic",
				Heal: 0, DefBonus: 30, Description: "Use inside a safehouse to bolt electrified plates (+30 Safehouse DefenseHP).",
			},
		},
		{
			ID: "keycard", Name: "Bypass Keycard", Parts: map[string]int{"wiring": 2, "scrap": 1}, Score: 80,
			Summary: "Key: unlocks any sealed security door or hatch",
			ResultItem: RoomItem{
				ID: "bypass-keycard", Name: "Bypass Keycard", Kind: "key", Rarity: "magic",
				Description: "Spliced mag-stripe card that overrides locked security doors ('unlock <dir>').",
			},
		},
		{
			ID: "great-antidote", Name: "THE GREAT ANTIDOTE", Herbs: 3, Materials: 2, NeedsLab: true, Score: 600, IsGreat: true,
			Summary: "VICTORY CURE (requires Bakery Lab): cures town outbreak!",
			ResultItem: RoomItem{
				ID: "great-antidote", Name: "The Great Antidote", Kind: "cure", Rarity: "legendary",
				Heal: 25, CureAmt: 100, Description: "Legendary batch cure neutralizing the rat-poison cake craving citywide!",
			},
		},
	}
}

func formatRecipeCost(r CraftingRecipe) string {
	costs := []string{}
	if r.Herbs > 0 {
		costs = append(costs, fmt.Sprintf("%d herbs", r.Herbs))
	}
	if r.Materials > 0 {
		costs = append(costs, fmt.Sprintf("%d mats", r.Materials))
	}
	if len(r.Parts) > 0 {
		keys := make([]string, 0, len(r.Parts))
		for k := range r.Parts {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			costs = append(costs, fmt.Sprintf("%d %s", r.Parts[k], k))
		}
	}
	if r.NeedsLab {
		costs = append(costs, "bakery-lab")
	}
	return strings.Join(costs, " + ")
}

func handleRecipes(st *State) []string {
	lines := []string{
		"=== CRUMB ZERO WORKBENCH RECIPES ('craft <id>') ===",
		formatPartsInventory(st),
	}
	for _, r := range craftingRecipes() {
		can := canCraft(st, r)
		mark := "[ ]"
		if can {
			mark = "[✓]"
		}
		lines = append(lines, fmt.Sprintf("  %s %-17s (%s) — %s", mark, r.ID, formatRecipeCost(r), r.Summary))
	}
	return lines
}

func formatPartsInventory(st *State) string {
	if len(st.Parts) == 0 {
		return fmt.Sprintf("  Stockpile: %d Materials, %d Herbs | Parts: none yet (scavenge & loot corpses!)", st.Materials, st.Herbs)
	}
	keys := make([]string, 0, len(st.Parts))
	for k, v := range st.Parts {
		if v > 0 {
			keys = append(keys, fmt.Sprintf("%s:%d", k, v))
		}
	}
	sort.Strings(keys)
	if len(keys) == 0 {
		return fmt.Sprintf("  Stockpile: %d Materials, %d Herbs | Parts: none yet", st.Materials, st.Herbs)
	}
	return fmt.Sprintf("  Stockpile: %d Materials, %d Herbs | Parts: %s", st.Materials, st.Herbs, strings.Join(keys, ", "))
}

func canCraft(st *State, r CraftingRecipe) bool {
	if st.Herbs < r.Herbs || st.Materials < r.Materials {
		return false
	}
	if r.NeedsLab {
		sh, ok := st.Safehouses[st.RoomID]
		if !ok || !hasStructure(sh, "bakery-lab") {
			return false
		}
	}
	for k, need := range r.Parts {
		if st.Parts[k] < need {
			return false
		}
	}
	return true
}

func handleCraft(st *State, arg string, score *int, humanitySaved *int) ([]string, []string) {
	q := strings.ToLower(strings.TrimSpace(arg))
	if q == "" {
		return handleRecipes(st), nil
	}
	recipes := craftingRecipes()
	var chosen *CraftingRecipe
	for i := range recipes {
		if recipes[i].ID == q || strings.Contains(strings.ToLower(recipes[i].Name), q) || strings.HasPrefix(recipes[i].ID, q) {
			chosen = &recipes[i]
			break
		}
	}
	if chosen == nil {
		return []string{fmt.Sprintf("Unknown recipe '%s'. Type 'recipes' to view all crafting blueprints.", arg)}, nil
	}
	if chosen.NeedsLab {
		sh, ok := st.Safehouses[st.RoomID]
		if !ok || !hasStructure(sh, "bakery-lab") {
			return []string{"You must stand inside a safehouse with a 'bakery-lab' to synthesize THE GREAT ANTIDOTE!"}, nil
		}
	}
	if !canCraft(st, *chosen) {
		return []string{fmt.Sprintf("Missing components for %s (need: %s). %s", chosen.Name, formatRecipeCost(*chosen), formatPartsInventory(st))}, nil
	}
	st.Herbs -= chosen.Herbs
	st.Materials -= chosen.Materials
	for k, need := range chosen.Parts {
		st.Parts[k] -= need
	}
	it := chosen.ResultItem
	st.Inventory = append(st.Inventory, it)
	*score += chosen.Score

	if chosen.IsGreat {
		st.AntidoteReady = true
		st.VictoryEnding = "GREAT ANTIDOTE CURE"
		*humanitySaved++
		return []string{
			fmt.Sprintf("🧪 VICTORY [GREAT ANTIDOTE CURE]: You synthesize %s! Cinnamon-charcoal mist billows from the Bakery Lab, curing the Sweets Zombies across town! Humanity is saved! (+%d score)", it.Name, chosen.Score),
		}, []string{"level_up"}
	}
	return []string{
		fmt.Sprintf("🔧 CRAFTED [%s]: %s (+%d score)", it.Name, it.Description, chosen.Score),
	}, []string{"shrine"}
}

var craftingPartNames = []string{"scrap", "sugar-glass", "wiring", "flour-sack", "yeast-canister", "oven-coil"}

func awardRandomParts(st *State, count int, rng interface{ Intn(int) int }) []string {
	if st.Parts == nil {
		st.Parts = map[string]int{}
	}
	gained := make([]string, 0, count)
	for i := 0; i < count; i++ {
		p := craftingPartNames[rng.Intn(len(craftingPartNames))]
		st.Parts[p]++
		gained = append(gained, p)
	}
	return gained
}
