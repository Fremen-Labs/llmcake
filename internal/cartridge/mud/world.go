package mud

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"llmcake/internal/cartridge"
)

var timeCycle = []string{"Dawn", "Day", "Dusk", "Night"}

var ambientLinesByHazard = map[string][]string{
	"Clear Night": {
		"[AMBIENT] A distant moan drifts down the avenue: \"...spriiiinkles...\"",
		"[AMBIENT] Somewhere across town, a bakery timer dings in the dark.",
		"[AMBIENT] Static crackles on channel 19: \"...anyone holding the Clinic? Over...\"",
		"[AMBIENT] Loose powdered sugar swirls across the cracked linoleum like snow.",
	},
	"Sugar Fog": {
		"[AMBIENT] [HAZARD] Thick Sugar Fog presses against the windows — visibility drops to ten feet.",
		"[AMBIENT] [HAZARD] Shapes shuffle just beyond the frosting mist, then vanish.",
		"[AMBIENT] The sweet haze coats your collar in sticky condensation.",
	},
	"Rolling Blackout": {
		"[AMBIENT] [HAZARD] Overhead fluorescents sputter and die as the Rolling Blackout sweeps the block.",
		"[AMBIENT] [HAZARD] Emergency exit signs glow a weak crimson in the pitch-black hallway.",
		"[AMBIENT] A generator coughs two blocks away, then falls silent.",
	},
	"Siren Loop": {
		"[AMBIENT] [HAZARD] The 1989 civil-defense siren wails on a broken tape loop, stirring the horde.",
		"[AMBIENT] [HAZARD] Glass vibrates in the frames as the Siren Loop echoes off the Radio Tower.",
		"[AMBIENT] Distant boots and raspy howls answer the wailing alarm.",
	},
}

func (c *Cartridge) describeBuilding(st *State, selfSessionID string) []string {
	rm := st.Rooms[st.RoomID]
	dark := isRoomDark(st)
	lines := []string{
		fmt.Sprintf("=== %s ===  [Day %d · %s · %s]", rm.Name, max(1, st.Day), defaultTimeOfDay(st.TimeOfDay), st.HazardMod),
	}
	if dark {
		lines = append(lines, "[HAZARD] Pitch-black Rolling Blackout! Shapes blur in the dark (equip or craft a 'headlamp' to pierce the gloom).")
	} else {
		lines = append(lines, rm.Description)
	}
	if rm.SourceCake != "" {
		lines = append(lines, fmt.Sprintf("[Cake Attribution: Patient Zero batch linked to %s]", rm.SourceCake))
	}
	if sh, safe := st.Safehouses[rm.ID]; safe {
		structs := "none"
		if len(sh.Structures) > 0 {
			structs = strings.Join(sh.Structures, ", ")
		}
		botTag := ""
		if sh.BotID != "" {
			botTag = " [bot:" + sh.BotID + "]"
		}
		lines = append(lines, fmt.Sprintf("[SAFEHOUSE by %s%s · Defense %d/%d HP · Structures: %s]", sh.Owner, botTag, sh.DefenseHP, sh.MaxDefense, structs))
	}
	if st.ActiveSiege != nil && st.ActiveSiege.Active && st.ActiveSiege.RoomID == rm.ID {
		lines = append(lines, fmt.Sprintf("🚨 [SIEGE] Active Wave %d/%d — Horde %d/%d HP! Type 'defend', 'attack', 'barricade', or 'guard'!", st.ActiveSiege.Wave, st.ActiveSiege.TotalWaves, st.ActiveSiege.HordeHP, st.ActiveSiege.MaxHordeHP))
	}

	exits := []string{}
	for _, d := range []string{"north", "south", "east", "west", "up", "down"} {
		if _, ok := rm.Exits[d]; ok {
			if lk, locked := rm.LockedExits[d]; locked && !lk.Unlocked {
				exits = append(exits, d+" [LOCKED]")
			} else {
				exits = append(exits, d)
			}
		}
	}
	lines = append(lines, "Exits: "+strings.Join(exits, ", "))

	if len(rm.Items) > 0 {
		names := make([]string, 0, len(rm.Items))
		for _, it := range rm.Items {
			names = append(names, it.Name)
		}
		lines = append(lines, "On the floor: "+strings.Join(names, ", "))
	}
	for _, cp := range rm.Corpses {
		lines = append(lines, fmt.Sprintf("  [CORPSE] %s lies here — type 'loot' to search!", cp.Name))
	}
	if rm.Puzzle != nil && !rm.Puzzle.Solved {
		lines = append(lines, fmt.Sprintf("  [🧩 PUZZLE] %s — Type 'puzzle' to inspect or 'solve <answer>' for bonus cake & story branch!", rm.Puzzle.Title))
	}
	if rm.SecretHint != "" && !rm.SecretFound && !dark {
		lines = append(lines, "  [CLUE] Something looks out of place here — try 'examine' or 'search'!")
	}
	if rm.Survivor != nil {
		status := "Type 'talk' for quests, or 'rescue' / 'trade' / 'raid'!"
		if rm.Survivor.Resolved {
			status = "Type 'talk' to check in on quests."
		}
		lines = append(lines, fmt.Sprintf("  [SURVIVOR] %s (%s): %s -> %s", rm.Survivor.Name, rm.Survivor.Role, rm.Survivor.Description, status))
	}
	for _, z := range rm.Zombies {
		lines = append(lines, fmt.Sprintf("  [!] %s (%d/%d HP, +%d%% bite) is drooling for sweets here! ('consider' / 'attack')", z.Name, z.HP, z.MaxHP, z.InfectBite))
	}

	world := c.readWorld()
	others := othersPresent(world, rm.ID, selfSessionID, time.Now().UnixMilli())
	if len(others) > 0 {
		lines = append(lines, "  [PRESENT] Also here: "+strings.Join(others, ", "))
	}
	if chat := world.Chat[rm.ID]; len(chat) > 0 {
		lines = append(lines, "Recent chatter:")
		for _, ch := range chat[max(0, len(chat)-3):] {
			lines = append(lines, fmt.Sprintf("  %s says, \"%s\"", ch.Author, ch.Text))
		}
	}
	if notes := world.Graffiti[rm.ID]; len(notes) > 0 {
		lines = append(lines, "Wall graffiti:")
		for _, g := range notes[max(0, len(notes)-3):] {
			lines = append(lines, fmt.Sprintf("  ~ \"%s\" — %s", g.Text, g.Author))
		}
	}
	return lines
}

