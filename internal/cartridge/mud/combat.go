package mud

import (
	"fmt"
	"strings"

	"llmcake/internal/cartridge"
)

func calcCritBonus(st *State) int {
	crit := 10
	if st.Path == "Ruthless Scavenger" || st.Reputation <= -15 {
		crit += 18
	}
	if hasPerk(st, "heavy-hitter") {
		crit += 15
	}
	for _, slot := range slotOrder {
		if it, ok := st.Equipment[slot]; ok {
			crit += it.CritBonus
		}
	}
	if crit > 65 {
		crit = 65
	}
	return crit
}

func weaponVerbTier(wepName string, dmg int, isCrit bool) string {
	n := strings.ToLower(wepName)
	var verbs [5]string
	switch {
	case strings.Contains(n, "shotgun") || strings.Contains(n, "blaster") || strings.Contains(n, "cannon"):
		verbs = [5]string{"peppered", "blasts", "SHREDS", "DECIMATES", "OBLITERATES"}
	case strings.Contains(n, "cleaver") || strings.Contains(n, "halberd") || strings.Contains(n, "blade") || strings.Contains(n, "knife"):
		verbs = [5]string{"nicks", "slashes", "CARVES", "CLEAVES", "DISMEMBERS"}
	case strings.Contains(n, "glove") || strings.Contains(n, "whisk") || strings.Contains(n, "magic") || strings.Contains(n, "cryo"):
		verbs = [5]string{"zaps", "scorches", "BLASTS", "SHATTERS", "ANNIHILATES"}
	default:
		verbs = [5]string{"grazes", "strikes", "BATTERS", "CRUSHES", "OBLITERATES"}
	}
	if isCrit || dmg >= 18 {
		return verbs[4]
	}
	if dmg >= 13 {
		return verbs[3]
	}
	if dmg >= 9 {
		return verbs[2]
	}
	if dmg >= 5 {
		return verbs[1]
	}
	return verbs[0]
}

func handleConsider(st *State, arg string) []string {
	rm := st.Rooms[st.RoomID]
	if len(rm.Zombies) == 0 {
		return []string{"There are no Sweets Zombies here to size up."}
	}
	idx := findZombieIndex(rm.Zombies, arg)
	if idx < 0 {
		idx = 0
	}
	z := rm.Zombies[idx]
	recalcStats(st)
	playerPower := st.ATK*3 + st.DEF*2 + st.HP/3
	zPower := z.ATK*3 + z.DEF*2 + z.HP/2
	ratio := float64(zPower) / float64(max(1, playerPower))
	var gauge string
	switch {
	case ratio < 0.55:
		gauge = "Easy prey — you could flatten this sweet-tooth in your sleep."
	case ratio < 0.85:
		gauge = "Favorable odds — a solid warmup, watch for its bite."
	case ratio < 1.15:
		gauge = "An even match! Use 'guard' to blunt its signature attack."
	case ratio < 1.55:
		gauge = "DANGEROUS! Bring cures or gear up before engaging."
	default:
		gauge = "DEADLY! You would need luck, flashbangs, and a prayer."
	}
	special := zombieSpecialName(z)
	return []string{
		fmt.Sprintf("[CONSIDER] %s (%s) — HP %d/%d · ATK %d · DEF %d · Bite +%d%% INF", z.Name, strings.ToUpper(z.Kind), z.HP, z.MaxHP, z.ATK, z.DEF, z.InfectBite),
		fmt.Sprintf("  Threat Assessment: %s", gauge),
		fmt.Sprintf("  Known Special: %s", special),
	}
}

func zombieSpecialName(z Zombie) string {
	n := strings.ToLower(z.Name)
	switch {
	case z.Kind == "boss":
		return "Molten Glaze Slam (heavy damage + sticky slow + high infection)"
	case strings.Contains(n, "frost") || strings.Contains(n, "cryo") || strings.Contains(n, "glaze"):
		return "Frosting Spit (applies Sticky Slow for 1 turn)"
	case strings.Contains(n, "sprinkle") || strings.Contains(n, "commuter") || strings.Contains(n, "stalker"):
		return "Sprinkle Swarm (bleed + extra infection pressure)"
	default:
		return "Sugar-Rush Lunge (burst claw strike)"
	}
}

