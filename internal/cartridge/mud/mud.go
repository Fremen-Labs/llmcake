// Package mud implements Cartridge #2: THE BAKERY BELOW: CRUMB ZERO —
// a hidden 1989 Sweets Zombie survival MUD inspired by classic DikuMUD,
// Aardwolf, Procedural Realms, Discworld MUD, and HellMOO.
package mud

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"llmcake/internal/cartridge"
	"llmcake/internal/jsonx"
)

const CartridgeID = "hidden-mud"

// Cartridge implements cartridge.Cartridge for CRUMB ZERO.
type Cartridge struct {
	store *cartridge.Store
}

// New returns a new CRUMB ZERO hidden MUD cartridge backed by store.
func New(store *cartridge.Store) *Cartridge {
	return &Cartridge{store: store}
}

// Meta returns the hidden cartridge catalog metadata.
func (c *Cartridge) Meta() cartridge.CartridgeMeta {
	return cartridge.CartridgeMeta{
		ID:            CartridgeID,
		Title:         "THE BAKERY BELOW: CRUMB ZERO",
		Subtitle:      "Hidden 1989 Sweets Zombie Survival MUD — scavenge, fortify buildings & cure the outbreak",
		Genre:         "mud",
		UnlockSlices:  10,
		Hidden:        true,
		DiscoveryHint: "Click the blinking >_ LED on the arcade bezel, type 'xyzzy', or enter the Konami code.",
		BotPlayable:   true,
		HumanPlayable: true,
		MusicTrack:    "mud",
		Version:       "6.0.0",
	}
}

// RoomItem is scavenged gear, weapon, armor, head, hands, trinket, key, consumable, or cure item.
type RoomItem struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	Rarity      string `json:"rarity"`
	AtkBonus    int    `json:"atk_bonus,omitempty"`
	DefBonus    int    `json:"def_bonus,omitempty"`
	CritBonus   int    `json:"crit_bonus,omitempty"`
	Heal        int    `json:"heal,omitempty"`
	CureAmt     int    `json:"cure_amt,omitempty"`
	SourceCake  string `json:"source_cake,omitempty"`
	Description string `json:"description"`
}

// Corpse is a lootable fallen Sweets Zombie left on the room floor.
type Corpse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Materials int       `json:"materials"`
	Score     int       `json:"score"`
	Parts     []string  `json:"parts,omitempty"`
	Item      *RoomItem `json:"item,omitempty"`
}

// LockedExit describes a locked doorway requiring a key or crafted Bypass Keycard.
type LockedExit struct {
	KeyID    string `json:"key_id"`
	KeyName  string `json:"key_name"`
	DoorName string `json:"door_name"`
	Unlocked bool   `json:"unlocked"`
}

// ActiveSiege tracks a multi-round Horde Siege against a claimed safehouse.
type ActiveSiege struct {
	Active     bool   `json:"active"`
	RoomID     string `json:"room_id"`
	Wave       int    `json:"wave"`
	TotalWaves int    `json:"total_waves"`
	HordeHP    int    `json:"horde_hp"`
	MaxHordeHP int    `json:"max_horde_hp"`
}

// QuestState tracks one multi-step survivor quest.
type QuestState struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Giver     string `json:"giver"`
	Objective string `json:"objective"`
	Status    string `json:"status"`
}

// Zombie is a Sweets Zombie infected by the rat-poison cake batch.
type Zombie struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	HP         int    `json:"hp"`
	MaxHP      int    `json:"max_hp"`
	ATK        int    `json:"atk"`
	DEF        int    `json:"def"`
	InfectBite int    `json:"infect_bite"`
	XP         int    `json:"xp"`
	Score      int    `json:"score"`
	Quip       string `json:"quip"`
}

// SurvivorNPC is an uninfected town survivor offering quests & branching choices.
type SurvivorNPC struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Role        string `json:"role"`
	Description string `json:"description"`
	Resolved    bool   `json:"resolved"`
}

// BuildingPuzzle is a story-changing, cake-granting survival puzzle in a building.
type BuildingPuzzle struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Prompt      string `json:"prompt"`
	Hint        string `json:"hint"`
	Answer      string `json:"-"`
	StoryReveal string `json:"story_reveal"`
	StoryArc    string `json:"story_arc"`
	Solved      bool   `json:"solved"`
}

// Building is one interconnected town location in Crumb Zero.
type Building struct {
	ID          string                `json:"id"`
	Code        string                `json:"code"`
	Name        string                `json:"name"`
	Description string                `json:"description"`
	Exits       map[string]string     `json:"exits"`
	LockedExits map[string]LockedExit `json:"locked_exits,omitempty"`
	Items       []RoomItem            `json:"items"`
	Corpses     []Corpse              `json:"corpses,omitempty"`
	Zombies     []Zombie              `json:"zombies"`
	Survivor    *SurvivorNPC          `json:"survivor,omitempty"`
	Puzzle      *BuildingPuzzle       `json:"puzzle,omitempty"`
	Scavenged   int                   `json:"scavenged"`
	SourceCake  string                `json:"source_cake,omitempty"`
	SecretHint  string                `json:"secret_hint,omitempty"`
	SecretFound bool                  `json:"secret_found,omitempty"`
}