func defaultTimeOfDay(t string) string {
	if t == "" {
		return "Dusk"
	}
	return t
}

func handleScan(st *State) []string {
	rm := st.Rooms[st.RoomID]
	foggy := st.HazardMod == "Sugar Fog"
	lines := []string{"=== TACTICAL PERIMETER SCAN ==="}
	if foggy {
		lines = append(lines, "  [HAZARD] Sugar Fog obscures distant figures — exact horde counts hidden!")
	}
	for _, dir := range []string{"north", "south", "east", "west", "up", "down"} {
		if nextID, ok := rm.Exits[dir]; ok {
			adj := st.Rooms[nextID]
			lockTag := ""
			if lk, locked := rm.LockedExits[dir]; locked && !lk.Unlocked {
				lockTag = " [LOCKED]"
			}
			tag := "CLEAR"
			if _, safe := st.Safehouses[nextID]; safe {
				tag = "SAFEHOUSE"
			} else if len(adj.Zombies) > 0 {
				if foggy {
					tag = "MOVEMENT IN FOG"
				} else {
					tag = fmt.Sprintf("HORDE (%d zombies)", len(adj.Zombies))
				}
			}
			surv := ""
			if adj.Survivor != nil && !adj.Survivor.Resolved && !foggy {
				surv = " · Survivor spotted!"
			}
			lines = append(lines, fmt.Sprintf("  [%s] %s%s — %s%s", strings.ToUpper(dir), adj.Name, lockTag, tag, surv))
		}
	}
	return lines
}

func handleMove(c *Cartridge, st *State, dir string, sessID, playerName, avatarName string, now int64, score *int) ([]string, []string) {
	rm := st.Rooms[st.RoomID]
	nextID, ok := rm.Exits[dir]
	if !ok {
		return []string{fmt.Sprintf("Barricaded alley to the %s — no way through.", dir)}, nil
	}
	if lk, locked := rm.LockedExits[dir]; locked && !lk.Unlocked {
		return []string{fmt.Sprintf("🔒 The %s (%s) is locked! Requires [%s] or a crafted [Bypass Keycard]. Type 'unlock %s'.", lk.DoorName, strings.ToUpper(dir), lk.KeyName, dir)}, []string{"hit"}
	}
	if st.ActiveSiege != nil && st.ActiveSiege.Active && st.ActiveSiege.RoomID == st.RoomID {
		return []string{"🚨 You're under active Horde Siege! Type 'defend', 'attack', or 'flee' to break out!"}, nil
	}
	st.RoomID = nextID
	st.Guarding = false
	if st.Visited == nil {
		st.Visited = map[string]bool{}
	}
	if !st.Visited[nextID] {
		st.Visited[nextID] = true
		*score += 25
	}
	c.recordPresence(sessID, playerName, avatarName, nextID, now)
	lines := []string{}
	if sh, safe := st.Safehouses[nextID]; safe {
		healMult := 1.0
		if st.Path == "Humanitarian Medic" {
			healMult = 1.35
		}
		if hasStructure(sh, "triage-ward") {
			h := int(12.0 * healMult)
			st.HP = min(st.MaxHP, st.HP+h)
			st.Infection = max(0, st.Infection-15)
			lines = append(lines, fmt.Sprintf("Your Safehouse Triage Ward stabilizes you (+%d HP, -15%% Infection)!", h))
		} else if hasStructure(sh, "medbay") && st.HP < st.MaxHP {
			h := int(8.0 * healMult)
			st.HP = min(st.MaxHP, st.HP+h)
			lines = append(lines, fmt.Sprintf("Your Safehouse Medbay patches you up (+%d HP).", h))
		}
	}
	lines = append(lines, c.describeBuilding(st, sessID)...)
	return lines, []string{"step"}
}