func findZombieIndex(zombies []Zombie, arg string) int {
	q := strings.ToLower(strings.TrimSpace(arg))
	if q == "" {
		if len(zombies) > 0 {
			return 0
		}
		return -1
	}
	for i, z := range zombies {
		if strings.Contains(strings.ToLower(z.Name), q) || strings.Contains(strings.ToLower(z.ID), q) {
			return i
		}
	}
	if len(zombies) > 0 {
		return 0
	}
	return -1
}

func isRoomDark(st *State) bool {
	if st.HazardMod != "Rolling Blackout" {
		return false
	}
	if sh, ok := st.Safehouses[st.RoomID]; ok && (hasStructure(sh, "solar-gen") || sh.DefenseHP > 0) {
		return false
	}
	return !hasHeadlamp(st)
}

func handleGuard(st *State) ([]string, []string) {
	st.Guarding = true
	st.Noise = max(0, st.Noise-3)
	return []string{
		"🛡️ You raise your guard stance! Incoming damage is halved and your next counter-strike gains +40% power.",
	}, []string{"step"}
}

func handleAttack(c *Cartridge, st *State, arg string, rng *cartridge.RNG, score *int, sweetsSlain *int, magicFound *int) ([]string, []string) {
	recalcStats(st)
	if st.ActiveSiege != nil && st.ActiveSiege.Active && st.ActiveSiege.RoomID == st.RoomID {
		return handleSiegeRound(c, st, "attack", rng, score, sweetsSlain)
	}
	rm := st.Rooms[st.RoomID]
	if len(rm.Zombies) == 0 {
		return []string{"No Sweets Zombies here. Try 'scan', 'scavenge', or 'claim' this building!"}, nil
	}
	idx := findZombieIndex(rm.Zombies, arg)
	z := rm.Zombies[idx]
	lines := []string{}
	sfx := []string{}

	missChance := 6
	if isRoomDark(st) {
		missChance += 18
	}
	if st.HazardMod == "Sugar Fog" {
		missChance += 8
	}
	if st.SlowedTurns > 0 {
		missChance += 10
		st.SlowedTurns--
	}

	if rng.Intn(100) < missChance {
		lines = append(lines, fmt.Sprintf("You swing your %s at %s, but the blow glances wide in the gloom! [0]", st.EquippedWep, z.Name))
		sfx = append(sfx, "step")
	} else {
		baseDmg := max(2, st.ATK-z.DEF+rng.Intn(4))
		counterTag := ""
		if st.Guarding {
			baseDmg = int(float64(baseDmg) * 1.4)
			st.Guarding = false
			counterTag = " [COUNTER!]"
		}
		isCrit := rng.Intn(100) < calcCritBonus(st)
		if isCrit {
			baseDmg = int(float64(baseDmg) * 1.65)
		}
		z.HP -= baseDmg
		verbWord := weaponVerbTier(st.EquippedWep, baseDmg, isCrit)
		if isCrit {
			lines = append(lines, fmt.Sprintf("⚡ CRITICAL! Your %s %s %s! [%d]%s (HP %d/%d)", st.EquippedWep, verbWord, z.Name, baseDmg, counterTag, max(0, z.HP), z.MaxHP))
			sfx = append(sfx, "cake_burst")
		} else {
			lines = append(lines, fmt.Sprintf("Your %s %s %s. [%d]%s (HP %d/%d)", st.EquippedWep, verbWord, z.Name, baseDmg, counterTag, max(0, z.HP), z.MaxHP))
			sfx = append(sfx, "hit")
		}
	}

	noiseGain := 6
	if st.HazardMod == "Siren Loop" {
		noiseGain += 4
	}
	st.Noise = min(100, st.Noise+noiseGain)

	if z.HP <= 0 {
		*sweetsSlain++
		st.Kills++
		st.XP += z.XP
		*score += z.Score
		rm.Zombies = append(rm.Zombies[:idx], rm.Zombies[idx+1:]...)
		corpse := buildCorpse(z, st, rng, magicFound)
		rm.Corpses = append(rm.Corpses, corpse)
		st.Rooms[st.RoomID] = rm
		sfx = append(sfx, "sweet_splat")
		lines = append(lines, fmt.Sprintf("💥 %s collapses in a cloud of powdered sugar! (+%d XP, +%d score)", z.Name, z.XP, z.Score))
		lines = append(lines, fmt.Sprintf("  [CORPSE] %s lies on the floor. Type 'loot' to search the remains!", corpse.Name))
		return lines, sfx
	}

	rm.Zombies[idx] = z
	st.Rooms[st.RoomID] = rm

	// Zombie counter-attack with signature special moves
	zDmg := max(1, z.ATK-st.DEF+rng.Intn(3))
	if st.TimeOfDay == "Night" {
		zDmg++
	}
	specialRoll := rng.Intn(100)
	infGain := 0
	var zLine string
	if specialRoll < 32 {
		n := strings.ToLower(z.Name)
		switch {
		case z.Kind == "boss":
			zDmg += 3
			st.SlowedTurns = max(st.SlowedTurns, 1)
			infGain = max(8, z.InfectBite/2)
			zLine = fmt.Sprintf("[!] %s unleashes MOLTEN GLAZE SLAM! [%d dmg, Sticky Slow, +%d%% INF]", z.Name, zDmg, infGain)
		case strings.Contains(n, "frost") || strings.Contains(n, "cryo") || strings.Contains(n, "glaze"):
			st.SlowedTurns = max(st.SlowedTurns, 1)
			zLine = fmt.Sprintf("[!] %s fires FROSTING SPIT, coating your boots! [%d dmg, Slowed 1 turn]", z.Name, zDmg)
		case strings.Contains(n, "sprinkle") || strings.Contains(n, "commuter") || strings.Contains(n, "stalker"):
			infGain = max(6, z.InfectBite/2)
			zLine = fmt.Sprintf("[!] %s erupts in a SPRINKLE SWARM! [%d dmg, +%d%% INF]", z.Name, zDmg, infGain)
		default:
			zDmg += 2
			zLine = fmt.Sprintf("[!] %s executes a SUGAR-RUSH LUNGE! [%d dmg]", z.Name, zDmg)
		}
	} else {
		if rng.Intn(100) < 42 {
			infGain = z.InfectBite
		}
		zLine = fmt.Sprintf("[!] %s %s Bites you for %d dmg!", z.Name, z.Quip, zDmg)
	}

	if st.Guarding {
		zDmg = max(1, zDmg/2)
		infGain = infGain / 2
		zLine += " (GUARDED: damage halved!)"
	}
	if infGain > 0 && hasPerk(st, "iron-stomach") {
		infGain = max(1, (infGain*3)/4)
	}
	st.HP -= zDmg
	if infGain > 0 {
		st.Infection = min(100, st.Infection+infGain)
		zLine += fmt.Sprintf(" ☣️ Infection +%d%% -> %d%%!", infGain, st.Infection)
	}
	lines = append(lines, zLine)
	return lines, sfx
}