// State is the serialized session state for CRUMB ZERO.
type State struct {
	RoomID            string                            `json:"room_id"`
	HP                int                               `json:"hp"`
	MaxHP             int                               `json:"max_hp"`
	Infection         int                               `json:"infection"`
	BaseATK           int                               `json:"base_atk,omitempty"`
	BaseDEF           int                               `json:"base_def,omitempty"`
	ATK               int                               `json:"atk"`
	DEF               int                               `json:"def"`
	Level             int                               `json:"level"`
	XP                int                               `json:"xp"`
	NextXP            int                               `json:"next_xp"`
	Noise             int                               `json:"noise"`
	Materials         int                               `json:"materials"`
	Herbs             int                               `json:"herbs"`
	Parts             map[string]int                    `json:"parts,omitempty"`
	Reputation        int                               `json:"reputation"`
	Path              string                            `json:"path"`
	Kills             int                               `json:"kills"`
	SurvivorsRescued  int                               `json:"survivors_rescued"`
	AntidoteReady     bool                              `json:"antidote_ready"`
	VictoryEnding     string                            `json:"victory_ending,omitempty"`
	EquippedWep       string                            `json:"equipped_weapon"`
	EquippedWepRarity string                            `json:"equipped_weapon_rarity"`
	EquippedArm       string                            `json:"equipped_armor"`
	EquippedArmRarity string                            `json:"equipped_armor_rarity"`
	Equipment         map[string]RoomItem               `json:"equipment,omitempty"`
	StoryArc          string                            `json:"story_arc"`
	PuzzlesSolved     int                               `json:"puzzles_solved"`
	HazardMod         string                            `json:"hazard_mod"`
	Day               int                               `json:"day,omitempty"`
	TimeOfDay         string                            `json:"time_of_day,omitempty"`
	TickCount         int                               `json:"tick_count,omitempty"`
	Guarding          bool                              `json:"guarding,omitempty"`
	SlowedTurns       int                               `json:"slowed_turns,omitempty"`
	ActiveSiege       *ActiveSiege                      `json:"active_siege,omitempty"`
	Quests            map[string]QuestState             `json:"quests,omitempty"`
	Perks             []string                          `json:"perks,omitempty"`
	PerkPoints        int                               `json:"perk_points,omitempty"`
	TutorialStep      int                               `json:"tutorial_step,omitempty"`
	TutorialDone      bool                              `json:"tutorial_done,omitempty"`
	Inventory         []RoomItem                        `json:"inventory"`
	Rooms             map[string]Building               `json:"rooms"`
	Safehouses        map[string]cartridge.MUDSafehouse `json:"safehouses"`
	Visited           map[string]bool                   `json:"visited"`
	Supplied          map[string]bool                   `json:"supplied,omitempty"`
	Expansions        cartridge.MUDExpansions           `json:"expansions"`
	RNGState          int64                             `json:"rng_state"`
}

func normalizeState(st *State) {
	if st.Day <= 0 {
		st.Day = 1
	}
	if st.TimeOfDay == "" {
		st.TimeOfDay = "Dusk"
	}
	if st.HazardMod == "" {
		st.HazardMod = "Clear Night"
	}
	if st.Parts == nil {
		st.Parts = map[string]int{}
	}
	if st.Quests == nil {
		st.Quests = map[string]QuestState{}
	}
	if st.Visited == nil {
		st.Visited = map[string]bool{st.RoomID: true}
	}
	if st.Equipment == nil {
		st.Equipment = map[string]RoomItem{
			"weapon": {ID: "starter-pin", Name: fallbackStr(st.EquippedWep, "Cast-Iron Rolling Pin"), Kind: "weapon", Rarity: defaultRarity(st.EquippedWepRarity), AtkBonus: 0, Description: "Reliable baker's sidearm."},
			"armor":  {ID: "starter-apron", Name: fallbackStr(st.EquippedArm, "Canvas Baker Apron"), Kind: "armor", Rarity: defaultRarity(st.EquippedArmRarity), DefBonus: 0, Description: "Heavy flour-dusted work apron."},
		}
	}
	if st.BaseATK <= 0 {
		st.BaseATK = 7 + max(0, st.Level-1)*2
	}
	if st.BaseDEF <= 0 {
		st.BaseDEF = 2 + max(0, st.Level-1)/2
	}
	recalcStats(st)
}

func fallbackStr(s, def string) string {
	if strings.TrimSpace(s) == "" {
		return def
	}
	return s
}

// Start boots a player or bot into CRUMB ZERO with their ASCII avatar & outbreak briefing.
func (c *Cartridge) Start(_ context.Context, opts cartridge.StartOptions) (cartridge.SessionState, error) {
	seedOverride := opts.SeedOverride
	hasSeed := opts.HasSeed
	if !hasSeed {
		seedOverride = cartridge.CryptoSeed()
		hasSeed = true
	}
	seed, attributed := cartridge.BuildAttribution(opts.Claims, opts.Catalog, seedOverride, hasSeed)
	ascii := cartridge.RenderASCII(opts.Avatar)
	playerName := strings.TrimSpace(opts.PlayerName)
	if playerName == "" {
		playerName = opts.Avatar.Name
	}
	now := opts.NowUnixMs
	if now == 0 {
		now = time.Now().UnixMilli()
	}

	wing := cartridge.FindAttribution(attributed, "wing_theme")
	potion := cartridge.FindAttribution(attributed, "consumable")
	rngInit := cartridge.NewRNG(seed)
	hazards := []string{"Clear Night", "Sugar Fog", "Rolling Blackout", "Siren Loop"}
	hazardMod := hazards[rngInit.Intn(len(hazards))]
	rooms := buildTown(attributed, opts.MUDExpansions, rngInit)
	world := c.readWorld()
	safehouses := copySafehouses(world.Safehouses)

	starterWep := RoomItem{ID: "starter-pin", Name: "Cast-Iron Rolling Pin", Kind: "weapon", Rarity: "common", AtkBonus: 0, Description: "Heavy 1989 bakery rolling pin."}
	starterArm := RoomItem{ID: "starter-apron", Name: "Canvas Baker Apron", Kind: "armor", Rarity: "common", DefBonus: 0, Description: "Thick canvas baker's apron."}

	st := State{
		RoomID:            "bakery",
		HP:                42,
		MaxHP:             42,
		Infection:         0,
		BaseATK:           7,
		BaseDEF:           2,
		ATK:               7,
		DEF:               2,
		Level:             1,
		XP:                0,
		NextXP:            40,
		Noise:             10,
		Materials:         4,
		Herbs:             2,
		Parts:             map[string]int{"scrap": 2, "wiring": 1},
		Reputation:        0,
		Path:              "Unaligned Survivor",
		EquippedWep:       starterWep.Name,
		EquippedWepRarity: "common",
		EquippedArm:       starterArm.Name,
		EquippedArmRarity: "common",
		Equipment: map[string]RoomItem{
			"weapon": starterWep,
			"armor":  starterArm,
		},
		StoryArc:     "The Outbreak Night",
		HazardMod:    hazardMod,
		Day:          1,
		TimeOfDay:    "Dusk",
		Quests:       map[string]QuestState{},
		TutorialStep: 1,
		Inventory: []RoomItem{
			{ID: "ginger-tea", Name: "Ginger Antidote", Kind: "cure", Heal: 8, CureAmt: 35, SourceCake: potion.CakeName, Description: "Purges 35% Sweets Zombie infection and restores +8 HP."},
		},
		Rooms:      rooms,
		Safehouses: safehouses,
		Visited:    map[string]bool{"bakery": true},
		Expansions: opts.MUDExpansions,
		RNGState:   seed,
	}

	c.recordPresence(opts.SessionID, playerName, opts.Avatar.Name, st.RoomID, now)

	banner := []string{
		"============================================================",
		"   THE BAKERY BELOW: CRUMB ZERO  [1989 SURVIVAL MUD v6.0]   ",
		"============================================================",
		fmt.Sprintf("CONNECT 2400 BAUD... Welcome, %s (%s)!", playerName, opts.Avatar.Name),
		fmt.Sprintf("OUTBREAK BRIEF: A baker mistook expired rat poison for baking powder in a batch of %s.", wing.CakeName),
		"Tragically, it tasted AMAZING. Everyone who ate it turned into a Sweets Zombie craving more!",
		fmt.Sprintf("HAZARD FORECAST: [%s] · Day 1 Dusk · 5 Equipment Slots · Crafting Workbench Ready.", hazardMod),
		"------------------------------------------------------------",
	}
	banner = append(banner, c.describeBuilding(&st, opts.SessionID)...)
	banner = append(banner, tutorialPrompt(1))

	rawState, err := jsonx.Encode(st)
	if err != nil {
		return cartridge.SessionState{}, err
	}

	return cartridge.SessionState{
		ID:              opts.SessionID,
		CartridgeID:     CartridgeID,
		Status:          "active",
		Turn:            0,
		Score:           15,
		PlayerName:      playerName,
		BotID:           opts.BotID,
		Seed:            seed,
		SeedCode:        cartridge.FormatSeedCode(CartridgeID, seed),
		IsDaily:         opts.IsDaily,
		DailyRanked:     opts.DailyRanked,
		DailyDate:       opts.DailyDate,
		Avatar:          opts.Avatar,
		AvatarASCII:     ascii,
		AttributedCakes: attributed,
		State:           json.RawMessage(rawState),
		Log:             banner,
		CreatedUnixMs:   now,
		UpdatedUnixMs:   now,
	}, nil
}

