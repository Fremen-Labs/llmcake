package mud

import (
	"fmt"
	"strings"
)

func hasPerk(st *State, id string) bool {
	for _, p := range st.Perks {
		if p == id {
			return true
		}
	}
	return false
}

type perkDef struct {
	ID   string
	Name string
	Desc string
}

var allPerks = []perkDef{
	{ID: "iron-stomach", Name: "Iron Stomach", Desc: "-25% infection from zombie bites & sprays"},
	{ID: "night-owl", Name: "Night Owl", Desc: "Pierces Rolling Blackout darkness & +2 DEF at Dusk/Night"},
	{ID: "heavy-hitter", Name: "Heavy Hitter", Desc: "+3 ATK & +15% Critical Hit chance"},
	{ID: "field-engineer", Name: "Field Engineer", Desc: "Turrets deal +3 extra siege dmg & barricades grant +5 bonus HP"},
}

func handlePerks(st *State, arg string) []string {
	q := strings.ToLower(strings.TrimSpace(arg))
	if q != "" && st.PerkPoints > 0 {
		for _, p := range allPerks {
			if p.ID == q || strings.Contains(strings.ToLower(p.Name), q) {
				if hasPerk(st, p.ID) {
					return []string{fmt.Sprintf("You already unlocked [%s]!", p.Name)}
				}
				st.Perks = append(st.Perks, p.ID)
				st.PerkPoints--
				recalcStats(st)
				return []string{fmt.Sprintf("⭐ PERK UNLOCKED: [%s] — %s! (Remaining Perk Points: %d)", p.Name, p.Desc, st.PerkPoints)}
			}
		}
		return []string{fmt.Sprintf("Unknown perk '%s'. Type 'perks' to see available perks.", arg)}
	}
	lines := []string{
		fmt.Sprintf("=== SURVIVOR PATH & PERKS (Path: %s · Rep %d · Unspent Perk Points: %d) ===", st.Path, st.Reputation, st.PerkPoints),
		"  Path Bonus: " + pathBonusSummary(st),
	}
	for _, p := range allPerks {
		mark := "[ ]"
		if hasPerk(st, p.ID) {
			mark = "[✓]"
		}
		lines = append(lines, fmt.Sprintf("  %s %-15s — %s", mark, p.ID, p.Desc))
	}
	if st.PerkPoints > 0 {
		lines = append(lines, "  Type 'perk <id>' to claim a perk!")
	}
	return lines
}

func pathBonusSummary(st *State) string {
	switch st.Path {
	case "Humanitarian Medic":
		return "+35% healing & -15% extra infection cleanse on cures; friendly survivor gifts."
	case "Ruthless Scavenger":
		return "+18% crit chance, +1 extra crafting part on scavenge & corpse loot, safer flees."
	case "Fortress Architect":
		return "Barricades cost -1 Material (min 1), grant +10 extra DefenseHP, +30% turret damage."
	default:
		return "Rescue survivors (Medic), Raid stashes (Scavenger), or Fortify buildings (Architect) to unlock Path perks!"
	}
}