func buildCorpse(z Zombie, st *State, rng *cartridge.RNG, magicFound *int) Corpse {
	partsCount := 1
	if z.Kind == "boss" {
		partsCount = 2
	}
	if st.Path == "Ruthless Scavenger" || st.Reputation <= -15 {
		partsCount++
	}
	parts := make([]string, 0, partsCount)
	for i := 0; i < partsCount; i++ {
		parts = append(parts, craftingPartNames[rng.Intn(len(craftingPartNames))])
	}
	var drop *RoomItem
	roll := rng.Intn(100)
	if z.ID == "z-doc" {
		drop = &RoomItem{
			ID: "rooftop-keycard", Name: "Rooftop Keycard", Kind: "key", Rarity: "magic",
			Description: "Dr. Meringue's clinic keycard — unlocks the Rooftop Security Hatch ('unlock north' from Clinic).",
		}
	} else if z.ID == "z-guard" {
		drop = &RoomItem{
			ID: "quarantine-key", Name: "Quarantine Gate Key", Kind: "key", Rarity: "magic",
			Description: "Heavy brass gate key — unlocks sealed quarantine doors ('unlock east' from Gate).",
		}
	} else if z.Kind == "boss" || roll < 28 {
		*magicFound++
		pool := []RoomItem{
			{ID: "drop-visor", Name: "Cracked Welder Visor", Kind: "head", Rarity: "magic", DefBonus: 2, Description: "Shielded helmet visor (+2 DEF)."},
			{ID: "drop-gloves", Name: "Sugar-Grip Baker Mitts", Kind: "hands", Rarity: "magic", AtkBonus: 1, DefBonus: 2, Description: "Padded heavy mitts (+1 ATK, +2 DEF)."},
			{ID: "drop-trinket", Name: "Lucky 1989 Arcade Token", Kind: "trinket", Rarity: "magic", AtkBonus: 1, CritBonus: 12, Description: "Warm brass token (+1 ATK, +12% Crit)."},
			{ID: "drop-tea", Name: "Spiced Ginger Flask", Kind: "cure", Rarity: "common", Heal: 12, CureAmt: 35, Description: "Concentrated ginger tea (+12 HP, -35% Infection)."},
		}
		pick := pool[rng.Intn(len(pool))]
		drop = &pick
	}
	return Corpse{
		ID:        "corpse-" + z.ID,
		Name:      "Corpse of " + z.Name,
		Materials: 1 + rng.Intn(2),
		Score:     20 + rng.Intn(20),
		Parts:     parts,
		Item:      drop,
	}
}