func handleUnlock(st *State, arg string, score *int) ([]string, []string) {
	rm := st.Rooms[st.RoomID]
	dir := expandDir(strings.ToLower(strings.TrimSpace(arg)))
	if dir == "" {
		for d, lk := range rm.LockedExits {
			if !lk.Unlocked {
				dir = d
				break
			}
		}
	}
	lk, ok := rm.LockedExits[dir]
	if !ok {
		return []string{"There is no locked door in that direction. Check 'exits' or 'examine'."}, nil
	}
	if lk.Unlocked {
		return []string{fmt.Sprintf("The %s (%s) is already unlocked.", lk.DoorName, dir)}, nil
	}
	keyIdx := -1
	for i, it := range st.Inventory {
		if it.ID == lk.KeyID || it.ID == "bypass-keycard" {
			keyIdx = i
			break
		}
	}
	if keyIdx < 0 {
		return []string{fmt.Sprintf("🔒 You need [%s] or a crafted [Bypass Keycard] ('craft keycard') to unlock the %s!", lk.KeyName, lk.DoorName)}, []string{"hit"}
	}
	keyItem := st.Inventory[keyIdx]
	if keyItem.ID == "bypass-keycard" {
		st.Inventory = append(st.Inventory[:keyIdx], st.Inventory[keyIdx+1:]...)
	}
	lk.Unlocked = true
	rm.LockedExits[dir] = lk
	st.Rooms[st.RoomID] = rm
	*score += 75
	return []string{
		fmt.Sprintf("🔓 UNLOCKED! Using [%s], you override the %s to the %s! (+75 score)", keyItem.Name, lk.DoorName, strings.ToUpper(dir)),
	}, []string{"level_up"}
}

func handleSearchSecret(st *State, score *int) ([]string, []string, bool) {
	rm := st.Rooms[st.RoomID]
	if rm.SecretFound || rm.SecretHint == "" {
		return nil, nil, false
	}
	switch st.RoomID {
	case "bakery":
		rm.SecretFound = true
		rm.Exits["south"] = "secret_vault"
		st.Rooms["bakery"] = rm
		st.Rooms["secret_vault"] = Building{
			ID: "secret_vault", Code: "VLT", Name: "Secret Sourdough Vault",
			Description: "A hidden brick cellar lined with glowing 1989 starter jars and iron recipe ledgers. Air smells of warm rye and ozone.",
			Exits:       map[string]string{"north": "bakery"},
			Items: []RoomItem{
				{ID: "proofing-helm", Name: "Heirloom Proofing Helmet", Kind: "head", Rarity: "legendary", DefBonus: 3, CritBonus: 5, Description: "Copper-lined baker's helm (+3 DEF, +5% Crit)."},
			},
			Zombies: []Zombie{
				{ID: "z-yeast-warden", Name: "Sourdough Vault Warden", Kind: "sweet", HP: 20, MaxHP: 20, ATK: 6, DEF: 2, InfectBite: 16, XP: 35, Score: 130, Quip: "hisses through a crusted mask!"},
			},
		}
		if st.Parts == nil {
			st.Parts = map[string]int{}
		}
		st.Parts["yeast-canister"]++
		st.Parts["oven-coil"]++
		*score += 120
		return []string{
			"🔍 SECRET DISCOVERED! You pry loose the false brickwork behind the ovens, revealing a hidden passage SOUTH to the [Secret Sourdough Vault]!",
			"  Found spare parts: +1 yeast-canister, +1 oven-coil (+120 score)!",
		}, []string{"level_up"}, true

	case "subway":
		rm.SecretFound = true
		rm.Exits["south"] = "secret_lab"
		st.Rooms["subway"] = rm
		st.Rooms["secret_lab"] = Building{
			ID: "secret_lab", Code: "LAB", Name: "Sub-Basement Rat-Poison Lab",
			Description: "A clandestine tile bunker stacked with 'ACME RAT POISON (EXP. 1998)' crates, humming centrifuges, and glowing hyper-yeast vials.",
			Exits:       map[string]string{"north": "subway"},
			Items: []RoomItem{
				{ID: "alchemist-charm", Name: "Hyper-Yeast Alchemist Charm", Kind: "trinket", Rarity: "legendary", AtkBonus: 3, CritBonus: 15, Description: "Radiant glass vial trinket (+3 ATK, +15% Crit)."},
			},
			Zombies: []Zombie{
				{ID: "z-lab-chemist", Name: "Glaze-Mutated Chemist", Kind: "boss", HP: 28, MaxHP: 28, ATK: 7, DEF: 2, InfectBite: 20, XP: 55, Score: 220, Quip: "hurls bubbling cinnamon-glaze flasks!"},
			},
		}
		if st.Parts == nil {
			st.Parts = map[string]int{}
		}
		st.Parts["sugar-glass"] += 2
		st.Parts["wiring"]++
		*score += 140
		return []string{
			"🔍 SECRET DISCOVERED! You wrench off the rusted drainage grate, uncovering a ladder SOUTH to the [Sub-Basement Rat-Poison Lab]!",
			"  Found spare parts: +2 sugar-glass, +1 wiring (+140 score)!",
		}, []string{"level_up"}, true
	}
	return nil, nil, false
}