// Step parses and executes one CRUMB ZERO survival MUD command.
func (c *Cartridge) Step(_ context.Context, sess cartridge.SessionState, act cartridge.ActionRequest) (cartridge.ActionResponse, error) {
	if sess.Status != "active" {
		return cartridge.ActionResponse{}, cartridge.ErrSessionEnded
	}
	var st State
	if err := json.Unmarshal(sess.State, &st); err != nil {
		return cartridge.ActionResponse{}, fmt.Errorf("mud: decode state: %w", err)
	}
	normalizeState(&st)

	now := time.Now().UnixMilli()
	rng := cartridge.NewRNG(st.RNGState + int64(sess.Turn+1)*97)

	st.Safehouses = copySafehouses(c.readWorld().Safehouses)

	rawCmd := strings.TrimSpace(act.Command)
	if rawCmd == "" {
		if act.Dir != "" {
			rawCmd = act.Dir
		} else if act.Type != "" {
			rawCmd = strings.TrimSpace(act.Type + " " + act.Target + " " + act.Item)
		}
	}
	if rawCmd == "" {
		rawCmd = "look"
	}

	parts := strings.Fields(rawCmd)
	rawVerb := strings.ToLower(parts[0])
	arg := strings.TrimSpace(strings.TrimPrefix(rawCmd, parts[0]))
	verb, known := resolveVerb(rawVerb)

	lines := []string{}
	if verb != "tick" {
		lines = append(lines, "> "+rawCmd)
	}
	invBefore := append([]RoomItem(nil), st.Inventory...)
	equippedBefore := ""
	if st.Equipment != nil {
		equippedBefore = st.Equipment["weapon"].ID
	}
	sfx := []string{}

	var (
		sweetsSlain       int
		loreRead          int
		graffitiAdded     int
		claimedBuilding   int
		builtStructure    int
		curedInfection    int
		rescuedSurvivor   int
		humanitySaved     int
		magicFound        int
		legendaryFound    int
		puzzlesSolved     int
		storyBranches     int
		puzzleCakeGranted bool
		puzzleCakeName    string
	)

	if !known {
		lines = append(lines, suggestCommand(rawVerb))
	} else {
		switch verb {
		case "tick":
			tLines, tSfx := handleTick(&st, rng)
			lines = append(lines, tLines...)
			sfx = append(sfx, tSfx...)

		case "look":
			lines = append(lines, c.describeBuilding(&st, sess.ID)...)

		case "scan":
			lines = append(lines, handleScan(&st)...)

		case "north", "south", "east", "west", "up", "down":
			mLines, mSfx := handleMove(c, &st, verb, sess.ID, sess.PlayerName, sess.Avatar.Name, now, &sess.Score)
			lines = append(lines, mLines...)
			sfx = append(sfx, mSfx...)

		case "unlock":
			uLines, uSfx := handleUnlock(&st, arg, &sess.Score)
			lines = append(lines, uLines...)
			sfx = append(sfx, uSfx...)

		case "search":
			if sLines, sSfx, found := handleSearchSecret(&st, &sess.Score); found {
				lines = append(lines, sLines...)
				sfx = append(sfx, sSfx...)
				break
			}
			fallthrough

		case "scavenge":
			rm := st.Rooms[st.RoomID]
			if rm.Scavenged >= 3 {
				lines = append(lines, "You've already picked this building clean. Move on to another block!")
			} else {
				rm.Scavenged++
				st.Rooms[st.RoomID] = rm
				matGain := 2 + rng.Intn(3)
				herbGain := 1 + rng.Intn(2)
				partsCount := 1
				if st.Path == "Ruthless Scavenger" || st.Reputation <= -15 {
					partsCount++
				}
				foundParts := awardRandomParts(&st, partsCount, rng)
				st.Materials += matGain
				st.Herbs += herbGain
				noiseBump := 8
				if st.HazardMod == "Siren Loop" {
					noiseBump += 4
				}
				st.Noise = min(100, st.Noise+noiseBump)
				sess.Score += 30
				sfx = append(sfx, "loot")
				lines = append(lines, fmt.Sprintf("You rummage through dusty display cases: +%d Scrap Materials, +%d Antidote Herbs, parts [%s] (+30 score, Noise %d%%).", matGain, herbGain, strings.Join(foundParts, ", "), st.Noise))
				gearRoll := rng.Intn(100)
				legOdds := 8 + st.Expansions.OuterDistricts*5 + st.Expansions.UndergroundTunnels*8
				magOdds := 30 + st.Expansions.OuterDistricts*8 + st.Expansions.UndergroundTunnels*10
				if gearRoll < legOdds {
					legendaryFound++
					item := RoomItem{
						ID: "leg-" + fmt.Sprintf("%d", sess.Turn), Name: "Baker-King's Sourdough Halberd", Kind: "weapon", Rarity: "legendary",
						AtkBonus: 9, Description: "Legendary anti-zombie cleaver forged from cast iron (+9 ATK).",
					}
					if rng.Intn(2) == 0 {
						item = RoomItem{
							ID: "leg-" + fmt.Sprintf("%d", sess.Turn), Name: "Hazmat Confectioner Exo-Suit", Kind: "armor", Rarity: "legendary",
							DefBonus: 7, Description: "Legendary sealed bakery riot suit (+7 DEF).",
						}
					}
					st.Inventory = append(st.Inventory, item)
					lines = append(lines, fmt.Sprintf("👑 LEGENDARY CACHE FOUND: [%s] added to backpack! Type 'equip %s'!", item.Name, item.Name))
				} else if gearRoll < magOdds {
					magicFound++
					item := RoomItem{
						ID: "mag-" + fmt.Sprintf("%d", sess.Turn), Name: "Cryo-Frosting Crowbar", Kind: "weapon", Rarity: "magic",
						AtkBonus: 6, Description: "Magic frost-chilled crowbar (+6 ATK).",
					}
					if rng.Intn(2) == 0 {
						item = RoomItem{
							ID: "mag-" + fmt.Sprintf("%d", sess.Turn), Name: "Caramel-Kevlar Apron", Kind: "armor", Rarity: "magic",
							DefBonus: 4, Description: "Magic glazed ballistic apron (+4 DEF).",
						}
					}
					st.Inventory = append(st.Inventory, item)
					lines = append(lines, fmt.Sprintf("✨ MAGIC CACHE FOUND: [%s] added to backpack! Type 'equip %s'!", item.Name, item.Name))
				}
			}

		case "examine":
			lines = append(lines, handleExamine(&st, arg)...)

		case "consider":
			lines = append(lines, handleConsider(&st, arg)...)

		case "attack":
			aLines, aSfx := handleAttack(c, &st, arg, rng, &sess.Score, &sweetsSlain, &magicFound)
			lines = append(lines, aLines...)
			sfx = append(sfx, aSfx...)

		case "guard":
			gLines, gSfx := handleGuard(&st)
			lines = append(lines, gLines...)
			sfx = append(sfx, gSfx...)

		case "defend":
			dLines, dSfx := handleDefend(c, &st, rng, &sess.Score, &sweetsSlain)
			lines = append(lines, dLines...)
			sfx = append(sfx, dSfx...)

		case "flee":
			fLines, fSfx := handleFlee(c, &st, sess.ID, sess.PlayerName, sess.Avatar.Name, now, rng)
			lines = append(lines, fLines...)
			sfx = append(sfx, fSfx...)

		case "sneak":
			drop := 25
			if st.HazardMod == "Sugar Fog" {
				drop = 35
			}
			st.Noise = max(0, st.Noise-drop)
			lines = append(lines, fmt.Sprintf("You duck behind flour sacks and muffle your steps. District Noise drops to %d%%.", st.Noise))
			sfx = append(sfx, "step")

		case "loot":
			lLines, lSfx := handleLoot(&st, arg, &sess.Score)
			lines = append(lines, lLines...)
			sfx = append(sfx, lSfx...)

		case "take":
			tLines, tSfx := handleTake(&st, arg, &sess.Score)
			lines = append(lines, tLines...)
			sfx = append(sfx, tSfx...)

		case "equip":
			eLines, eSfx := handleEquip(&st, arg)
			lines = append(lines, eLines...)
			sfx = append(sfx, eSfx...)

		case "equipment":
			lines = append(lines, handleEquipment(&st)...)

		case "recipes":
			lines = append(lines, handleRecipes(&st)...)

		case "craft":
			cLines, cSfx := handleCraft(&st, arg, &sess.Score, &humanitySaved)
			lines = append(lines, cLines...)
			sfx = append(sfx, cSfx...)

		case "claim":
			rm := st.Rooms[st.RoomID]
			if len(rm.Zombies) > 0 {
				lines = append(lines, "Clear all Sweets Zombies from this building before claiming it as a safehouse!")
			} else if _, exists := st.Safehouses[st.RoomID]; exists {
				lines = append(lines, "This building is already a fortified Safehouse! Use 'barricade' or 'build <watchtower|medbay|turret|bakery-lab>'.")
			} else if st.Materials < 2 {
				lines = append(lines, "Need 2 Scrap Materials to bolt the doors and claim a safehouse (try 'scavenge').")
			} else {
				st.Materials -= 2
				maxDef := 80 + st.Expansions.FortressBlueprints*20
				sh := cartridge.MUDSafehouse{
					RoomID:      st.RoomID,
					Owner:       sess.PlayerName,
					BotID:       sess.BotID,
					DefenseHP:   min(maxDef, 35+st.Expansions.FortressBlueprints*5),
					MaxDefense:  maxDef,
					Structures:  []string{},
					ClaimedAtMs: now,
				}
				c.saveSafehouse(sh)
				st.Safehouses[st.RoomID] = sh
				claimedBuilding++
				updatePath(&st, "Fortress Architect")
				sess.Score += 120
				sfx = append(sfx, "shrine")
				lines = append(lines, fmt.Sprintf("🏰 SAFEHOUSE CLAIMED! %s is now fortified by %s (Defense %d/%d HP, +120 score). Shared across all explorers!", rm.Name, sess.PlayerName, sh.DefenseHP, sh.MaxDefense))
			}

		case "barricade":
			sh, safe := st.Safehouses[st.RoomID]
			matCost := 2
			bonusDef := 20
			if st.Path == "Fortress Architect" {
				matCost = 1
				bonusDef += 10
			}
			if hasPerk(&st, "field-engineer") {
				bonusDef += 5
			}
			if !safe {
				lines = append(lines, "Claim this building first ('claim') before adding barricades!")
			} else if st.Materials < matCost {
				lines = append(lines, fmt.Sprintf("Need %d Scrap Material(s) to reinforce the barricades.", matCost))
			} else {
				st.Materials -= matCost
				sh.DefenseHP = min(sh.MaxDefense, sh.DefenseHP+bonusDef)
				c.saveSafehouse(sh)
				st.Safehouses[st.RoomID] = sh
				sess.Score += 55
				sfx = append(sfx, "step")
				lines = append(lines, fmt.Sprintf("You nail steel baking sheets over the windows! Safehouse Defense: %d/%d HP (+55 score).", sh.DefenseHP, sh.MaxDefense))
			}

		case "build":
			sh, safe := st.Safehouses[st.RoomID]
			kind := strings.ToLower(strings.TrimSpace(arg))
			valid := map[string]string{
				"watchtower": "Reveals adjacent threats & cuts Noise.",
				"medbay":     "Auto-heals +8 HP whenever you enter this safehouse.",
				"turret":     "Blasts Sweets Zombies during 'defend' sieges.",
				"bakery-lab": "Unlocks 'craft great-antidote' to cure the outbreak!",
			}
			if st.Expansions.FortressBlueprints >= 1 {
				valid["solar-gen"] = "Powers the block during Rolling Blackouts & adds +2 Materials on 'defend'."
			}
			if st.Expansions.FortressBlueprints >= 2 {
				valid["triage-ward"] = "Auto-heals +12 HP and purges -15% Infection on entry."
			}
			if st.Expansions.FortressBlueprints >= 3 {
				valid["rail-mortar"] = "Doubles 'defend' siege score rewards & hammers hordes!"
			}
			desc, ok := valid[kind]
			if !safe {
				lines = append(lines, "Claim this building as a safehouse first ('claim')!")
			} else if !ok {
				opts := "watchtower | medbay | turret | bakery-lab"
				if st.Expansions.FortressBlueprints >= 1 {
					opts += " | solar-gen"
				}
				if st.Expansions.FortressBlueprints >= 2 {
					opts += " | triage-ward"
				}
				if st.Expansions.FortressBlueprints >= 3 {
					opts += " | rail-mortar"
				}
				lines = append(lines, "Build options (3 Materials each): "+opts)
			} else if hasStructure(sh, kind) {
				lines = append(lines, fmt.Sprintf("This safehouse already has a %s!", kind))
			} else if st.Materials < 3 {
				lines = append(lines, "Need 3 Scrap Materials to build "+kind+" (scavenge nearby buildings!).")
			} else {
				st.Materials -= 3
				sh.Structures = append(sh.Structures, kind)
				c.saveSafehouse(sh)
				st.Safehouses[st.RoomID] = sh
				builtStructure++
				updatePath(&st, "Fortress Architect")
				sess.Score += 140
				sfx = append(sfx, "level_up")
				lines = append(lines, fmt.Sprintf("🔨 BUILT [%s] in %s! %s (+140 score)", strings.ToUpper(kind), st.Rooms[st.RoomID].Name, desc))
			}

		case "talk":
			tLines, tSfx := handleTalk(&st, arg, &sess.Score)
			lines = append(lines, tLines...)
			sfx = append(sfx, tSfx...)

		case "quests":
			lines = append(lines, handleQuests(&st)...)

		case "perks":
			lines = append(lines, handlePerks(&st, arg)...)

		case "rescue", "trade", "raid":
			rm := st.Rooms[st.RoomID]
			if rm.Survivor == nil || rm.Survivor.Resolved {
				lines = append(lines, "There is no unsettled survivor here right now.")
			} else {
				rm.Survivor.Resolved = true
				st.Rooms[st.RoomID] = rm
				switch verb {
				case "rescue":
					bonus := st.Expansions.SurvivorNetwork
					st.Reputation += 20
					st.SurvivorsRescued++
					rescuedSurvivor++
					st.Herbs += 2 + bonus
					updatePath(&st, "Humanitarian Medic")
					sess.Score += 130 + bonus*35
					sfx = append(sfx, "shrine")
					lines = append(lines, fmt.Sprintf("❤️ You escort %s (%s) to safety! They gift you +%d Antidote Herbs. Path: %s (+%d score).", rm.Survivor.Name, rm.Survivor.Role, 2+bonus, st.Path, 130+bonus*35))
				case "trade":
					bonus := st.Expansions.SurvivorNetwork
					st.Reputation += 5
					st.Materials += 3 + bonus
					sess.Score += 75 + bonus*20
					sfx = append(sfx, "loot")
					lines = append(lines, fmt.Sprintf("🤝 You barter snacks with %s for +%d Scrap Materials (+%d score).", rm.Survivor.Name, 3+bonus, 75+bonus*20))
				case "raid":
					st.Reputation -= 20
					st.Materials += 5
					st.Herbs += 2
					updatePath(&st, "Ruthless Scavenger")
					sess.Score += 90
					sfx = append(sfx, "hit")
					lines = append(lines, fmt.Sprintf("💀 You raid %s's stash (+5 Materials, +2 Herbs). Word spreads fast — Path: %s.", rm.Survivor.Name, st.Path))
				}
			}

		case "supply":
			if st.Expansions.SurvivorNetwork < 1 {
				lines = append(lines, "Unlock Survivor Network Tier 1 in the Arcade to call roaming supply couriers!")
			} else if st.Supplied[st.RoomID] {
				lines = append(lines, "A Survivor Network courier already dropped supplies at this building.")
			} else {
				if st.Supplied == nil {
					st.Supplied = map[string]bool{}
				}
				st.Supplied[st.RoomID] = true
				mats := 2 + st.Expansions.SurvivorNetwork
				herbs := 1 + st.Expansions.SurvivorNetwork/2
				st.Materials += mats
				st.Herbs += herbs
				sess.Score += 60
				sfx = append(sfx, "loot")
				lines = append(lines, fmt.Sprintf("📦 SURVIVOR COURIER DROP: +%d Scrap Materials, +%d Antidote Herbs (+60 score)!", mats, herbs))
			}

		case "puzzle", "solve":
			rm := st.Rooms[st.RoomID]
			if rm.Puzzle == nil {
				lines = append(lines, "No interactive puzzle terminal in this building. Check Patient Zero Bakery, St. Ganache Clinic, Rooftop Radio Tower, or Bio-Containment Vault!")
			} else if rm.Puzzle.Solved {
				lines = append(lines, fmt.Sprintf("Puzzle [%s] is already solved! Story Arc: [%s].", rm.Puzzle.Title, st.StoryArc))
			} else {
				ans := strings.ToLower(strings.TrimSpace(arg))
				if ans == "" && strings.TrimSpace(act.Answer) != "" {
					ans = strings.ToLower(strings.TrimSpace(act.Answer))
				}
				if ans == "" {
					lines = append(lines, fmt.Sprintf("🧩 PUZZLE [%s]: %s (Hint: %s) -> Type 'solve <answer>'!", rm.Puzzle.Title, rm.Puzzle.Prompt, rm.Puzzle.Hint))
				} else if ans == mudPuzzleAnswer(rm.Puzzle.ID) {
					rm.Puzzle.Solved = true
					st.Rooms[st.RoomID] = rm
					st.PuzzlesSolved++
					st.StoryArc = rm.Puzzle.StoryArc
					puzzlesSolved++
					storyBranches++
					st.Herbs += 2
					sess.Score += 250
					sfx = append(sfx, "level_up")
					lines = append(lines, fmt.Sprintf("🧩 PUZZLE SOLVED [%s]! (+250 score, +2 Herbs) STORY SHIFT -> [%s]: %s", rm.Puzzle.Title, st.StoryArc, rm.Puzzle.StoryReveal))
					if c.store != nil {
						if granted, err := c.store.TryClaimPuzzleReward(rm.Puzzle.ID, 3); err == nil && granted {
							puzzleCakeGranted = true
							puzzleCakeName = rm.Puzzle.Title
							lines = append(lines, "🍰 BONUS CAKE SLICE EARNED for cracking this unique survival puzzle!")
						} else {
							lines = append(lines, "(Unique puzzle cake slice already claimed previously or daily puzzle cap reached — story & score still awarded!)")
						}
					}
					if st.PuzzlesSolved >= 2 && st.VictoryEnding == "" {
						st.VictoryEnding = "PATIENT ZERO TRUTH"
						humanitySaved++
						sess.Score += 650
						lines = append(lines, "🎉 SECRET VICTORY [PATIENT ZERO TRUTH]: Your decoded ciphers expose the expired-batch chain and broadcast the universal cinnamon-charcoal antidote formula! Humanity is saved! (+650 score)")
					}
				} else {
					lines = append(lines, fmt.Sprintf("Access Denied — '%s' is incorrect. Hint: %s", ans, rm.Puzzle.Hint))
					sfx = append(sfx, "hit")
				}
			}

		case "broadcast":
			if st.RoomID != "tower" {
				lines = append(lines, "Climb to the Rooftop Radio Tower ('tower') to broadcast a rescue signal!")
			} else if len(st.Rooms["tower"].Zombies) > 0 {
				lines = append(lines, "Clear the Sweets Zombies off the Rooftop Radio Tower before broadcasting!")
			} else {
				st.VictoryEnding = "RADIO RESCUE"
				humanitySaved++
				sess.Score += 550
				sfx = append(sfx, "level_up")
				lines = append(lines, "📡 VICTORY [RADIO RESCUE]: Your 1989 packet-radio distress beacon punches through the frosting storm! Rescue helicopters lock onto town and humanity is saved! (+550 score)")
			}

		case "use":
			foundIdx := -1
			q := strings.ToLower(strings.TrimSpace(arg))
			for i, it := range st.Inventory {
				if (it.Kind == "cure" || it.Kind == "consumable") && (q == "" || strings.Contains(strings.ToLower(it.Name), q) || (rawVerb == "cure" && it.Kind == "cure")) {
					foundIdx = i
					break
				}
			}
			if foundIdx < 0 {
				lines = append(lines, "No cure or consumable matching that. Try 'craft antidote' or 'recipes'!")
			} else {
				it := st.Inventory[foundIdx]
				st.Inventory = append(st.Inventory[:foundIdx], st.Inventory[foundIdx+1:]...)
				if it.Kind == "cure" {
					prevInf := st.Infection
					cureAmt := it.CureAmt
					healAmt := it.Heal
					if st.Path == "Humanitarian Medic" {
						cureAmt += 15
						healAmt = int(float64(healAmt) * 1.35)
					}
					st.Infection = max(0, st.Infection-cureAmt)
					st.HP = min(st.MaxHP, st.HP+healAmt)
					if prevInf > 0 {
						curedInfection++
					}
					sfx = append(sfx, "shrine")
					lines = append(lines, fmt.Sprintf("You take %s! Infection drops %d%% -> %d%% (+%d HP).", it.Name, prevInf, st.Infection, healAmt))
				} else if it.ID == "crafted-barricade-kit" {
					if sh, safe := st.Safehouses[st.RoomID]; safe {
						sh.DefenseHP = min(sh.MaxDefense, sh.DefenseHP+it.DefBonus)
						c.saveSafehouse(sh)
						st.Safehouses[st.RoomID] = sh
						sfx = append(sfx, "shrine")
						lines = append(lines, fmt.Sprintf("⚡ Deployed %s! Safehouse Defense surged to %d/%d HP!", it.Name, sh.DefenseHP, sh.MaxDefense))
					} else {
						st.Inventory = append(st.Inventory, it)
						lines = append(lines, "Deploy a Reinforced Barricade Kit inside a claimed safehouse!")
					}
				} else if it.AtkBonus > 0 {
					rm := st.Rooms[st.RoomID]
					for i := len(rm.Zombies) - 1; i >= 0; i-- {
						rm.Zombies[i].HP -= it.AtkBonus
						if rm.Zombies[i].HP <= 0 {
							sweetsSlain++
							st.Kills++
							sess.Score += rm.Zombies[i].Score
							rm.Corpses = append(rm.Corpses, buildCorpse(rm.Zombies[i], &st, rng, &magicFound))
							rm.Zombies = append(rm.Zombies[:i], rm.Zombies[i+1:]...)
						}
					}
					st.Rooms[st.RoomID] = rm
					sfx = append(sfx, "cake_burst")
					lines = append(lines, fmt.Sprintf("BOOM! %s blasts every Sweets Zombie in the room for %d dmg!", it.Name, it.AtkBonus))
				} else {
					st.HP = min(st.MaxHP, st.HP+max(12, it.Heal))
					sfx = append(sfx, "shrine")
					lines = append(lines, fmt.Sprintf("Used %s (HP %d/%d).", it.Name, st.HP, st.MaxHP))
				}
			}

		case "inventory":
			lines = append(lines, fmt.Sprintf("Weapon: %s | Armor: %s | Scrap: %d | Herbs: %d", st.EquippedWep, st.EquippedArm, st.Materials, st.Herbs))
			lines = append(lines, formatPartsInventory(&st))
			for _, it := range st.Inventory {
				lines = append(lines, fmt.Sprintf("  - %s [%s]: %s", it.Name, strings.ToUpper(it.Kind), it.Description))
			}

		case "status":
			lines = append(lines, fmt.Sprintf("%s (Lvl %d · %s · Day %d %s · %s) | HP %d/%d | INF %d%% | NOISE %d%% | ATK %d DEF %d | Safehouses %d | Score %d",
				sess.PlayerName, st.Level, st.Path, st.Day, st.TimeOfDay, st.HazardMod, st.HP, st.MaxHP, st.Infection, st.Noise, st.ATK, st.DEF, len(st.Safehouses), sess.Score))

		case "avatar":
			lines = append(lines, sess.AvatarASCII...)

		case "cakes":
			lines = append(lines, "=== CLAIMED CAKE SLICES SHAPING THIS OUTBREAK ===")
			for _, ac := range sess.AttributedCakes {
				lines = append(lines, fmt.Sprintf("  [%s] %s <- Slice #%d: %s (%s)", strings.ToUpper(ac.Role), ac.Title, ac.Seq, ac.CakeName, ac.Origin))
			}

		case "lore":
			loreRead++
			lines = append(lines, "=== CRUMB ZERO OUTBREAK DOSSIER ===")
			lines = append(lines, "  [FILE 01] A well-meaning baker mistook expired rat poison for baking powder in a colossal batch of cakes.")
			lines = append(lines, "  [FILE 02] Tragically, it tasted AMAZING and sold out in one day. Every customer turned into a Sweets Zombie.")
			lines = append(lines, "  [FILE 03] Biting the uninfected thinking THEY are sweet spreads the craving. Fortify town, synthesize the Great Antidote, or signal rescue!")

		case "awards":
			lines = append(lines, "=== ARCADE TROPHY CASE ===")
			if c.store != nil {
				if views, _, err := c.store.GetAwards(); err == nil {
					for _, a := range views {
						mark := "[ ]"
						if a.Unlocked {
							mark = "[✓]"
						}
						lines = append(lines, fmt.Sprintf("  %s %s %s (%d/%d) — %s", mark, a.Icon, a.Title, a.Current, a.Target, a.Description))
					}
				}
			}

		case "who":
			lines = append(lines, "=== SURVIVORS ONLINE IN CRUMB ZERO ===")
			world := c.readWorld()
			for _, p := range world.Presence {
				rName := p.RoomID
				if rm, ok := st.Rooms[p.RoomID]; ok {
					rName = rm.Name
				}
				lines = append(lines, fmt.Sprintf("  * %s (%s) — %s", p.PlayerName, p.AvatarName, rName))
			}

		case "say":
			msg := sanitizeMUDText(arg, 160)
			if msg != "" {
				c.appendChat(st.RoomID, sess.PlayerName, "say", msg, now)
				lines = append(lines, fmt.Sprintf("You say, \"%s\"", msg))
			}

		case "graffiti":
			msg := sanitizeMUDText(arg, 140)
			if msg != "" {
				c.appendGraffiti(st.RoomID, sess.PlayerName, msg, now)
				graffitiAdded++
				sess.Score += 15
				lines = append(lines, fmt.Sprintf("You spray-paint \"%s\" onto the wall for fellow survivors. (+15 score)", msg))
			}

		case "skip":
			st.TutorialDone = true
			st.TutorialStep = 6
			lines = append(lines, "[GUIDE] Tutorial skipped. Good luck out there, survivor — type 'help' anytime!")

		case "help":
			lines = append(lines,
				"CRUMB ZERO SURVIVAL COMMANDS (v6.0 CLASSIC MUD):",
				"  look (l) | scan | examine (ex) <target> - inspect room, items, doors, clues & mobs",
				"  n/s/e/w/u/d | unlock <dir> | search     - navigate town, unlock doors & find hidden rooms",
				"  consider (con) | attack (k) | guard | flee - tactical combat, counter stance & threat check",
				"  loot | take | equip | eq | inv (i)      - loot corpses & manage 5 wear slots",
				"  scavenge (sc) | recipes (rec) | craft   - gather parts & craft gear, headlamps & cures",
				"  talk | quests (q) | rescue|trade|raid   - multi-step survivor quests & branching Paths",
				"  claim | barricade | build | defend      - fortify safehouses & fight multi-round sieges",
				"  perks | puzzle | solve | broadcast      - level-up perks, ciphers & rescue beacon",
				"  use | cure | sneak | supply | status | who | say | graffiti | skip tutorial",
			)
		}
	}

	if verb != "tick" && known {
		if tutLines := advanceTutorial(&st, verb); len(tutLines) > 0 {
			lines = append(lines, tutLines...)
		}
	}

	for st.XP >= st.NextXP {
		st.XP -= st.NextXP
		st.Level++
		st.NextXP = int(float64(st.NextXP) * 1.45)
		st.MaxHP += 6
		st.HP = st.MaxHP
		st.BaseATK += 2
		if st.Level%2 == 0 {
			st.BaseDEF++
		}
		st.PerkPoints++
		recalcStats(&st)
		lines = append(lines, fmt.Sprintf("⭐ LEVEL UP! Now Level %d (Max HP %d, ATK %d, DEF %d) +1 Perk Point! Type 'perks' to choose a perk.", st.Level, st.MaxHP, st.ATK, st.DEF))
		sfx = append(sfx, "level_up")
	}

	if st.Infection >= 100 {
		st.HP = 0
		sess.Status = "gameover"
		lines = append(lines, "☣️ INFECTION REACHED 100%! You succumb to the rat-poison cake craving and join the Sweets Zombie horde. Final score: "+fmt.Sprintf("%d", sess.Score))
		sfx = append(sfx, "game_over")
	} else if st.HP <= 0 {
		st.HP = 0
		sess.Status = "gameover"
		lines = append(lines, fmt.Sprintf("YOU FELL TO THE HORDE! Final score: %d. Reconnect to try another survival path.", sess.Score))
		sfx = append(sfx, "game_over")
	}

	var newlyUnlocked []cartridge.AwardView
	if c.store != nil && verb != "tick" {
		sigCake := cartridge.FindAttribution(sess.AttributedCakes, "wing_theme").CakeName
		if awards, err := c.store.RecordStats(sigCake, func(ps *cartridge.PlayerStats) {
			ps.SweetsSlain += sweetsSlain
			ps.TotalKills += sweetsSlain
			ps.LoreRead += loreRead
			ps.MudGraffiti += graffitiAdded
			ps.BuildingsClaimed += claimedBuilding
			ps.BuildingsBuilt += builtStructure
			ps.InfectionsCured += curedInfection
			ps.SurvivorsRescued += rescuedSurvivor
			ps.HumanitySaved += humanitySaved
			ps.MagicItemsFound += magicFound
			ps.LegendaryItemsFound += legendaryFound
			ps.PuzzlesSolved += puzzlesSolved
			ps.StoryBranchesUnlocked += storyBranches
			if len(st.Visited) > ps.MudRoomsVisited {
				ps.MudRoomsVisited = len(st.Visited)
			}
			if sess.Score > ps.BestScore {
				ps.BestScore = sess.Score
			}
		}); err == nil && len(awards) > 0 {
			newlyUnlocked = awards
			sfx = append(sfx, "award")
		}
	}

	if verb != "equip" {
		if grip := autoEquipBetterWeapon(&st, invBefore, equippedBefore); grip != "" {
			lines = append(lines, grip)
		}
	}

	st.RNGState = int64(rng.Next() & 0x7fffffffffffffff) // #nosec G115 -- masked positive
	rawState, err := jsonx.Encode(st)
	if err != nil {
		return cartridge.ActionResponse{}, err
	}

	if verb != "tick" && verb != "look" {
		sess.Turn++
	}
	sess.State = json.RawMessage(rawState)
	sess.UpdatedUnixMs = now
	sess.Log = appendBounded(sess.Log, lines, 120)

	return cartridge.ActionResponse{
		Session:             sess,
		Events:              lines,
		SFX:                 sfx,
		MusicTrack:          "mud",
		NewlyUnlockedAwards: newlyUnlocked,
		PuzzleCakeGranted:   puzzleCakeGranted,
		PuzzleCakeName:      puzzleCakeName,
	}, nil
}