func handleLoot(st *State, arg string, score *int) ([]string, []string) {
	rm := st.Rooms[st.RoomID]
	if len(rm.Corpses) == 0 {
		if len(rm.Items) > 0 {
			return handleTake(st, arg, score)
		}
		return []string{"No lootable corpses or loose items here. Defeat a Sweets Zombie or try 'scavenge'!"}, nil
	}
	idx := 0
	q := strings.ToLower(strings.TrimSpace(arg))
	if q != "" {
		for i, cp := range rm.Corpses {
			if strings.Contains(strings.ToLower(cp.Name), q) {
				idx = i
				break
			}
		}
	}
	cp := rm.Corpses[idx]
	rm.Corpses = append(rm.Corpses[:idx], rm.Corpses[idx+1:]...)
	st.Rooms[st.RoomID] = rm
	st.Materials += cp.Materials
	*score += cp.Score
	if st.Parts == nil {
		st.Parts = map[string]int{}
	}
	for _, p := range cp.Parts {
		st.Parts[p]++
	}
	lines := []string{
		fmt.Sprintf("🎒 LOOT [%s]: +%d Materials, parts [%s], +%d score!", cp.Name, cp.Materials, strings.Join(cp.Parts, ", "), cp.Score),
	}
	if cp.Item != nil {
		st.Inventory = append(st.Inventory, *cp.Item)
		lines = append(lines, fmt.Sprintf("  ✨ Found [%s] (%s): %s", cp.Item.Name, strings.ToUpper(cp.Item.Kind), cp.Item.Description))
	}
	return lines, []string{"loot"}
}

func handleTake(st *State, arg string, score *int) ([]string, []string) {
	rm := st.Rooms[st.RoomID]
	foundIdx := -1
	q := strings.ToLower(strings.TrimSpace(arg))
	for i, it := range rm.Items {
		if q == "" || strings.Contains(strings.ToLower(it.Name), q) || strings.Contains(strings.ToLower(it.ID), q) {
			foundIdx = i
			break
		}
	}
	if foundIdx < 0 {
		return []string{"Nothing matching that on the floor. Try 'scavenge' to search cabinets!"}, nil
	}
	it := rm.Items[foundIdx]
	rm.Items = append(rm.Items[:foundIdx], rm.Items[foundIdx+1:]...)
	st.Rooms[st.RoomID] = rm
	st.Inventory = append(st.Inventory, it)
	*score += 35
	return []string{fmt.Sprintf("Picked up [%s]: %s (+35 score)", it.Name, it.Description)}, []string{"loot"}
}