func handleTick(st *State, rng *cartridge.RNG) ([]string, []string) {
	lines := []string{}
	sfx := []string{}
	st.TickCount++

	decay := 3
	if st.HazardMod == "Siren Loop" {
		decay = 1
		st.Noise = min(100, st.Noise+2)
	} else {
		st.Noise = max(0, st.Noise-decay)
	}

	if st.TickCount%4 == 0 {
		idx := 0
		for i, t := range timeCycle {
			if t == st.TimeOfDay {
				idx = i
				break
			}
		}
		nextIdx := (idx + 1) % len(timeCycle)
		st.TimeOfDay = timeCycle[nextIdx]
		if nextIdx == 0 {
			st.Day++
			hazards := []string{"Clear Night", "Sugar Fog", "Rolling Blackout", "Siren Loop"}
			st.HazardMod = hazards[rng.Intn(len(hazards))]
			lines = append(lines, fmt.Sprintf("🌅 [CLOCK] Dawn breaks on Day %d! Forecast shifts to [%s].", st.Day, st.HazardMod))
		} else if st.TimeOfDay == "Night" {
			lines = append(lines, fmt.Sprintf("🌙 [CLOCK] Night falls on Day %d! Sweets Zombies grow bolder and safehouse sieges loom...", st.Day))
		} else {
			lines = append(lines, fmt.Sprintf("🕒 [CLOCK] Day %d shifts to %s.", st.Day, st.TimeOfDay))
		}
		recalcStats(st)
	}

	if rng.Intn(100) < 40 {
		if roamLine := driftRoamingZombie(st, rng); roamLine != "" {
			lines = append(lines, roamLine)
		}
	}

	if _, safe := st.Safehouses[st.RoomID]; safe && (st.ActiveSiege == nil || !st.ActiveSiege.Active) {
		if (st.TimeOfDay == "Night" || st.Noise >= 65) && rng.Intn(100) < 35 {
			reason := "Nightfall Swarm"
			if st.Noise >= 65 {
				reason = fmt.Sprintf("Noise %d%% drew the horde", st.Noise)
			}
			lines = append(lines, startSiege(st, rng, reason)...)
			sfx = append(sfx, "hit")
		}
	}

	pool := ambientLinesByHazard[st.HazardMod]
	if len(pool) == 0 {
		pool = ambientLinesByHazard["Clear Night"]
	}
	lines = append(lines, pool[rng.Intn(len(pool))])
	return lines, sfx
}

func driftRoamingZombie(st *State, rng *cartridge.RNG) string {
	roomIDs := make([]string, 0, len(st.Rooms))
	for id, rm := range st.Rooms {
		if len(rm.Zombies) > 0 {
			roomIDs = append(roomIDs, id)
		}
	}
	if len(roomIDs) == 0 {
		return ""
	}
	sort.Strings(roomIDs)
	srcID := roomIDs[rng.Intn(len(roomIDs))]
	src := st.Rooms[srcID]
	zIdx := -1
	for i, z := range src.Zombies {
		if z.Kind != "boss" {
			zIdx = i
			break
		}
	}
	if zIdx < 0 {
		return ""
	}
	dirs := []string{}
	for d, dstID := range src.Exits {
		if lk, locked := src.LockedExits[d]; locked && !lk.Unlocked {
			continue
		}
		if _, safe := st.Safehouses[dstID]; safe {
			continue
		}
		dirs = append(dirs, d)
	}
	if len(dirs) == 0 {
		return ""
	}
	sort.Strings(dirs)
	chosenDir := dirs[rng.Intn(len(dirs))]
	dstID := src.Exits[chosenDir]
	dst := st.Rooms[dstID]
	z := src.Zombies[zIdx]
	src.Zombies = append(src.Zombies[:zIdx], src.Zombies[zIdx+1:]...)
	dst.Zombies = append(dst.Zombies, z)
	st.Rooms[srcID] = src
	st.Rooms[dstID] = dst

	if dstID == st.RoomID {
		return fmt.Sprintf("[!] %s shambles in from %s, muttering \"sprinkles...\"!", z.Name, src.Name)
	}
	if srcID == st.RoomID {
		return fmt.Sprintf("[AMBIENT] %s wanders %s toward %s.", z.Name, chosenDir, dst.Name)
	}
	return ""
}