func handleTalk(st *State, arg string, score *int) ([]string, []string) {
	rm := st.Rooms[st.RoomID]
	if rm.Survivor == nil {
		return []string{"There is nobody here to talk to — just the hum of 1989 fluorescent tubes."}, nil
	}
	if st.Quests == nil {
		st.Quests = map[string]QuestState{}
	}
	npc := rm.Survivor
	lines := []string{}
	sfx := []string{}

	// Path-flavored greeting
	greeting := fmt.Sprintf("%s (%s) looks up cautiously.", npc.Name, npc.Role)
	switch st.Path {
	case "Humanitarian Medic":
		greeting = fmt.Sprintf("%s (%s) smiles with relief: \"Word reached us — you're the Medic saving folks!\"", npc.Name, npc.Role)
	case "Ruthless Scavenger":
		greeting = fmt.Sprintf("%s (%s) grips a pipe tightly: \"Easy, Scavenger. Keep your hands where I can see them.\"", npc.Name, npc.Role)
	case "Fortress Architect":
		greeting = fmt.Sprintf("%s (%s) nods respectfully: \"Saw your barricades down the block. Solid work, Architect.\"", npc.Name, npc.Role)
	}
	lines = append(lines, greeting)

	switch npc.ID {
	case "dr-crumble":
		q, exists := st.Quests["ginger-triage"]
		if !exists {
			st.Quests["ginger-triage"] = QuestState{
				ID: "ginger-triage", Title: "The Ginger Triage", Giver: npc.Name,
				Objective: "Bring 3 Antidote Herbs to Dr. Meringue at St. Ganache Clinic (talk again to turn in).",
				Status:    "active",
			}
			lines = append(lines,
				fmt.Sprintf("%s says, \"My triage cooler is almost dry. Bring me 3 Antidote Herbs and I'll trade you my emergency Headlamp Visor and the Rooftop Keycard!\"", npc.Name),
				"[QUEST] Accepted: The Ginger Triage — Collect 3 Antidote Herbs and 'talk' to Dr. Meringue!",
			)
			sfx = append(sfx, "shrine")
		} else if q.Status == "active" {
			if st.Herbs >= 3 {
				st.Herbs -= 3
				q.Status = "completed"
				q.Objective = "Completed! Dr. Meringue stabilized the clinic triage."
				st.Quests["ginger-triage"] = q
				st.Reputation += 15
				updatePath(st, "Humanitarian Medic")
				*score += 200
				visor := RoomItem{
					ID: "clinic-headlamp-visor", Name: "Triage Headlamp Visor", Kind: "head", Rarity: "magic",
					DefBonus: 2, Description: "Hands-free surgical lamp visor (+2 DEF, pierces Rolling Blackout).",
				}
				keycard := RoomItem{
					ID: "rooftop-keycard", Name: "Rooftop Keycard", Kind: "key", Rarity: "magic",
					Description: "Unlocks the Rooftop Security Hatch ('unlock north' from St. Ganache Clinic).",
				}
				st.Inventory = append(st.Inventory, visor, keycard)
				lines = append(lines,
					fmt.Sprintf("%s says, \"Bless you! That's enough ginger to stabilize half the ward.\"", npc.Name),
					"[QUEST] COMPLETED: The Ginger Triage! (+200 score, +15 Rep)",
					"  🎁 Received [Triage Headlamp Visor] (HEAD) & [Rooftop Keycard] (KEY)!",
				)
				sfx = append(sfx, "level_up")
			} else {
				lines = append(lines, fmt.Sprintf("%s says, \"Still need %d more Antidote Herbs — try scavenging nearby blocks.\"", npc.Name, 3-st.Herbs))
			}
		} else {
			lines = append(lines, fmt.Sprintf("%s says, \"The clinic is holding steady. Use that Rooftop Keycard north when you're ready for the Radio Tower!\"", npc.Name))
		}

	case "chef-rye":
		q, exists := st.Quests["sourdough-ledger"]
		if !exists {
			st.Quests["sourdough-ledger"] = QuestState{
				ID: "sourdough-ledger", Title: "The Lost Sourdough Ledger", Giver: npc.Name,
				Objective: "Uncover the hidden Secret Sourdough Vault ('search' in Patient Zero Bakery) OR solve the Bakery safe puzzle, then talk to Chef Rye.",
				Status:    "active",
			}
			lines = append(lines,
				fmt.Sprintf("%s says, \"Patient Zero Bakery has a false brickwork wall behind the ovens. Run 'search' in the Bakery to uncover the Secret Sourdough Vault, then report back!\"", npc.Name),
				"[QUEST] Accepted: The Lost Sourdough Ledger — Uncover the Secret Sourdough Vault in Patient Zero Bakery!",
			)
			sfx = append(sfx, "shrine")
		} else if q.Status == "active" {
			_, foundVault := st.Rooms["secret_vault"]
			bakerySolved := st.Rooms["bakery"].Puzzle != nil && st.Rooms["bakery"].Puzzle.Solved
			if foundVault || bakerySolved {
				q.Status = "completed"
				q.Objective = "Completed! Chef Rye archived the hyper-yeast trail."
				st.Quests["sourdough-ledger"] = q
				st.Reputation += 10
				*score += 220
				mitts := RoomItem{
					ID: "chef-rye-gauntlets", Name: "Chef Rye's Oven-Mitt Gauntlets", Kind: "hands", Rarity: "magic",
					AtkBonus: 2, DefBonus: 2, Description: "Quilted Kevlar baker gauntlets (+2 ATK, +2 DEF).",
				}
				st.Inventory = append(st.Inventory, mitts)
				if st.Parts == nil {
					st.Parts = map[string]int{}
				}
				st.Parts["yeast-canister"]++
				st.Parts["oven-coil"]++
				lines = append(lines,
					fmt.Sprintf("%s says, \"So the rat poison really was experimental hyper-yeast! Take these gauntlets and spare parts.\"", npc.Name),
					"[QUEST] COMPLETED: The Lost Sourdough Ledger! (+220 score)",
					"  🎁 Received [Chef Rye's Oven-Mitt Gauntlets] (HANDS) + yeast-canister & oven-coil!",
				)
				sfx = append(sfx, "level_up")
			} else {
				lines = append(lines, fmt.Sprintf("%s says, \"Head east to Patient Zero Bakery and type 'search' behind the ovens!\"", npc.Name))
			}
		} else {
			lines = append(lines, fmt.Sprintf("%s says, \"Stay sharp out there. If you haven't already, you can still 'rescue' or 'trade' with me!\"", npc.Name))
		}

	default:
		q, exists := st.Quests["fortify-town"]
		if !exists {
			st.Quests["fortify-town"] = QuestState{
				ID: "fortify-town", Title: "Hold the Perimeter", Giver: npc.Name,
				Objective: "Claim at least 1 Safehouse in town and talk to " + npc.Name + " again.",
				Status:    "active",
			}
			lines = append(lines,
				fmt.Sprintf("%s says, \"We need a fortified safehouse before Nightfall. Claim any cleared building and report back!\"", npc.Name),
				"[QUEST] Accepted: Hold the Perimeter — Claim a safehouse and report back!",
			)
			sfx = append(sfx, "shrine")
		} else if q.Status == "active" && len(st.Safehouses) >= 1 {
			q.Status = "completed"
			q.Objective = "Completed! Perimeter command established."
			st.Quests["fortify-town"] = q
			*score += 200
			whistle := RoomItem{
				ID: "brass-whistle", Name: "Firehouse Brass Whistle", Kind: "trinket", Rarity: "magic",
				AtkBonus: 2, DefBonus: 1, CritBonus: 10, Description: "Rally charm boosting precision (+2 ATK, +1 DEF, +10% Crit).",
			}
			st.Inventory = append(st.Inventory, whistle)
			lines = append(lines,
				fmt.Sprintf("%s says, \"Outstanding fortification! Take my lucky whistle.\"", npc.Name),
				"[QUEST] COMPLETED: Hold the Perimeter! (+200 score)",
				"  🎁 Received [Firehouse Brass Whistle] (TRINKET)!",
			)
			sfx = append(sfx, "level_up")
		} else {
			lines = append(lines, fmt.Sprintf("%s says, \"Clear a building and type 'claim' to establish a safehouse!\"", npc.Name))
		}
	}

	if !npc.Resolved {
		lines = append(lines, "  (You can also choose 'rescue', 'trade', or 'raid' to decide their fate and shift your Path.)")
	}
	return lines, sfx
}