func handleFlee(c *Cartridge, st *State, sessID, playerName, avatarName string, now int64, rng *cartridge.RNG) ([]string, []string) {
	rm := st.Rooms[st.RoomID]
	lines := []string{}
	sfx := []string{"step"}
	if st.ActiveSiege != nil && st.ActiveSiege.Active && st.ActiveSiege.RoomID == st.RoomID {
		st.ActiveSiege = nil
		lines = append(lines, "You abandon the siege perimeter and bolt for the exits!")
	}
	if len(rm.Zombies) > 0 {
		st.Noise = min(100, st.Noise+12)
		scratchChance := 35
		if st.Guarding || st.Path == "Ruthless Scavenger" {
			scratchChance = 15
		}
		if rng.Intn(100) < scratchChance {
			dmg := max(1, rm.Zombies[0].ATK-st.DEF/2)
			st.HP -= dmg
			lines = append(lines, fmt.Sprintf("[!] Parting scratch from %s as you bolt! (-%d HP, Noise %d%%)", rm.Zombies[0].Name, dmg, st.Noise))
			sfx = append(sfx, "hit")
		}
	}
	st.Guarding = false
	for _, dir := range []string{"north", "south", "east", "west", "up", "down"} {
		if nextID, ok := rm.Exits[dir]; ok {
			if lock, locked := rm.LockedExits[dir]; locked && !lock.Unlocked {
				continue
			}
			st.RoomID = nextID
			c.recordPresence(sessID, playerName, avatarName, nextID, now)
			lines = append(lines, fmt.Sprintf("You sprint %s away from the sweet-crazed mob!", dir))
			lines = append(lines, c.describeBuilding(st, sessID)...)
			return lines, sfx
		}
	}
	return append(lines, "No unlocked escape route!"), sfx
}

// startSiege launches a multi-round Horde Siege on the current claimed safehouse.
func startSiege(st *State, rng *cartridge.RNG, reason string) []string {
	totalWaves := 2
	if st.TimeOfDay == "Night" || st.Noise >= 70 || st.Expansions.SurvivorNetwork >= 2 {
		totalWaves = 3
	}
	hp := 22 + rng.Intn(10) + st.Level*3
	st.ActiveSiege = &ActiveSiege{
		Active:     true,
		RoomID:     st.RoomID,
		Wave:       1,
		TotalWaves: totalWaves,
		HordeHP:    hp,
		MaxHordeHP: hp,
	}
	return []string{
		fmt.Sprintf("🚨 [SIEGE] HORDE SIEGE AT %s! (%s)", strings.ToUpper(st.Rooms[st.RoomID].Name), reason),
		fmt.Sprintf("  Wave 1/%d slams against the barricades (Horde %d/%d HP)! Use 'defend', 'attack', 'barricade', or 'guard'!", totalWaves, hp, hp),
	}
}

func handleDefend(c *Cartridge, st *State, rng *cartridge.RNG, score *int, sweetsSlain *int) ([]string, []string) {
	_, safe := st.Safehouses[st.RoomID]
	if !safe {
		return []string{"You can only run 'defend' inside a claimed safehouse! (Use 'guard' to take a defensive combat stance anywhere.)"}, nil
	}
	if st.ActiveSiege == nil || !st.ActiveSiege.Active || st.ActiveSiege.RoomID != st.RoomID {
		intro := startSiege(st, rng, "Perimeter Alarm Triggered")
		roundLines, sfx := handleSiegeRound(c, st, "defend", rng, score, sweetsSlain)
		return append(intro, roundLines...), sfx
	}
	return handleSiegeRound(c, st, "defend", rng, score, sweetsSlain)
}