// VerifyGraphConnectivity checks via BFS that every building in town is reachable from bakery.
func VerifyGraphConnectivity(rooms map[string]Building) bool {
	if _, ok := rooms["bakery"]; !ok {
		return false
	}
	seen := map[string]bool{"bakery": true}
	q := []string{"bakery"}
	for len(q) > 0 {
		cur := q[0]
		q = q[1:]
		for _, next := range rooms[cur].Exits {
			if _, exists := rooms[next]; exists && !seen[next] {
				seen[next] = true
				q = append(q, next)
			}
		}
	}
	return len(seen) == len(rooms)
}

func buildTown(attributed []cartridge.AttributedCake, exp cartridge.MUDExpansions, rng *cartridge.RNG) map[string]Building {
	wing := cartridge.FindAttribution(attributed, "wing_theme")
	relic := cartridge.FindAttribution(attributed, "relic")
	boss := cartridge.FindAttribution(attributed, "boss")
	shrine := cartridge.FindAttribution(attributed, "shrine")

	town := map[string]Building{
		"bakery": {
			ID: "bakery", Code: "BKR", Name: "Patient Zero Bakery",
			Description: fmt.Sprintf("Shattered display glass and half-eaten trays of %s cover the floor. An overturned tin of 'ACME RAT POISON (EXP. 1998)' lies beside the mixing bowl.", wing.CakeName),
			Exits:       map[string]string{"north": "clinic", "east": "hardware", "west": "diner", "down": "subway"},
			SourceCake:  wing.CakeName,
			SecretHint:  "A hairline seam runs through the soot-stained brickwork behind the sourdough ovens.", // #nosec G101 -- in-game clue text, not a credential
			Puzzle: &BuildingPuzzle{
				ID: "mud-batch-ledger", Title: "Expired Batch Ledger",
				Prompt: "The rat poison tin reads 'EXP. ____'. Enter the 4-digit expiration year to unlock the baker's safe:",
				Hint:   "Look at the bakery description — late 90s!", Answer: "1998",
				StoryReveal: "Inside the safe lies the supplier manifest: the rat poison was actually an experimental hyper-yeast sweetener!",
				StoryArc:    "The Hyper-Yeast Conspiracy",
			},
			Items: []RoomItem{
				{ID: "baker-relic", Name: relic.Title, Kind: "weapon", Rarity: "magic", AtkBonus: 4, SourceCake: relic.CakeName, Description: relic.Description},
			},
		},
		"hardware": {
			ID: "hardware", Code: "HDW", Name: "Corner Hardware",
			Description: "Aisles of plywood, nail guns, and heavy aprons — prime territory for claiming a fortified safehouse.",
			Exits:       map[string]string{"west": "bakery", "north": "clocktower"},
			Items: []RoomItem{
				{ID: "apron-plate", Name: "Sheet-Pan Riot Vest", Kind: "armor", DefBonus: 3, Description: "Dented commercial baking sheets strapped together."},
			},
			Zombies: []Zombie{
				{ID: "z-frost", Name: "Frosting-Fanged Clerk", Kind: "sweet", HP: 14, MaxHP: 14, ATK: 4, DEF: 1, InfectBite: 15, XP: 20, Score: 65, Quip: "groans 'YOU LOOK LIKE BUTTERCREAM!'"},
			},
		},
		"clinic": {
			ID: "clinic", Code: "CLN", Name: "St. Ganache Clinic",
			Description: fmt.Sprintf("Flickering fluorescent tubes hum over overturned medicine carts. %s A chalkboard reads: 'ANTIDOTE: GINGER + CHARCOAL'.", shrine.Description),
			Exits:       map[string]string{"south": "bakery", "east": "clocktower", "north": "tower"},
			LockedExits: map[string]LockedExit{
				"north": {KeyID: "rooftop-keycard", KeyName: "Rooftop Keycard", DoorName: "Rooftop Security Hatch"},
			},
			SourceCake: shrine.CakeName,
			Puzzle: &BuildingPuzzle{
				ID: "mud-antidote-lock", Title: "Clinic Antidote Terminal",
				Prompt: "The chalkboard reads 'ANTIDOTE: ______ + CHARCOAL'. Type the missing root ingredient:",
				Hint:   "Spicy root used in Ginger Antidote.", Answer: "ginger",
				StoryReveal: "The terminal unlocks Dr. Meringue's synthesis notes — doubling town morale and opening the Truth path!",
				StoryArc:    "Patient Zero Truth",
			},
			Survivor: &SurvivorNPC{
				ID: "dr-crumble", Name: "Dr. Meringue", Role: "Field Pharmacist",
				Description: "Clutching a cooler of ginger extract behind the triage desk.",
			},
			Zombies: []Zombie{
				{ID: "z-doc", Name: "Sugar-Crazed Intern", Kind: "sweet", HP: 15, MaxHP: 15, ATK: 5, DEF: 1, InfectBite: 18, XP: 22, Score: 75, Quip: "lunges with a tongue-depressor!"},
			},
		},
		"diner": {
			ID: "diner", Code: "DNR", Name: "Abandoned Retro Diner",
			Description: "A 1989 jukebox skips on a synthwave bassline while neon pie signs buzz through broken blinds.",
			Exits:       map[string]string{"east": "bakery", "north": "gate"},
			Survivor: &SurvivorNPC{
				ID: "chef-rye", Name: "Chef Rye", Role: "Sourdough Prepper",
				Description: "Guarding crates of scrap wood and unpoisoned pretzels.",
			},
			Zombies: []Zombie{
				{ID: "z-waiter", Name: "Pie-Eyed Waiter Zombie", Kind: "sweet", HP: 13, MaxHP: 13, ATK: 4, DEF: 1, InfectBite: 14, XP: 18, Score: 60, Quip: "hisses 'SAVE ROOM FOR DESSERT!'"},
			},
		},
		"subway": {
			ID: "subway", Code: "SUB", Name: "Subway Concourse",
			Description: "Damp tiles echo with distant moans of 'sprinkles...'. Emergency lanterns cast eerie green shadows.",
			Exits:       map[string]string{"up": "bakery"},
			SecretHint:  "Behind a rusted drainage grate, a faint chemical draft smells like expired rat poison and cinnamon.",
			Zombies: []Zombie{
				{ID: "z-commuter", Name: "Sprinkle-Stained Commuter", Kind: "sweet", HP: 16, MaxHP: 16, ATK: 5, DEF: 1, InfectBite: 16, XP: 25, Score: 85, Quip: "sniffs your sleeve hungrily!"},
			},
		},
		"clocktower": {
			ID: "clocktower", Code: "CLK", Name: "Clocktower Pantry",
			Description: "High vantage point overlooking the whole town. Giant brass gears tick steadily above crates of emergency rations.",
			Exits:       map[string]string{"west": "clinic", "south": "hardware", "north": "tower"},
			Zombies: []Zombie{
				{ID: "z-pastry-chef", Name: "Glazed Line Cook", Kind: "sweet", HP: 18, MaxHP: 18, ATK: 6, DEF: 2, InfectBite: 18, XP: 28, Score: 95, Quip: "swings a caramelized whisk!"},
			},
		},
		"gate": {
			ID: "gate", Code: "GAT", Name: "Quarantine Gate",
			Description: "Flashing amber barricades seal the highway out of town. A faded banner reads: 'DO NOT EAT THE FREE SAMPLES'.",
			Exits:       map[string]string{"south": "diner", "east": "tower"},
			LockedExits: map[string]LockedExit{
				"east": {KeyID: "quarantine-key", KeyName: "Quarantine Gate Key", DoorName: "Quarantine Bulkhead"},
			},
			Zombies: []Zombie{
				{ID: "z-guard", Name: "Sweet-Tooth Riot Guard", Kind: "sweet", HP: 22, MaxHP: 22, ATK: 6, DEF: 3, InfectBite: 20, XP: 35, Score: 120, Quip: "chews through his own riot shield!"},
			},
		},
		"tower": {
			ID: "tower", Code: "TWR", Name: "Rooftop Radio Tower",
			Description: fmt.Sprintf("Wind whips across the 1989 packet-radio array. Clear this rooftop and run 'broadcast' to summon rescue! %s guards the transmitter.", boss.Title),
			Exits:       map[string]string{"south": "clinic", "east": "clocktower", "west": "gate"},
			SourceCake:  boss.CakeName,
			Puzzle: &BuildingPuzzle{
				ID: "mud-radio-freq", Title: "1989 Packet-Radio Tuner",
				Prompt: "Dial-up carrier year for the Bakery Below emergency channel (4 digits):",
				Hint:   "Same year as the 1989 BBS banner!", Answer: "1989",
				StoryReveal: "You lock onto the Coast Guard relay — rescue choppers confirm incoming antidote drop!",
				StoryArc:    "1989 Frequency Locked",
			},
			Zombies: []Zombie{
				{ID: "z-boss", Name: boss.Title + " (Patient Zero)", Kind: "boss", HP: 34, MaxHP: 34, ATK: 8, DEF: 2, InfectBite: 25, XP: 65, Score: 300, Quip: fmt.Sprintf("roars in rat-poisoned %s fury!", boss.CakeName)},
			},
		},
	}

	if exp.OuterDistricts >= 1 {
		hw := town["hardware"]
		hw.Exits["east"] = "mill"
		town["hardware"] = hw
		town["mill"] = Building{
			ID: "mill", Code: "MIL", Name: "Harbor Flour Mill",
			Description: "Towering grain silos dusted in sweet powdered sugar. Crates of heavy hardware and high-grade lumber line the loading dock.",
			Exits:       map[string]string{"west": "hardware"},
			Items: []RoomItem{
				{ID: "flour-shotgun", Name: "Flour-Dust Shotgun", Kind: "weapon", AtkBonus: 6, Description: "Blasts compressed sourdough slugs at Sweets Zombies."},
			},
			Zombies: []Zombie{
				{ID: "z-loader", Name: "Milled-Out Loader Zombie", Kind: "sweet", HP: 24, MaxHP: 24, ATK: 7, DEF: 2, InfectBite: 20, XP: 40, Score: 150, Quip: "hoists a 50lb bag of confectioner's sugar!"},
			},
		}
	}
	if exp.OuterDistricts >= 2 {
		dn := town["diner"]
		dn.Exits["west"] = "firehouse"
		town["diner"] = dn
		town["firehouse"] = Building{
			ID: "firehouse", Code: "FIR", Name: "Old Firehouse",
			Description: "Red brick bays packed with turnout gear, axes, and a battery-powered emergency radio.",
			Exits:       map[string]string{"east": "diner"},
			Items: []RoomItem{
				{ID: "turnout-jacket", Name: "Turnout Gear Jacket", Kind: "armor", DefBonus: 5, Description: "Heavy bite-proof firefighter coat."},
			},
			Survivor: &SurvivorNPC{
				ID: "chief-ember", Name: "Chief Ember", Role: "Firehouse Captain",
				Description: "Holding the engine bay doors with a brass hydrant wrench.",
			},
			Zombies: []Zombie{
				{ID: "z-brisket", Name: "Glazed-Ribs Zombie", Kind: "sweet", HP: 26, MaxHP: 26, ATK: 7, DEF: 3, InfectBite: 20, XP: 45, Score: 170, Quip: "licks sticky BBQ glaze off the firepole!"},
			},
		}
	}
	if exp.OuterDistricts >= 3 {
		tw := town["tower"]
		tw.Exits["north"] = "arcade"
		town["tower"] = tw
		town["arcade"] = Building{
			ID: "arcade", Code: "ARC", Name: "Abandoned 1989 Arcade",
			Description: "Rows of CRT cabinets flicker with 8-bit chiptune ghosts. A neon sign reads: 'HIGH SCORES EARNED, NEVER BOUGHT'.",
			Exits:       map[string]string{"south": "tower"},
			Items: []RoomItem{
				{ID: "power-glove", Name: "Quarter-Muncher Power Glove", Kind: "weapon", AtkBonus: 8, Description: "Peak 1989 peripheral energy (+8 ATK)."},
			},
			Zombies: []Zombie{
				{ID: "z-lich", Name: "High-Score Sugar Lich", Kind: "boss", HP: 42, MaxHP: 42, ATK: 9, DEF: 3, InfectBite: 25, XP: 85, Score: 380, Quip: "demands another quarter to continue!"},
			},
		}
	}
	if exp.UndergroundTunnels >= 1 {
		sub := town["subway"]
		sub.Exits["east"] = "boiler"
		town["subway"] = sub
		town["boiler"] = Building{
			ID: "boiler", Code: "BLR", Name: "Metro Boilerworks",
			Description: "Hissing copper steam pipes run beneath the city bakery grid. Warm sourdough drafts drift from a sealed hatch below.",
			Exits:       map[string]string{"west": "subway"},
			Items: []RoomItem{
				{ID: "steam-wrench", Name: "Steam-Pipe Wrench", Kind: "weapon", Rarity: "magic", AtkBonus: 6, Description: "Magic pressurized wrench (+6 ATK)."},
			},
			Zombies: []Zombie{
				{ID: "z-boiler", Name: "Caramel-Boiled Engineer", Kind: "sweet", HP: 25, MaxHP: 25, ATK: 7, DEF: 2, InfectBite: 18, XP: 42, Score: 165, Quip: "hisses with molten toffee steam!"},
			},
		}
	}
	if exp.UndergroundTunnels >= 2 {
		blr := town["boiler"]
		blr.Exits["down"] = "biovault"
		town["boiler"] = blr
		town["biovault"] = Building{
			ID: "biovault", Code: "BIO", Name: "Bio-Containment Vault",
			Description: "A subterranean cryo-vault stamped 'PROJECT CRUMBZERO'. Glass pods hold unspoiled heritage yeast cultures.",
			Exits:       map[string]string{"up": "boiler"},
			Puzzle: &BuildingPuzzle{
				ID: "mud-quarantine-code", Title: "Quarantine Bio-Vault Cipher",
				Prompt: "Enter the single-word codename stamped on the vault bulkhead (9 letters):",
				Hint:   "PROJECT _________!", Answer: "crumbzero",
				StoryReveal: "The cryo-vault opens! Heritage yeast neutralizes the Sweets Zombie craving across the entire city!",
				StoryArc:    "Project Crumb Zero Decoded",
			},
			Items: []RoomItem{
				{ID: "hazmat-exo", Name: "Hazmat Confectioner Exo-Suit", Kind: "armor", Rarity: "legendary", DefBonus: 7, Description: "Legendary sealed bakery riot suit (+7 DEF)."},
			},
			Zombies: []Zombie{
				{ID: "z-vault", Name: "Cryo-Glazed Specimen", Kind: "boss", HP: 36, MaxHP: 36, ATK: 8, DEF: 3, InfectBite: 22, XP: 70, Score: 290, Quip: "rattles frost-covered fangs!"},
			},
		}
	}
	if exp.UndergroundTunnels >= 3 {
		tw := town["tower"]
		tw.Exits["up"] = "penthouse"
		town["tower"] = tw
		town["penthouse"] = Building{
			ID: "penthouse", Code: "PNT", Name: "Skyline Penthouse Lab",
			Description: "Glass walls overlook the entire darkened town. A golden mixing console hums with backup solar power.",
			Exits:       map[string]string{"down": "tower"},
			Items: []RoomItem{
				{ID: "sourdough-halberd", Name: "Baker-King's Sourdough Halberd", Kind: "weapon", Rarity: "legendary", AtkBonus: 10, Description: "Legendary heirloom halberd (+10 ATK)."},
			},
			Zombies: []Zombie{
				{ID: "z-overlord", Name: "Patient Zero Overlord", Kind: "boss", HP: 48, MaxHP: 48, ATK: 10, DEF: 3, InfectBite: 25, XP: 100, Score: 450, Quip: "demands EVERY cake slice in the city!"},
			},
		}
	}

	if rng != nil {
		bonusRooms := []string{"hardware", "clinic", "diner", "subway", "clocktower", "gate"}
		pickCache := bonusRooms[rng.Intn(len(bonusRooms))]
		if b, ok := town[pickCache]; ok {
			b.Items = append(b.Items, RoomItem{
				ID: "rand-magic", Name: "Enchanted Whisk-Mace", Kind: "weapon", Rarity: "magic",
				AtkBonus: 5 + rng.Intn(3), Description: "Procedurally placed Magic bakery cache!",
			})
			town[pickCache] = b
		}
		pickHorde := bonusRooms[rng.Intn(len(bonusRooms))]
		if b, ok := town[pickHorde]; ok {
			b.Zombies = append(b.Zombies, Zombie{
				ID: "rand-z", Name: "Roving Sprinkle Stalker", Kind: "sweet",
				HP: 14 + rng.Intn(8), MaxHP: 22, ATK: 5, DEF: 1, InfectBite: 15, XP: 24, Score: 80,
				Quip: "prowls a newly shifted block!",
			})
			town[pickHorde] = b
		}
	}
	return town
}

