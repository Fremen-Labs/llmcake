// Package mud implements Cartridge #2: THE BAKERY BELOW: CRUMB ZERO —
// a hidden 1989 Sweets Zombie survival MUD inspired by classic DikuMUD,
// Discworld MUD, Achaea, and HellMOO.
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
		Version:       "4.0.0",
	}
}

// RoomItem is scavenged gear, weapon, armor, or cure item.
type RoomItem struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Kind        string `json:"kind"` // "weapon", "armor", "consumable", "cure"
	AtkBonus    int    `json:"atk_bonus,omitempty"`
	DefBonus    int    `json:"def_bonus,omitempty"`
	Heal        int    `json:"heal,omitempty"`
	CureAmt     int    `json:"cure_amt,omitempty"`
	SourceCake  string `json:"source_cake,omitempty"`
	Description string `json:"description"`
}

// Zombie is a Sweets Zombie infected by the rat-poison cake batch.
type Zombie struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Kind       string `json:"kind"` // "sweet" | "boss"
	HP         int    `json:"hp"`
	MaxHP      int    `json:"max_hp"`
	ATK        int    `json:"atk"`
	DEF        int    `json:"def"`
	InfectBite int    `json:"infect_bite"`
	XP         int    `json:"xp"`
	Score      int    `json:"score"`
	Quip       string `json:"quip"`
}

// SurvivorNPC is an uninfected town survivor offering branching choices.
type SurvivorNPC struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Role        string `json:"role"`
	Description string `json:"description"`
	Resolved    bool   `json:"resolved"`
}