func handleSiegeRound(c *Cartridge, st *State, mode string, rng *cartridge.RNG, score *int, sweetsSlain *int) ([]string, []string) {
	sh, safe := st.Safehouses[st.RoomID]
	if !safe || st.ActiveSiege == nil || !st.ActiveSiege.Active {
		return []string{"No active siege here."}, nil
	}
	recalcStats(st)
	sg := st.ActiveSiege
	lines := []string{}
	sfx := []string{"sweet_splat"}

	dmg := st.ATK + 6 + rng.Intn(6)
	if mode == "attack" {
		dmg += 4
	}
	if hasStructure(sh, "turret") {
		turretDmg := 7
		if st.Path == "Fortress Architect" || hasPerk(st, "field-engineer") {
			turretDmg += 3
		}
		dmg += turretDmg
		lines = append(lines, fmt.Sprintf("  🔫 Automated Turret rakes the horde for +%d dmg!", turretDmg))
	}
	if hasStructure(sh, "rail-mortar") {
		dmg += 10
		lines = append(lines, "  💥 Rail-Mortar shells the courtyard for +10 dmg!")
	}
	sg.HordeHP -= dmg
	lines = append(lines, fmt.Sprintf("🛡️ [SIEGE Wave %d/%d] You hammer the advancing sweets mob for [%d] dmg! (Horde %d/%d HP)", sg.Wave, sg.TotalWaves, dmg, max(0, sg.HordeHP), sg.MaxHordeHP))

	if sg.HordeHP <= 0 {
		*sweetsSlain += 2
		st.Kills += 2
		st.XP += 22
		if sg.Wave < sg.TotalWaves {
			sg.Wave++
			nextHP := 24 + sg.Wave*6 + rng.Intn(8)
			sg.HordeHP = nextHP
			sg.MaxHordeHP = nextHP
			lines = append(lines, fmt.Sprintf("  🔥 Wave cleared! Wave %d/%d surges out of the frosting mist (Horde %d/%d HP)!", sg.Wave, sg.TotalWaves, nextHP, nextHP))
		} else {
			st.ActiveSiege = nil
			matReward := 3
			if hasStructure(sh, "solar-gen") {
				matReward += 2
			}
			ptsReward := 140 + st.Expansions.SurvivorNetwork*45
			if hasStructure(sh, "rail-mortar") || st.Expansions.SurvivorNetwork >= 3 {
				ptsReward *= 2
			}
			st.Materials += matReward
			parts := awardRandomParts(st, 2, rng)
			*score += ptsReward
			st.Noise = max(0, st.Noise-18)
			sfx = append(sfx, "level_up")
			lines = append(lines, fmt.Sprintf("🏆 [SIEGE VICTORY] All %d waves broken! Safehouse %d/%d HP · +%d Materials · parts [%s] · +%d score!", sg.TotalWaves, sh.DefenseHP, sh.MaxDefense, matReward, strings.Join(parts, ", "), ptsReward))
			return lines, sfx
		}
	}

	// Horde counter-presses barricades and splashes player
	wallDmg := max(2, 5+sg.Wave*2-sh.DefenseHP/25)
	if mode == "defend" {
		wallDmg = max(1, wallDmg-2)
	}
	sh.DefenseHP = max(5, sh.DefenseHP-wallDmg)
	c.saveSafehouse(sh)
	st.Safehouses[st.RoomID] = sh

	pDmg := max(1, 3+sg.Wave-st.DEF/2)
	if st.Guarding {
		pDmg = max(1, pDmg/2)
		st.Guarding = false
	}
	st.HP -= pDmg
	lines = append(lines, fmt.Sprintf("  [!] Horde batters the barricades (-%d DefenseHP -> %d/%d) and splashes you for %d dmg!", wallDmg, sh.DefenseHP, sh.MaxDefense, pDmg))
	return lines, sfx
}