// presenceFreshMs is how long a shared presence entry counts as "here" after its last update.
const presenceFreshMs = int64(15 * 60 * 1000)

func presenceLabel(p cartridge.MUDPresence) string {
	return fmt.Sprintf("%s (%s)", p.PlayerName, p.AvatarName)
}

// othersPresent lists the other survivors in a room for the "[PRESENT] Also here" line.
// It drops entries not updated within presenceFreshMs, excludes the viewing session and any
// other (older) sessions of the same player/avatar, and lists each display name only once so
// stale sessions never repeat "Bimble (Sir Crumbalot)".
func othersPresent(world cartridge.MUDWorldState, roomID, selfSessionID string, now int64) []string {
	selfNames := map[string]bool{}
	if self, ok := world.Presence[selfSessionID]; ok {
		selfNames[strings.ToLower(presenceLabel(self))] = true
	}
	seen := map[string]bool{}
	others := []string{}
	for key, p := range world.Presence {
		sid := p.SessionID
		if sid == "" {
			sid = key
		}
		if sid == selfSessionID || p.RoomID != roomID {
			continue
		}
		if p.SeenUnixMs <= 0 || now-p.SeenUnixMs > presenceFreshMs {
			continue
		}
		label := presenceLabel(p)
		norm := strings.ToLower(label)
		if selfNames[norm] || seen[norm] {
			continue
		}
		seen[norm] = true
		others = append(others, label)
	}
	sort.Strings(others)
	return others
}