// Building is one interconnected town location in Crumb Zero.
type Building struct {
	ID          string            `json:"id"`
	Code        string            `json:"code"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Exits       map[string]string `json:"exits"`
	Items       []RoomItem        `json:"items"`
	Zombies     []Zombie          `json:"zombies"`
	Survivor    *SurvivorNPC      `json:"survivor,omitempty"`
	Scavenged   int               `json:"scavenged"`
	SourceCake  string            `json:"source_cake,omitempty"`
}

// State is the serialized session state for CRUMB ZERO.
type State struct {
	RoomID           string                            `json:"room_id"`
	HP               int                               `json:"hp"`
	MaxHP            int                               `json:"max_hp"`
	Infection        int                               `json:"infection"`
	ATK              int                               `json:"atk"`
	DEF              int                               `json:"def"`
	Level            int                               `json:"level"`
	XP               int                               `json:"xp"`
	NextXP           int                               `json:"next_xp"`
	Noise            int                               `json:"noise"`
	Materials        int                               `json:"materials"`
	Herbs            int                               `json:"herbs"`
	Reputation       int                               `json:"reputation"`
	Path             string                            `json:"path"`
	Kills            int                               `json:"kills"`
	SurvivorsRescued int                               `json:"survivors_rescued"`
	AntidoteReady    bool                              `json:"antidote_ready"`
	VictoryEnding    string                            `json:"victory_ending,omitempty"`
	EquippedWep      string                            `json:"equipped_weapon"`
	EquippedArm      string                            `json:"equipped_armor"`
	Inventory        []RoomItem                        `json:"inventory"`
	Rooms            map[string]Building               `json:"rooms"`
	Safehouses       map[string]cartridge.MUDSafehouse `json:"safehouses"`
	Visited          map[string]bool                   `json:"visited"`
	Supplied         map[string]bool                   `json:"supplied,omitempty"`
	Expansions       cartridge.MUDExpansions           `json:"expansions"`
	RNGState         int64                             `json:"rng_state"`
}

// Start boots a player or bot into CRUMB ZERO with their ASCII avatar & outbreak briefing.
func (c *Cartridge) Start(_ context.Context, opts cartridge.StartOptions) (cartridge.SessionState, error) {
	seed, attributed := cartridge.BuildAttribution(opts.Claims, opts.Catalog, opts.SeedOverride, opts.HasSeed)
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
	rooms := buildTown(attributed, opts.MUDExpansions)
	world := c.readWorld()
	safehouses := copySafehouses(world.Safehouses)

	st := State{
		RoomID:      "bakery",
		HP:          42,
		MaxHP:       42,
		Infection:   0,
		ATK:         7,
		DEF:         2,
		Level:       1,
		XP:          0,
		NextXP:      40,
		Noise:       10,
		Materials:   4,
		Herbs:       2,
		Reputation:  0,
		Path:        "Unaligned Survivor",
		EquippedWep: "Cast-Iron Rolling Pin",
		EquippedArm: "Canvas Baker Apron",
		Inventory: []RoomItem{
			{ID: "ginger-tea", Name: "Ginger Antidote", Kind: "cure", Heal: 8, CureAmt: 35, SourceCake: potion.CakeName, Description: "Purges 35% Sweets Zombie infection and restores +8 HP."},
		},
		Rooms:      rooms,
		Safehouses: safehouses,
		Visited:    map[string]bool{"bakery": true},
		Supplied:   map[string]bool{},
		Expansions: opts.MUDExpansions,
		RNGState:   seed,
	}

	c.recordPresence(opts.SessionID, playerName, opts.Avatar.Name, "bakery", now)
	if c.store != nil {
		_, _ = c.store.RecordStats(wing.CakeName, func(ps *cartridge.PlayerStats) {
			ps.MudSessions++
		})
	}

	banner := []string{
		"====================================================",
		"  DIAL-UP 127.0.0.1:1989 ... CARRIER DETECTED       ",
		"     THE BAKERY BELOW: CRUMB ZERO (MUD v3.0)        ",
		"====================================================",
	}
	banner = append(banner, ascii...)
	banner = append(banner, "")
	banner = append(banner, fmt.Sprintf("OUTBREAK BRIEFING: A baker accidentally mixed expired rat poison into a giant batch of %s.", wing.CakeName))
	banner = append(banner, "It was SO delicious it sold out in one day. Everyone who ate it became a SWEETS ZOMBIE, biting the uninfected thinking THEY are sweet!")
	banner = append(banner, "SURVIVE, SCAVENGE, CLAIM & FORTIFY BUILDINGS, and SAVE HUMANITY (Great Antidote / Iron Citadel / Radio Rescue). Type 'help'!")
	banner = append(banner, "")
	banner = append(banner, c.describeBuilding(&st, opts.SessionID)...)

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
		Seed:            seed,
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
	now := time.Now().UnixMilli()
	rng := cartridge.NewRNG(st.RNGState + int64(sess.Turn+1)*97)

	// Refresh shared safehouses snapshot from Store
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
	verb := strings.ToLower(parts[0])
	arg := strings.TrimSpace(strings.TrimPrefix(rawCmd, parts[0]))

	lines := []string{"> " + rawCmd}
	sfx := []string{}

	var (
		sweetsSlain     int
		loreRead        int
		graffitiAdded   int
		claimedBuilding int
		builtStructure  int
		curedInfection  int
		rescuedSurvivor int
		humanitySaved   int
	)

	switch verb {
	case "l", "look":
		lines = append(lines, c.describeBuilding(&st, sess.ID)...)

	case "scan":
		rm := st.Rooms[st.RoomID]
		lines = append(lines, "=== TACTICAL PERIMETER SCAN ===")
		for _, dir := range []string{"north", "south", "east", "west", "up", "down"} {
			if nextID, ok := rm.Exits[dir]; ok {
				adj := st.Rooms[nextID]
				tag := "CLEAR"
				if _, safe := st.Safehouses[nextID]; safe {
					tag = "SAFEHOUSE"
				} else if len(adj.Zombies) > 0 {
					tag = fmt.Sprintf("HORDE (%d zombies)", len(adj.Zombies))
				}
				surv := ""
				if adj.Survivor != nil && !adj.Survivor.Resolved {
					surv = " · Survivor spotted!"
				}
				lines = append(lines, fmt.Sprintf("  [%s] %s — %s%s", strings.ToUpper(dir), adj.Name, tag, surv))
			}
		}

	case "n", "north", "s", "south", "e", "east", "w", "west", "u", "up", "d", "down":
		dir := expandDir(verb)
		rm := st.Rooms[st.RoomID]
		nextID, ok := rm.Exits[dir]
		if !ok {
			lines = append(lines, fmt.Sprintf("Barricaded alley to the %s — no way through.", dir))
		} else {
			st.RoomID = nextID
			if !st.Visited[nextID] {
				st.Visited[nextID] = true
				sess.Score += 25
			}
			c.recordPresence(sess.ID, sess.PlayerName, sess.Avatar.Name, nextID, now)
			sfx = append(sfx, "step")
			// Auto-heal / auto-cure when stepping into a fortified safehouse!
			if sh, safe := st.Safehouses[nextID]; safe {
				if hasStructure(sh, "triage-ward") {
					st.HP = min(st.MaxHP, st.HP+12)
					st.Infection = max(0, st.Infection-15)
					lines = append(lines, "Your Safehouse Triage Ward stabilizes you (+12 HP, -15% Infection)!")
				} else if hasStructure(sh, "medbay") && st.HP < st.MaxHP {
					st.HP = min(st.MaxHP, st.HP+8)
					lines = append(lines, "Your Safehouse Medbay patches you up (+8 HP).")
				}
			}
			lines = append(lines, c.describeBuilding(&st, sess.ID)...)
		}

	case "sc", "scavenge", "search":
		rm := st.Rooms[st.RoomID]
		if rm.Scavenged >= 3 {
			lines = append(lines, "You've already picked this building clean. Move on to another block!")
		} else {
			rm.Scavenged++
			st.Rooms[st.RoomID] = rm
			matGain := 2 + rng.Intn(3)
			herbGain := 1 + rng.Intn(2)
			st.Materials += matGain
			st.Herbs += herbGain
			st.Noise = min(100, st.Noise+8)
			sess.Score += 30
			sfx = append(sfx, "loot")
			lines = append(lines, fmt.Sprintf("You rummage through dusty display cases: +%d Scrap Materials, +%d Antidote Herbs (+30 score, Noise %d%%).", matGain, herbGain, st.Noise))
			if rng.Intn(3) == 0 {
				lines = append(lines, "Found a hidden emergency tin of Activated Charcoal in your pack!")
				st.Inventory = append(st.Inventory, RoomItem{
					ID: "charcoal-" + fmt.Sprintf("%d", sess.Turn), Name: "Activated Charcoal", Kind: "cure",
					Heal: 5, CureAmt: 40, Description: "Absorbs 40% rat-poison sugar toxin.",
				})
			}
		}

	case "craft":
		target := strings.ToLower(strings.TrimSpace(arg))
		switch {
		case strings.Contains(target, "great") || strings.Contains(target, "vaccine"):
			sh, safe := st.Safehouses[st.RoomID]
			if !safe || !hasStructure(sh, "bakery-lab") {
				lines = append(lines, "To synthesize the GREAT ANTIDOTE, claim a building and 'build bakery-lab' first!")
			} else if st.Herbs < 3 || st.Materials < 3 {
				lines = append(lines, "Need 3 Herbs + 3 Materials to synthesize the Great Antidote!")
			} else {
				st.Herbs -= 3
				st.Materials -= 3
				st.AntidoteReady = true
				st.VictoryEnding = "THE GREAT ANTIDOTE"
				humanitySaved++
				sess.Score += 600
				sfx = append(sfx, "level_up")
				lines = append(lines, "🎉 VICTORY [THE GREAT ANTIDOTE]: You synthesize an airborne cinnamon-charcoal mist in your Bakery Lab! Across town, the Sweets Zombies blink, drop their forks, and turn human again! (+600 score)")
			}
		case target == "" || strings.Contains(target, "antidote") || strings.Contains(target, "cure"):
			if st.Herbs < 2 {
				lines = append(lines, "Need 2 Antidote Herbs to craft a Ginger Antidote (scavenge buildings!).")
			} else {
				st.Herbs -= 2
				st.Inventory = append(st.Inventory, RoomItem{
					ID: "antidote-" + fmt.Sprintf("%d", sess.Turn), Name: "Ginger Antidote", Kind: "cure",
					Heal: 10, CureAmt: 45, Description: "Cures 45% Sweets Zombie infection and heals +10 HP.",
				})
				sess.Score += 45
				sfx = append(sfx, "shrine")
				lines = append(lines, "Crafted [Ginger Antidote]! Type 'use antidote' whenever bitten.")
			}
		case strings.Contains(target, "bomb") || strings.Contains(target, "sprinkle"):
			if st.Materials < 3 {
				lines = append(lines, "Need 3 Scrap Materials to craft a Sprinkle Flashbang.")
			} else {
				st.Materials -= 3
				st.Inventory = append(st.Inventory, RoomItem{
					ID: "bomb-" + fmt.Sprintf("%d", sess.Turn), Name: "Sprinkle Flashbang", Kind: "consumable",
					Heal: 0, AtkBonus: 18, Description: "Blasts all Sweets Zombies in the current room!",
				})
				sess.Score += 50
				sfx = append(sfx, "loot")
				lines = append(lines, "Crafted [Sprinkle Flashbang]! Type 'use flashbang' in combat.")
			}
		default:
			lines = append(lines, "Craft recipes: 'craft antidote' (2 herbs), 'craft flashbang' (3 materials), 'craft great-antidote' (at bakery-lab, 3 herbs + 3 materials).")
		}

	case "k", "kill", "attack", "hit":
		rm := st.Rooms[st.RoomID]
		if len(rm.Zombies) == 0 {
			lines = append(lines, "No Sweets Zombies in this building. Try 'scavenge', 'claim', or 'scan'!")
		} else {
			idx := 0
			if arg != "" {
				for i, z := range rm.Zombies {
					if strings.Contains(strings.ToLower(z.Name), strings.ToLower(arg)) {
						idx = i
						break
					}
				}
			}
			z := &rm.Zombies[idx]
			dmg := st.ATK + rng.Range(1, 4) - z.DEF
			if dmg < 2 {
				dmg = 2
			}
			// Auto-defense bonuses if fighting in a fortified safehouse!
			if sh, safe := st.Safehouses[st.RoomID]; safe {
				if hasStructure(sh, "rail-mortar") {
					dmg += 8
					lines = append(lines, "Your Safehouse Rail Mortar fires a cinnamon-slag round (+8 bonus dmg)!")
				} else if hasStructure(sh, "turret") {
					dmg += 4
					lines = append(lines, "Your Safehouse Frosting Turret opens fire (+4 bonus dmg)!")
				}
			}
			z.HP -= dmg
			st.Noise = min(100, st.Noise+12)
			sfx = append(sfx, "swing")
			lines = append(lines, fmt.Sprintf("You strike %s with your %s for %d dmg! (Noise %d%%)", z.Name, st.EquippedWep, dmg, st.Noise))
			if z.HP <= 0 {
				sweetsSlain++
				st.Kills++
				st.XP += z.XP
				sess.Score += z.Score
				sfx = append(sfx, "sweet_splat")
				lines = append(lines, fmt.Sprintf("%s collapses in a heap of powdered sugar! (+%d XP, +%d score)", z.Name, z.XP, z.Score))
				rm.Zombies = append(rm.Zombies[:idx], rm.Zombies[idx+1:]...)
			} else {
				retal := max(1, z.ATK+rng.Range(0, 2)-st.DEF)
				st.HP -= retal
				st.Infection = min(100, st.Infection+z.InfectBite)
				sfx = append(sfx, "hit")
				lines = append(lines, fmt.Sprintf("%s (%d/%d HP) %s Bites you for %d dmg (+%d%% Infection -> %d%%)!", z.Name, z.HP, z.MaxHP, z.Quip, retal, z.InfectBite, st.Infection))
			}
			st.Rooms[st.RoomID] = rm
			// Loud noise pulls a wandering Sweets Zombie if noise >= 80!
			if st.Noise >= 80 && rng.Intn(2) == 0 {
				st.Noise = 45
				rm = st.Rooms[st.RoomID]
				rm.Zombies = append(rm.Zombies, Zombie{
					ID: "wander-" + fmt.Sprintf("%d", sess.Turn), Name: "Glaze-Drunk Shambler", Kind: "sweet",
					HP: 14, MaxHP: 14, ATK: 4, DEF: 1, InfectBite: 12, XP: 18, Score: 65,
					Quip: "lurches in drawn by the noise, whispering 'mmm... frosting!'",
				})
				st.Rooms[st.RoomID] = rm
				lines = append(lines, "WARNING: Your loud racket attracted a Glaze-Drunk Shambler from down the street!")
			}
		}

	case "sneak":
		st.Noise = max(0, st.Noise-30)
		lines = append(lines, fmt.Sprintf("You crouch behind a pastry counter and quiet your breathing. District Noise drops to %d%%.", st.Noise))

	case "claim":
		rm := st.Rooms[st.RoomID]
		if len(rm.Zombies) > 0 {
			lines = append(lines, fmt.Sprintf("Clear all %d Sweets Zombies from %s before claiming it as a safehouse!", len(rm.Zombies), rm.Name))
		} else if _, exists := st.Safehouses[st.RoomID]; exists {
			lines = append(lines, fmt.Sprintf("%s is already a claimed safehouse! Try 'barricade' or 'build <watchtower|medbay|turret|bakery-lab>'.", rm.Name))
		} else if st.Materials < 2 {
			lines = append(lines, "Need 2 Scrap Materials to bolt the doors and claim this building (try 'scavenge').")
		} else {
			st.Materials -= 2
			baseDef := 30 + st.Expansions.FortressBlueprints*20
			sh := cartridge.MUDSafehouse{
				RoomID: st.RoomID, Owner: sess.PlayerName, DefenseHP: baseDef, MaxDefense: baseDef,
				Structures: []string{}, ClaimedAtMs: now,
			}
			c.saveSafehouse(sh)
			st.Safehouses[st.RoomID] = sh
			claimedBuilding++
			st.Reputation += 10
			updatePath(&st, "Fortress Architect")
			sess.Score += 120
			sfx = append(sfx, "level_up")
			lines = append(lines, fmt.Sprintf("🏰 SAFEHOUSE CLAIMED: %s is now fortified (30/30 Defense HP) and visible to all bots & humans on the map! (+120 score)", rm.Name))
			if len(st.Safehouses) >= 3 && st.VictoryEnding == "" {
				st.VictoryEnding = "IRON CITADEL"
				humanitySaved++
				sess.Score += 500
				lines = append(lines, "🎉 VICTORY [IRON CITADEL]: With 3+ fortified safehouses linked across town, humanity holds the line against the Sweets Zombie apocalypse! (+500 score)")
			}
		}

	case "barricade":
		sh, safe := st.Safehouses[st.RoomID]
		if !safe {
			lines = append(lines, "Claim this building first ('claim') before barricading it!")
		} else if st.Materials < 2 {
			lines = append(lines, "Need 2 Scrap Materials to reinforce barricades.")
		} else {
			st.Materials -= 2
			sh.MaxDefense += 15
			sh.DefenseHP = sh.MaxDefense
			c.saveSafehouse(sh)
			st.Safehouses[st.RoomID] = sh
			sess.Score += 55
			sfx = append(sfx, "shrine")
			lines = append(lines, fmt.Sprintf("Barricades reinforced! %s Defense is now %d/%d HP. (+55 score)", st.Rooms[st.RoomID].Name, sh.DefenseHP, sh.MaxDefense))
		}

	case "build":
		sh, safe := st.Safehouses[st.RoomID]
		kind := strings.ToLower(strings.TrimSpace(arg))
		valid := map[string]string{
			"watchtower": "Reveals hordes across town & boosts defense",
			"medbay":     "Auto-heals +8 HP whenever you enter this safehouse",
			"turret":     "Adds +4 automatic Frosting Turret damage in combat",
			"bakery-lab": "Unlocks 'craft great-antidote' to cure the entire outbreak!",
		}
		if st.Expansions.FortressBlueprints >= 1 {
			valid["solar-gen"] = "Powers safehouse grid (+2 bonus Materials on defend)"
		}
		if st.Expansions.FortressBlueprints >= 2 {
			valid["triage-ward"] = "Auto-heals +12 HP and purges -15% Infection on entry"
		}
		if st.Expansions.FortressBlueprints >= 3 {
			valid["rail-mortar"] = "Adds +8 automatic mortar damage & 2x defend score"
		}
		desc, ok := valid[kind]
		if !safe {
			lines = append(lines, "Claim this building first ('claim') before building structures!")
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

	case "defend":
		sh, safe := st.Safehouses[st.RoomID]
		if !safe {
			lines = append(lines, "You can only run 'defend' inside a claimed safehouse!")
		} else {
			wavePower := 12 + rng.Intn(8)
			if hasStructure(sh, "turret") {
				wavePower -= 6
			}
			sh.DefenseHP = max(5, sh.DefenseHP-max(2, wavePower/2))
			c.saveSafehouse(sh)
			st.Safehouses[st.RoomID] = sh
			sweetsSlain += 2
			st.Kills += 2
			st.XP += 30
			matReward := 2
			if hasStructure(sh, "solar-gen") {
				matReward += 2
			}
			ptsReward := 110 + st.Expansions.SurvivorNetwork*40
			if hasStructure(sh, "rail-mortar") || st.Expansions.SurvivorNetwork >= 3 {
				ptsReward *= 2
			}
			st.Materials += matReward
			sess.Score += ptsReward
			sfx = append(sfx, "sweet_splat")
			lines = append(lines, fmt.Sprintf("🛡️ WAVE REPELLED! You and your barricades crush a Sweets Zombie siege! (Safehouse %d/%d HP, +%d Materials, +%d score)", sh.DefenseHP, sh.MaxDefense, matReward, ptsReward))
		}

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

	case "take", "get", "loot":
		rm := st.Rooms[st.RoomID]
		foundIdx := -1
		for i, it := range rm.Items {
			if arg == "" || strings.Contains(strings.ToLower(it.Name), strings.ToLower(arg)) {
				foundIdx = i
				break
			}
		}
		if foundIdx < 0 {
			lines = append(lines, "Nothing matching that on the floor. Try 'scavenge' to search cabinets!")
		} else {
			it := rm.Items[foundIdx]
			rm.Items = append(rm.Items[:foundIdx], rm.Items[foundIdx+1:]...)
			st.Rooms[st.RoomID] = rm
			st.Inventory = append(st.Inventory, it)
			sess.Score += 35
			sfx = append(sfx, "loot")
			lines = append(lines, fmt.Sprintf("Picked up [%s]: %s (+35 score)", it.Name, it.Description))
		}

	case "equip", "wield", "wear":
		foundIdx := -1
		for i, it := range st.Inventory {
			if (it.Kind == "weapon" || it.Kind == "armor") && (arg == "" || strings.Contains(strings.ToLower(it.Name), strings.ToLower(arg))) {
				foundIdx = i
				break
			}
		}
		if foundIdx < 0 {
			lines = append(lines, "No equippable weapon or armor matching that in your backpack.")
		} else {
			it := st.Inventory[foundIdx]
			if it.Kind == "weapon" {
				st.EquippedWep = it.Name
				st.ATK += it.AtkBonus
				lines = append(lines, fmt.Sprintf("Equipped %s! (+%d ATK -> %d)", it.Name, it.AtkBonus, st.ATK))
			} else {
				st.EquippedArm = it.Name
				st.DEF += it.DefBonus
				lines = append(lines, fmt.Sprintf("Equipped %s! (+%d DEF -> %d)", it.Name, it.DefBonus, st.DEF))
			}
			st.Inventory = append(st.Inventory[:foundIdx], st.Inventory[foundIdx+1:]...)
			sfx = append(sfx, "shrine")
		}

	case "use", "drink", "eat", "cure":
		foundIdx := -1
		for i, it := range st.Inventory {
			if (it.Kind == "cure" || it.Kind == "consumable") && (arg == "" || strings.Contains(strings.ToLower(it.Name), strings.ToLower(arg)) || (verb == "cure" && it.Kind == "cure")) {
				foundIdx = i
				break
			}
		}
		if foundIdx < 0 {
			lines = append(lines, "No cure or consumable matching that. Try 'craft antidote'!")
		} else {
			it := st.Inventory[foundIdx]
			st.Inventory = append(st.Inventory[:foundIdx], st.Inventory[foundIdx+1:]...)
			if it.Kind == "cure" {
				prevInf := st.Infection
				st.Infection = max(0, st.Infection-it.CureAmt)
				st.HP = min(st.MaxHP, st.HP+it.Heal)
				if prevInf > 0 {
					curedInfection++
				}
				sfx = append(sfx, "shrine")
				lines = append(lines, fmt.Sprintf("You take %s! Infection drops %d%% -> %d%% (+%d HP).", it.Name, prevInf, st.Infection, it.Heal))
			} else if it.AtkBonus > 0 {
				rm := st.Rooms[st.RoomID]
				for i := len(rm.Zombies) - 1; i >= 0; i-- {
					rm.Zombies[i].HP -= it.AtkBonus
					if rm.Zombies[i].HP <= 0 {
						sweetsSlain++
						st.Kills++
						sess.Score += rm.Zombies[i].Score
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

	case "flee", "run":
		rm := st.Rooms[st.RoomID]
		for _, dir := range []string{"north", "south", "east", "west", "up", "down"} {
			if nextID, ok := rm.Exits[dir]; ok {
				st.RoomID = nextID
				c.recordPresence(sess.ID, sess.PlayerName, sess.Avatar.Name, nextID, now)
				lines = append(lines, fmt.Sprintf("You sprint %s away from the sweet-crazed mob!", dir))
				lines = append(lines, c.describeBuilding(&st, sess.ID)...)
				sfx = append(sfx, "step")
				break
			}
		}

	case "i", "inv", "inventory":
		lines = append(lines, fmt.Sprintf("Weapon: %s | Armor: %s | Scrap: %d | Herbs: %d", st.EquippedWep, st.EquippedArm, st.Materials, st.Herbs))
		for _, it := range st.Inventory {
			lines = append(lines, fmt.Sprintf("  - %s [%s]: %s", it.Name, it.Kind, it.Description))
		}

	case "st", "status", "score":
		lines = append(lines, fmt.Sprintf("%s (Lvl %d · %s) | HP %d/%d | Infection %d%% | Noise %d%% | ATK %d DEF %d | Safehouses %d | Score %d",
			sess.PlayerName, st.Level, st.Path, st.HP, st.MaxHP, st.Infection, st.Noise, st.ATK, st.DEF, len(st.Safehouses), sess.Score))

	case "avatar":
		lines = append(lines, sess.AvatarASCII...)

	case "cakes", "attribution":
		lines = append(lines, "=== CLAIMED CAKE SLICES SHAPING THIS OUTBREAK ===")
		for _, ac := range sess.AttributedCakes {
			lines = append(lines, fmt.Sprintf("  [%s] %s <- Slice #%d: %s (%s)", strings.ToUpper(ac.Role), ac.Title, ac.Seq, ac.CakeName, ac.Origin))
		}

	case "lore", "chronicle":
		loreRead++
		lines = append(lines, "=== CRUMB ZERO OUTBREAK DOSSIER ===")
		lines = append(lines, "  [FILE 01] A well-meaning baker mistook expired rat poison for baking powder in a colossal batch of cakes.")
		lines = append(lines, "  [FILE 02] Tragically, it tasted AMAZING and sold out in one day. Every customer turned into a Sweets Zombie.")
		lines = append(lines, "  [FILE 03] Biting the uninfected thinking THEY are sweet spreads the craving. Fortify town, synthesize the Great Antidote, or signal rescue!")

	case "awards", "trophies":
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

	case "graffiti", "write", "note":
		msg := sanitizeMUDText(arg, 140)
		if msg != "" {
			c.appendGraffiti(st.RoomID, sess.PlayerName, msg, now)
			graffitiAdded++
			sess.Score += 15
			lines = append(lines, fmt.Sprintf("You spray-paint \"%s\" onto the wall for fellow survivors. (+15 score)", msg))
		}

	case "?", "help":
		lines = append(lines,
			"CRUMB ZERO SURVIVAL COMMANDS:",
			"  look (l) | scan     - inspect room or scout adjacent blocks for hordes/safehouses",
			"  n/s/e/w/u/d         - move between 8 interconnected town buildings",
			"  scavenge (sc)       - loot Scrap Materials, Antidote Herbs & emergency cures",
			"  attack (k) | sneak  - battle Sweets Zombies or lower District Noise",
			"  claim | barricade   - claim a cleared building as a shared safehouse & fortify it",
			"  build <type>        - build watchtower | medbay | turret | bakery-lab (3 mats)",
			"  defend | broadcast  - repel a zombie wave or trigger Radio Rescue at Radio Tower",
			"  craft <item>        - craft antidote | flashbang | great-antidote",
			"  rescue|trade|raid   - branching choices with NPC survivors (shifts Reputation/Path)",
			"  take | equip | use  - manage gear & cures (cure infection before 100%!)",
			"  awards | lore | who | cakes | avatar | say | graffiti",
		)

	default:
		lines = append(lines, fmt.Sprintf("Unknown command '%s'. Type 'help' for the Crumb Zero survival guide.", verb))
	}

	// Level-up check
	for st.XP >= st.NextXP {
		st.XP -= st.NextXP
		st.Level++
		st.NextXP = int(float64(st.NextXP) * 1.45)
		st.MaxHP += 6
		st.HP = st.MaxHP
		st.ATK += 2
		lines = append(lines, fmt.Sprintf("⭐ LEVEL UP! Now Level %d (Max HP %d, ATK %d)!", st.Level, st.MaxHP, st.ATK))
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
	if c.store != nil {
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

	st.RNGState = int64(rng.Next() & 0x7fffffffffffffff) // #nosec G115 -- masked positive
	rawState, err := jsonx.Encode(st)
	if err != nil {
		return cartridge.ActionResponse{}, err
	}

	sess.Turn++
	sess.State = json.RawMessage(rawState)
	sess.UpdatedUnixMs = now
	sess.Log = appendBounded(sess.Log, lines, 90)

	return cartridge.ActionResponse{
		Session:             sess,
		Events:              lines,
		SFX:                 sfx,
		MusicTrack:          "mud",
		NewlyUnlockedAwards: newlyUnlocked,
	}, nil
}

func (c *Cartridge) describeBuilding(st *State, selfSessionID string) []string {
	rm := st.Rooms[st.RoomID]
	lines := []string{
		fmt.Sprintf("=== %s ===", rm.Name),
		rm.Description,
	}
	if rm.SourceCake != "" {
		lines = append(lines, fmt.Sprintf("[Cake Attribution: Patient Zero batch linked to %s]", rm.SourceCake))
	}
	if sh, safe := st.Safehouses[rm.ID]; safe {
		structs := "none"
		if len(sh.Structures) > 0 {
			structs = strings.Join(sh.Structures, ", ")
		}
		lines = append(lines, fmt.Sprintf("[SAFEHOUSE by %s · Defense %d/%d HP · Structures: %s]", sh.Owner, sh.DefenseHP, sh.MaxDefense, structs))
	}
	exits := []string{}
	for _, d := range []string{"north", "south", "east", "west", "up", "down"} {
		if _, ok := rm.Exits[d]; ok {
			exits = append(exits, d)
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
	if rm.Survivor != nil && !rm.Survivor.Resolved {
		lines = append(lines, fmt.Sprintf("  [SURVIVOR] %s (%s): %s -> Type 'rescue', 'trade', or 'raid'!", rm.Survivor.Name, rm.Survivor.Role, rm.Survivor.Description))
	}
	for _, z := range rm.Zombies {
		lines = append(lines, fmt.Sprintf("  [!] %s (%d/%d HP, +%d%% bite) is drooling for sweets here!", z.Name, z.HP, z.MaxHP, z.InfectBite))
	}
	world := c.readWorld()
	if notes := world.Graffiti[rm.ID]; len(notes) > 0 {
		lines = append(lines, "Wall graffiti:")
		for _, g := range notes[max(0, len(notes)-3):] {
			lines = append(lines, fmt.Sprintf("  ~ \"%s\" — %s", g.Text, g.Author))
		}
	}
	return lines
}

func buildTown(attributed []cartridge.AttributedCake, exp cartridge.MUDExpansions) map[string]Building {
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
			Items: []RoomItem{
				{ID: "baker-relic", Name: relic.Title, Kind: "weapon", AtkBonus: 4, SourceCake: relic.CakeName, Description: relic.Description},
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
			SourceCake:  shrine.CakeName,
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
			Zombies: []Zombie{
				{ID: "z-guard", Name: "Sweet-Tooth Riot Guard", Kind: "sweet", HP: 22, MaxHP: 22, ATK: 6, DEF: 3, InfectBite: 20, XP: 35, Score: 120, Quip: "chews through his own riot shield!"},
			},
		},
		"tower": {
			ID: "tower", Code: "TWR", Name: "Rooftop Radio Tower",
			Description: fmt.Sprintf("Wind whips across the 1989 packet-radio array. Clear this rooftop and run 'broadcast' to summon rescue! %s guards the transmitter.", boss.Title),
			Exits:       map[string]string{"south": "clinic", "east": "clocktower", "west": "gate"},
			SourceCake:  boss.CakeName,
			Zombies: []Zombie{
				{ID: "z-boss", Name: boss.Title + " (Patient Zero)", Kind: "boss", HP: 34, MaxHP: 34, ATK: 8, DEF: 2, InfectBite: 25, XP: 65, Score: 300, Quip: fmt.Sprintf("roars in rat-poisoned %s fury!", boss.CakeName)},
			},
		},
	}
	// Outer Districts cake-funded expansions!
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
	return town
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
	var b strings.Builder
	for _, r := range s {
		if r < 32 || r == 127 {
			continue
		}
		b.WriteRune(r)
		if b.Len() >= maxLen {
			break
		}
	}
	return strings.TrimSpace(b.String())
}

func appendBounded(log []string, add []string, limit int) []string {
	log = append(log, add...)
	if len(log) > limit {
		log = log[len(log)-limit:]
	}
	return log
}