func handleQuests(st *State) []string {
	if len(st.Quests) == 0 {
		return []string{
			"=== ACTIVE & COMPLETED QUESTS ===",
			"  No quests yet! Visit Dr. Meringue (north: Clinic) or Chef Rye (west: Diner) and type 'talk'!",
		}
	}
	lines := []string{"=== ACTIVE & COMPLETED QUESTS ==="}
	for _, q := range st.Quests {
		tag := "[ACTIVE]"
		if q.Status == "completed" {
			tag = "[DONE]  "
		}
		lines = append(lines, fmt.Sprintf("  %s %s (from %s): %s", tag, q.Title, q.Giver, q.Objective))
	}
	return lines
}

func handleExamine(st *State, arg string) []string {
	q := strings.ToLower(strings.TrimSpace(arg))
	rm := st.Rooms[st.RoomID]
	if q == "" {
		lines := []string{
			fmt.Sprintf("[EXAMINE] %s — %s", rm.Name, rm.Description),
		}
		if rm.SecretHint != "" && !rm.SecretFound {
			lines = append(lines, "  🔍 Clue: "+rm.SecretHint+" (Try 'search'!)")
		}
		if rm.Puzzle != nil && !rm.Puzzle.Solved {
			lines = append(lines, fmt.Sprintf("  🧩 Puzzle [%s]: %s (Hint: %s)", rm.Puzzle.Title, rm.Puzzle.Prompt, rm.Puzzle.Hint))
		}
		for dir, lk := range rm.LockedExits {
			if !lk.Unlocked {
				lines = append(lines, fmt.Sprintf("  🔒 Locked %s exit (%s): requires %s.", strings.ToUpper(dir), lk.DoorName, lk.KeyName))
			}
		}
		return lines
	}

	// Check zombies
	for _, z := range rm.Zombies {
		if strings.Contains(strings.ToLower(z.Name), q) || q == "zombie" {
			return handleConsider(st, z.Name)
		}
	}
	// Check corpses
	for _, cp := range rm.Corpses {
		if strings.Contains(strings.ToLower(cp.Name), q) || q == "corpse" {
			extra := ""
			if cp.Item != nil {
				extra = fmt.Sprintf(" Something glints inside (%s).", cp.Item.Name)
			}
			return []string{fmt.Sprintf("[EXAMINE] %s: holds %d scrap materials and crafting parts (%s).%s Type 'loot'!", cp.Name, cp.Materials, strings.Join(cp.Parts, ", "), extra)}
		}
	}
	// Check survivor
	if rm.Survivor != nil && (strings.Contains(strings.ToLower(rm.Survivor.Name), q) || q == "survivor" || strings.Contains(strings.ToLower(rm.Survivor.Role), q)) {
		return []string{
			fmt.Sprintf("[EXAMINE] %s (%s): %s", rm.Survivor.Name, rm.Survivor.Role, rm.Survivor.Description),
			"  Type 'talk' for quests & dialogue, or 'rescue' / 'trade' / 'raid'.",
		}
	}
	// Check room items
	for _, it := range rm.Items {
		if strings.Contains(strings.ToLower(it.Name), q) || strings.Contains(strings.ToLower(it.ID), q) {
			return []string{fmt.Sprintf("[EXAMINE] %s [%s · %s] %s — %s", it.Name, strings.ToUpper(defaultRarity(it.Rarity)), strings.ToUpper(it.Kind), formatItemBonuses(it), it.Description)}
		}
	}
	// Check inventory items
	for _, it := range st.Inventory {
		if strings.Contains(strings.ToLower(it.Name), q) || strings.Contains(strings.ToLower(it.ID), q) {
			return []string{fmt.Sprintf("[EXAMINE] (In Pack) %s [%s · %s] %s — %s", it.Name, strings.ToUpper(defaultRarity(it.Rarity)), strings.ToUpper(it.Kind), formatItemBonuses(it), it.Description)}
		}
	}
	// Check equipped items
	for _, slot := range slotOrder {
		if it, ok := st.Equipment[slot]; ok && (strings.Contains(strings.ToLower(it.Name), q) || q == slot) {
			return []string{fmt.Sprintf("[EXAMINE] (Equipped %s) %s [%s] %s — %s", strings.ToUpper(slot), it.Name, strings.ToUpper(defaultRarity(it.Rarity)), formatItemBonuses(it), it.Description)}
		}
	}
	// Check puzzle
	if rm.Puzzle != nil && (q == "puzzle" || q == "safe" || q == "terminal" || strings.Contains(strings.ToLower(rm.Puzzle.Title), q)) {
		return []string{fmt.Sprintf("[EXAMINE] 🧩 %s: %s (Hint: %s)", rm.Puzzle.Title, rm.Puzzle.Prompt, rm.Puzzle.Hint)}
	}
	// Check locked doors
	for dir, lk := range rm.LockedExits {
		if !lk.Unlocked && (q == "door" || q == "lock" || q == dir || strings.Contains(strings.ToLower(lk.DoorName), q)) {
			return []string{fmt.Sprintf("[EXAMINE] 🔒 %s (%s): Sealed tight. Requires [%s] or a crafted [Bypass Keycard]. Type 'unlock %s'!", lk.DoorName, strings.ToUpper(dir), lk.KeyName, dir)}
		}
	}
	// Check hidden room clue
	if rm.SecretHint != "" && !rm.SecretFound && (q == "wall" || q == "oven" || q == "ovens" || q == "tile" || q == "tiles" || q == "grate" || q == "secret" || q == "brick") {
		return []string{"[EXAMINE] 🔍 " + rm.SecretHint + " Type 'search' to pry it open!"}
	}
	return []string{fmt.Sprintf("You inspect '%s' closely, but notice nothing unusual.", arg)}
}