func mudPuzzleAnswer(id string) string {
	switch id {
	case "mud-batch-ledger":
		return "1998"
	case "mud-antidote-lock":
		return "ginger"
	case "mud-radio-freq":
		return "1989"
	case "mud-quarantine-code":
		return "crumbzero"
	default:
		return ""
	}
}

func updatePath(st *State, candidate string) {
	if st.Reputation >= 20 {
		st.Path = "Humanitarian Medic"
	} else if st.Reputation <= -15 {
		st.Path = "Ruthless Scavenger"
	} else {
		st.Path = candidate
	}
}

func hasStructure(sh cartridge.MUDSafehouse, name string) bool {
	for _, s := range sh.Structures {
		if s == name {
			return true
		}
	}
	return false
}

func copySafehouses(in map[string]cartridge.MUDSafehouse) map[string]cartridge.MUDSafehouse {
	out := make(map[string]cartridge.MUDSafehouse, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func (c *Cartridge) saveSafehouse(sh cartridge.MUDSafehouse) {
	if c.store == nil {
		return
	}
	_, _ = c.store.UpdateMUDWorld(func(w *cartridge.MUDWorldState) {
		if w.Safehouses == nil {
			w.Safehouses = make(map[string]cartridge.MUDSafehouse)
		}
		w.Safehouses[sh.RoomID] = sh
	})
}

func (c *Cartridge) readWorld() cartridge.MUDWorldState {
	if c.store == nil {
		return cartridge.MUDWorldState{}
	}
	w, err := c.store.ReadMUDWorld()
	if err != nil {
		return cartridge.MUDWorldState{}
	}
	return w
}

func (c *Cartridge) recordPresence(sessionID, playerName, avatarName, roomID string, now int64) {
	if c.store == nil {
		return
	}
	_, _ = c.store.UpdateMUDWorld(func(w *cartridge.MUDWorldState) {
		w.Presence[sessionID] = cartridge.MUDPresence{
			SessionID: sessionID, PlayerName: playerName, AvatarName: avatarName, RoomID: roomID, SeenUnixMs: now,
		}
	})
}

func (c *Cartridge) appendGraffiti(roomID, author, text string, now int64) {
	if c.store == nil {
		return
	}
	_, _ = c.store.UpdateMUDWorld(func(w *cartridge.MUDWorldState) {
		w.Graffiti[roomID] = append(w.Graffiti[roomID], cartridge.MUDGraffiti{Author: author, Text: text, AtUnixMs: now})
	})
}

func (c *Cartridge) appendChat(roomID, author, kind, text string, now int64) {
	if c.store == nil {
		return
	}
	_, _ = c.store.UpdateMUDWorld(func(w *cartridge.MUDWorldState) {
		w.Chat[roomID] = append(w.Chat[roomID], cartridge.MUDChatLine{Author: author, Kind: kind, Text: text, AtUnixMs: now})
	})
}

func expandDir(d string) string {
	switch d {
	case "n", "north":
		return "north"
	case "s", "south":
		return "south"
	case "e", "east":
		return "east"
	case "w", "west":
		return "west"
	case "u", "up":
		return "up"
	case "d", "down":
		return "down"
	default:
		return d
	}
}

func sanitizeMUDText(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	s = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return ' '
		}
		return r
	}, s)
	if len(s) > maxLen {
		s = s[:maxLen]
	}
	return strings.TrimSpace(s)
}

func appendBounded(log []string, add []string, limit int) []string {
	out := append(append([]string{}, log...), add...)
	if len(out) > limit {
		out = out[len(out)-limit:]
	}
	return out
}