// Guided first-run tutorial (skippable via 'skip tutorial').
func tutorialPrompt(step int) string {
	switch step {
	case 1:
		return "[GUIDE 1/5] Welcome to Crumb Zero! Type 'examine' to inspect the bakery for hidden clues & puzzles (or 'skip tutorial' anytime)."
	case 2:
		return "[GUIDE 2/5] Nice! Now type 'scavenge' to gather Scrap Materials, Herbs, and crafting parts."
	case 3:
		return "[GUIDE 3/5] Solid haul! Move 'north' (Clinic) or 'east' (Hardware) and type 'consider' to size up a Sweets Zombie."
	case 4:
		return "[GUIDE 4/5] Ready for action! Use 'attack' (and 'guard' to blunt specials) to bring down the zombie."
	case 5:
		return "[GUIDE 5/5] Victory! Type 'loot' to strip crafting parts & gear from the fallen corpse."
	default:
		return ""
	}
}

func advanceTutorial(st *State, verb string) []string {
	if st.TutorialDone || st.TutorialStep <= 0 || st.TutorialStep > 5 {
		return nil
	}
	matched := false
	switch st.TutorialStep {
	case 1:
		matched = verb == "examine" || verb == "look"
	case 2:
		matched = verb == "scavenge" || verb == "search"
	case 3:
		matched = verb == "consider" || verb == "north" || verb == "east" || verb == "west" || verb == "down"
	case 4:
		matched = verb == "attack" || verb == "guard"
	case 5:
		matched = verb == "loot" || verb == "take"
	}
	if !matched {
		return nil
	}
	st.TutorialStep++
	if st.TutorialStep > 5 {
		st.TutorialDone = true
		return []string{"[GUIDE] 🎓 Onboarding complete! Explore town, talk to survivors ('talk'), craft gear ('recipes'), and survive the Night!"}
	}
	return []string{tutorialPrompt(st.TutorialStep)}
}
