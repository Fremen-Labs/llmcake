// Package dungeon implements Cartridge #1: SUGAR CRYPT, a tight-loop
// 8-bit turn-based dungeon crawler playable identically by humans and bots.
package dungeon

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"llmcake/internal/cartridge"
	"llmcake/internal/jsonx"
)

const (
	CartridgeID = "dungeon-crawler"
	GridWidth   = 21
	GridHeight  = 15
)

// Cartridge implements cartridge.Cartridge for SUGAR CRYPT.
type Cartridge struct {
	store *cartridge.Store
}

// New returns a SUGAR CRYPT cartridge without an attached award store.
func New() *Cartridge { return &Cartridge{} }

// NewWithStore returns a SUGAR CRYPT cartridge wired to store for persistent Awards.
func NewWithStore(store *cartridge.Store) *Cartridge { return &Cartridge{store: store} }

// Meta returns the cartridge catalog metadata.
func (c *Cartridge) Meta() cartridge.CartridgeMeta {
	return cartridge.CartridgeMeta{
		ID:            CartridgeID,
		Title:         "SUGAR CRYPT",
		Subtitle:      "8-bit turn-based roguelike — battle sentient sweets & 8-bit oven demons",
		Genre:         "dungeon-crawler",
		UnlockSlices:  5,
		Hidden:        false,
		BotPlayable:   true,
		HumanPlayable: true,
		MusicTrack:    "dungeon",
		Version:       "4.0.0",
	}
}

// Item is a cake-attributed relic or consumable in the player's pack.
type Item struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	Heal        int    `json:"heal,omitempty"`
	AtkBonus    int    `json:"atk_bonus,omitempty"`
	DefBonus    int    `json:"def_bonus,omitempty"`
	SourceCake  string `json:"source_cake,omitempty"`
	Description string `json:"description"`
}

// Enemy is an evil sweet or 8-bit demon patrolling the crypt.
type Enemy struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	Sprite     string `json:"sprite"`
	X          int    `json:"x"`
	Y          int    `json:"y"`
	HP         int    `json:"hp"`
	MaxHP      int    `json:"max_hp"`
	ATK        int    `json:"atk"`
	DEF        int    `json:"def"`
	XP         int    `json:"xp"`
	Score      int    `json:"score"`
	Quip       string `json:"quip"`
	IsBoss     bool   `json:"is_boss,omitempty"`
	IsElite    bool   `json:"is_elite,omitempty"`
	SourceCake string `json:"source_cake,omitempty"`
}

// Player holds the hero's position, combat stats, special cooldown, and pack.
type Player struct {
	X             int    `json:"x"`
	Y             int    `json:"y"`
	HP            int    `json:"hp"`
	MaxHP         int    `json:"max_hp"`
	ATK           int    `json:"atk"`
	DEF           int    `json:"def"`
	Level         int    `json:"level"`
	XP            int    `json:"xp"`
	NextXP        int    `json:"next_xp"`
	Crumbs        int    `json:"crumbs"`
	Kills         int    `json:"kills"`
	BurstCooldown int    `json:"burst_cooldown"`
	WeaponName    string `json:"weapon_name"`
	Inventory     []Item `json:"inventory"`
}

// FloatingText conveys visual hit/heal/lore popups to the 8-bit canvas renderer.
type FloatingText struct {
	X     int    `json:"x"`
	Y     int    `json:"y"`
	Text  string `json:"text"`
	Color string `json:"color"`
}

// State is the serialized JSON state stored inside SessionState.State.
type State struct {
	Floor           int                         `json:"floor"`
	Biome           string                      `json:"biome"`
	FloorTheme      string                      `json:"floor_theme"`
	ShrineName      string                      `json:"shrine_name"`
	Width           int                         `json:"width"`
	Height          int                         `json:"height"`
	Grid            []string                    `json:"grid"`
	Explored        []string                    `json:"explored"`
	Player          Player                      `json:"player"`
	Enemies         []Enemy                     `json:"enemies"`
	BossAlive       bool                        `json:"boss_alive"`
	RescuedRemnant  bool                        `json:"rescued_remnant,omitempty"`
	BurstFX         bool                        `json:"burst_fx,omitempty"`
	StairsX         int                         `json:"stairs_x"`
	StairsY         int                         `json:"stairs_y"`
	LastEffects     []FloatingText              `json:"last_effects,omitempty"`
	LastLore        string                      `json:"last_lore,omitempty"`
	LoreFound       int                         `json:"lore_found"`
	Expansions      cartridge.DungeonExpansions `json:"expansions"`
	ScoreMultiplier float64                     `json:"score_multiplier"`
	RNGState        int64                       `json:"rng_state"`
}

type enemyTemplate struct {
	name   string
	kind   string
	sprite string
	hp     int
	atk    int
	def    int
	xp     int
	score  int
	quip   string
}

var sweetRoster = []enemyTemplate{
	{name: "Rabid Macaron", kind: "sweet", sprite: "macaron", hp: 10, atk: 4, def: 1, xp: 14, score: 45, quip: "squeaks in furious French meringue!"},
	{name: "Fondant Golem", kind: "sweet", sprite: "golem", hp: 18, atk: 5, def: 2, xp: 24, score: 75, quip: "looks great on Instagram, tastes like drywall!"},
	{name: "Sentient Fruitcake", kind: "sweet", sprite: "fruitcake", hp: 20, atk: 4, def: 3, xp: 26, score: 85, quip: "refuses to expire since 1988!"},
	{name: "Cannoli Mimic", kind: "sweet", sprite: "cannoli", hp: 14, atk: 6, def: 1, xp: 20, score: 65, quip: "snaps open with ricotta-coated fangs!"},
	{name: "Glaze Elemental", kind: "sweet", sprite: "glaze", hp: 13, atk: 5, def: 1, xp: 18, score: 60, quip: "drips sticky sugar all over your keyboard!"},
	{name: "Sprinkle Swarm", kind: "sweet", sprite: "sprinkles", hp: 9, atk: 5, def: 0, xp: 12, score: 40, quip: "scatters 400 rainbow jimmies into your boots!"},
	{name: "Burnt Creme Brulee", kind: "sweet", sprite: "brulee", hp: 15, atk: 6, def: 2, xp: 22, score: 70, quip: "crackles with aggressively torched caramel!"},
	{name: "Tiramisu Wraith", kind: "sweet", sprite: "wraith", hp: 14, atk: 6, def: 1, xp: 21, score: 70, quip: "whispers 'ship it at 2am' in espresso mist!"},
}

var hordeSweetRoster = []enemyTemplate{
	{name: "Camus Croissant", kind: "sweet", sprite: "croissant", hp: 19, atk: 6, def: 2, xp: 30, score: 105, quip: "mutters 'one must imagine the pastry furious!'"},
	{name: "Sisyphus Souffle", kind: "sweet", sprite: "souffle", hp: 22, atk: 7, def: 2, xp: 34, score: 115, quip: "rises endlessly only to collapse on your head!"},
	{name: "Microtransaction Mimic", kind: "sweet", sprite: "mimic", hp: 21, atk: 7, def: 2, xp: 35, score: 125, quip: "demands $4.99 to unlock its second health bar!"},
	{name: "Glaze Slinger", kind: "sweet", sprite: "glaze", hp: 20, atk: 7, def: 1, xp: 32, score: 110, quip: "hurls boiling raspberry glaze across the tiles!"},
	{name: "Frosting Necromancer", kind: "sweet", sprite: "wraith", hp: 24, atk: 8, def: 2, xp: 42, score: 140, quip: "chants over stale cupcakes to raise the crumb dead!"},
}

var demonRoster = []enemyTemplate{
	{name: "Brimstone Imp", kind: "demon", sprite: "imp", hp: 12, atk: 5, def: 1, xp: 18, score: 60, quip: "cackles in 8-bit square-wave distortion!"},
	{name: "Pixel Gargoyle", kind: "demon", sprite: "gargoyle", hp: 19, atk: 6, def: 3, xp: 28, score: 90, quip: "perches menacingly on a broken div!"},
	{name: "Succubus of Scope Creep", kind: "demon", sprite: "succubus", hp: 16, atk: 7, def: 1, xp: 28, score: 95, quip: "asks 'quick question, can we also add blockchain?'"},
	{name: "8-Bit Oven Balrog", kind: "demon", sprite: "balrog", hp: 24, atk: 8, def: 2, xp: 40, score: 130, quip: "roars at 450 degrees Fahrenheit!"},
	{name: "Malakor the Unfrosted", kind: "demon", sprite: "malakor", hp: 28, atk: 8, def: 3, xp: 55, score: 180, quip: "condemns your buttercream to the abyss!"},
}

var hordeDemonRoster = []enemyTemplate{
	{name: "Paywall Gargoyle", kind: "demon", sprite: "gargoyle", hp: 24, atk: 7, def: 3, xp: 38, score: 135, quip: "blocks the corridor with a 'Subscribe to Continue' popup!"},
	{name: "Arch-Demon of Loot Boxes", kind: "demon", sprite: "balrog", hp: 28, atk: 9, def: 3, xp: 50, score: 175, quip: "rolls 0.01% drop-rate hellfire at your feet!"},
	{name: "8-Bit Oven Drake", kind: "demon", sprite: "balrog", hp: 32, atk: 10, def: 3, xp: 60, score: 210, quip: "exhales a 500-degree convection blast!"},
}

type stepDeltas struct {
	sweetsSlain     int
	demonsSlain     int
	bossesSlain     int
	scopeCreepSlain int
	burstsUsed      int
	loreRead        int
	relicsFound     int
	floorReached    int
}

func dimensionsForTier(cryptTier int) (int, int, int) {
	switch {
	case cryptTier >= 3:
		return 33, 21, 8
	case cryptTier == 2:
		return 29, 19, 7
	case cryptTier == 1:
		return 25, 17, 6
	default:
		return GridWidth, GridHeight, 5
	}
}

func multiplierForTier(pantryTier int) float64 {
	return 1.0 + float64(min(3, max(0, pantryTier)))*0.2
}

// Start creates a fresh SUGAR CRYPT session seeded by the player's claimed slices & expansions.
func (c *Cartridge) Start(_ context.Context, opts cartridge.StartOptions) (cartridge.SessionState, error) {
	seed, attributed := cartridge.BuildAttribution(opts.Claims, opts.Catalog, opts.SeedOverride, opts.HasSeed)
	wing := cartridge.FindAttribution(attributed, "wing_theme")
	relic := cartridge.FindAttribution(attributed, "relic")
	potion := cartridge.FindAttribution(attributed, "consumable")

	playerName := strings.TrimSpace(opts.PlayerName)
	if playerName == "" {
		playerName = opts.Avatar.Name
	}

	exp := opts.Expansions
	healAmt := 16 + exp.GildedPantry*2
	p := Player{
		HP:         38 + exp.GildedPantry*3,
		MaxHP:      38 + exp.GildedPantry*3,
		ATK:        7 + exp.GildedPantry/2,
		DEF:        2,
		Level:      1,
		XP:         0,
		NextXP:     35,
		WeaponName: relic.Title,
		Inventory: []Item{
			{ID: "cake-tonic-1", Name: potion.Title, Kind: "consumable", Heal: healAmt, SourceCake: potion.CakeName, Description: potion.Description},
			{ID: "cake-tonic-2", Name: potion.Title, Kind: "consumable", Heal: healAmt, SourceCake: potion.CakeName, Description: potion.Description},
		},
	}

	st := generateFloor(1, seed, p, attributed, exp, 0)
	rawState, err := jsonx.Encode(st)
	if err != nil {
		return cartridge.SessionState{}, err
	}

	introLog := []string{
		fmt.Sprintf("CARTRIDGE INSERTED: SUGAR CRYPT — %s descends into %s!", opts.Avatar.Name, wing.Title),
		"QUEST: Battle the Sisyphean sweets & 8-bit oven demons to reach Floor 5 and rescue The Sourdough Remnant.",
		fmt.Sprintf("SPECIAL READY: Press [Q] for Cake Burst AoE! Wielding %s (%s). Score mult: %.1fx.", relic.Title, relic.CakeName, st.ScoreMultiplier),
	}

	now := opts.NowUnixMs
	if now == 0 {
		now = time.Now().UnixMilli()
	}

	return cartridge.SessionState{
		ID:              opts.SessionID,
		CartridgeID:     CartridgeID,
		Status:          "active",
		Turn:            0,
		Score:           0,
		PlayerName:      playerName,
		Seed:            seed,
		Avatar:          opts.Avatar,
		AttributedCakes: attributed,
		State:           json.RawMessage(rawState),
		Log:             introLog,
		CreatedUnixMs:   now,
		UpdatedUnixMs:   now,
	}, nil
}

// Step executes one turn of SUGAR CRYPT.
func (c *Cartridge) Step(_ context.Context, sess cartridge.SessionState, act cartridge.ActionRequest) (cartridge.ActionResponse, error) {
	if sess.Status != "active" {
		return cartridge.ActionResponse{}, cartridge.ErrSessionEnded
	}
	var st State
	if err := json.Unmarshal(sess.State, &st); err != nil {
		return cartridge.ActionResponse{}, fmt.Errorf("dungeon: decode state: %w", err)
	}
	if st.ScoreMultiplier <= 0 {
		st.ScoreMultiplier = multiplierForTier(st.Expansions.GildedPantry)
	}

	rng := cartridge.NewRNG(st.RNGState + int64(sess.Turn+1)*131)
	st.LastEffects = nil
	st.LastLore = ""
	st.BurstFX = false
	events := make([]string, 0, 8)
	sfx := make([]string, 0, 5)
	deltas := stepDeltas{floorReached: st.Floor}

	actionType := strings.ToLower(strings.TrimSpace(act.Type))
	if actionType == "" && act.Command != "" {
		actionType, act.Dir = parseShorthand(act.Command)
	}
	if actionType == "" && act.Dir != "" {
		actionType = "move"
	}

	acted := false
	switch actionType {
	case "move":
		dx, dy, ok := dirDelta(act.Dir)
		if !ok {
			return cartridge.ActionResponse{}, fmt.Errorf("%w: unknown dir %q", cartridge.ErrInvalidAction, act.Dir)
		}
		acted = true
		nx, ny := st.Player.X+dx, st.Player.Y+dy
		if idx := enemyAt(st.Enemies, nx, ny); idx >= 0 {
			ev, fx := playerAttack(&st, idx, rng, &sess.Score, &deltas)
			events = append(events, ev...)
			sfx = append(sfx, fx...)
		} else if isWalkable(st.Grid, nx, ny) {
			st.Player.X = nx
			st.Player.Y = ny
			revealExplored(&st, 4)
			sfx = append(sfx, "step")
			ev, fx := handleTileStep(&st, sess.AttributedCakes, rng, &sess.Score, &deltas)
			events = append(events, ev...)
			sfx = append(sfx, fx...)
		} else {
			events = append(events, "Bonk! Solid 8-bit sugarstone brick.")
		}

	case "attack":
		acted = true
		idx := adjacentEnemy(st.Enemies, st.Player.X, st.Player.Y)
		if idx < 0 {
			events = append(events, "You swing your "+st.Player.WeaponName+" dramatically at empty air.")
			sfx = append(sfx, "swing")
		} else {
			ev, fx := playerAttack(&st, idx, rng, &sess.Score, &deltas)
			events = append(events, ev...)
			sfx = append(sfx, fx...)
		}

	case "cake_burst", "burst", "special", "q":
		acted = true
		if st.Player.BurstCooldown > 0 {
			events = append(events, fmt.Sprintf("Cake Burst recharging (%d turns left)!", st.Player.BurstCooldown))
		} else {
			st.Player.BurstCooldown = 5
			st.BurstFX = true
			deltas.burstsUsed++
			sfx = append(sfx, "cake_burst")
			relic := cartridge.FindAttribution(sess.AttributedCakes, "relic")
			hits := 0
			for i := len(st.Enemies) - 1; i >= 0; i-- {
				e := &st.Enemies[i]
				dist := abs(e.X-st.Player.X) + abs(e.Y-st.Player.Y)
				if dist <= 2 {
					hits++
					dmg := st.Player.ATK*2 + 4 - e.DEF
					if dmg < 4 {
						dmg = 4
					}
					e.HP -= dmg
					st.LastEffects = append(st.LastEffects, FloatingText{
						X: e.X, Y: e.Y, Text: fmt.Sprintf("BURST -%d!", dmg), Color: "#38bdf8",
					})
					if e.HP <= 0 {
						recordEnemyKill(&st, i, &sess.Score, &deltas)
						events = append(events, fmt.Sprintf("CAKE BURST vaporizes %s for %d dmg!", e.Name, dmg))
					} else {
						events = append(events, fmt.Sprintf("CAKE BURST blasts %s for %d dmg (%d/%d HP)!", e.Name, dmg, e.HP, e.MaxHP))
					}
				}
			}
			if hits == 0 {
				events = append(events, fmt.Sprintf("You channel %s into a dazzling Cake Burst shockwave! (No enemies within 2 tiles.)", relic.CakeName))
			}
		}

	case "use_item", "use":
		acted = true
		used := false
		for i, item := range st.Player.Inventory {
			if item.Kind == "consumable" && (act.Item == "" || act.Item == item.ID || strings.EqualFold(act.Item, item.Name)) {
				heal := item.Heal
				if heal <= 0 {
					heal = 14
				}
				st.Player.HP += heal
				if st.Player.HP > st.Player.MaxHP {
					st.Player.HP = st.Player.MaxHP
				}
				st.Player.Inventory = append(st.Player.Inventory[:i], st.Player.Inventory[i+1:]...)
				st.LastEffects = append(st.LastEffects, FloatingText{
					X: st.Player.X, Y: st.Player.Y, Text: fmt.Sprintf("+%d HP", heal), Color: "#4ade80",
				})
				events = append(events, fmt.Sprintf("You quaff %s (+%d HP). Delicious.", item.Name, heal))
				sfx = append(sfx, "shrine")
				used = true
				break
			}
		}
		if !used {
			events = append(events, "No usable consumables left in your bakery satchel!")
		}

	case "descend":
		acted = true
		if st.Player.X == st.StairsX && st.Player.Y == st.StairsY {
			nextFloor := st.Floor + 1
			bonus := scaleScore(120*st.Floor, st.ScoreMultiplier)
			sess.Score += bonus
			st = generateFloor(nextFloor, sess.Seed+int64(nextFloor)*7919, st.Player, sess.AttributedCakes, st.Expansions, st.LoreFound)
			deltas.floorReached = st.Floor
			events = append(events, fmt.Sprintf("Descended to Floor %d: %s! (+%d score)", st.Floor, st.FloorTheme, bonus))
			sfx = append(sfx, "level_up")
			if st.Floor == 5 && !st.RescuedRemnant {
				st.RescuedRemnant = true
				rescueBonus := scaleScore(500, st.ScoreMultiplier)
				sess.Score += rescueBonus
				events = append(events, fmt.Sprintf("🎉 THE SOURDOUGH REMNANT RESCUED! Humanity and sentient sweets sign the Harmony Accord! (+%d score — endless deeper delve unlocked!)", rescueBonus))
				sfx = append(sfx, "shrine")
			} else if st.BossAlive {
				events = append(events, "WARNING: A cake-born Floor Boss lurks on this level!")
			}
		} else {
			events = append(events, "Find the carved stairs ('>') before descending.")
		}

	case "wait":
		acted = true
		if st.Player.HP < st.Player.MaxHP && rng.Intn(2) == 0 {
			st.Player.HP++
			events = append(events, "You catch your breath and lick stray frosting (+1 HP).")
		} else {
			events = append(events, "You wait a beat, listening to distant chiptune echoes.")
		}

	default:
		return cartridge.ActionResponse{}, fmt.Errorf("%w: unsupported action %q", cartridge.ErrInvalidAction, act.Type)
	}

	if acted && st.Player.BurstCooldown > 0 && actionType != "cake_burst" && actionType != "burst" && actionType != "special" && actionType != "q" {
		st.Player.BurstCooldown--
	}

	if acted && st.Player.HP > 0 {
		ev, fx := stepEnemies(&st, rng)
		events = append(events, ev...)
		sfx = append(sfx, fx...)
	}

	for st.Player.XP >= st.Player.NextXP {
		st.Player.XP -= st.Player.NextXP
		st.Player.Level++
		st.Player.NextXP = int(float64(st.Player.NextXP) * 1.45)
		st.Player.MaxHP += 6
		st.Player.HP = st.Player.MaxHP
		st.Player.ATK += 2
		if st.Player.Level%2 == 0 {
			st.Player.DEF++
		}
		st.LastEffects = append(st.LastEffects, FloatingText{
			X: st.Player.X, Y: st.Player.Y, Text: "LVL UP!", Color: "#ffd24d",
		})
		events = append(events, fmt.Sprintf("LEVEL UP! Now Level %d (Max HP %d, ATK %d, DEF %d)!", st.Player.Level, st.Player.MaxHP, st.Player.ATK, st.Player.DEF))
		sfx = append(sfx, "level_up")
	}

	bossAlive := false
	for _, e := range st.Enemies {
		if e.IsBoss && e.HP > 0 {
			bossAlive = true
			break
		}
	}
	st.BossAlive = bossAlive

	if st.Player.HP <= 0 {
		st.Player.HP = 0
		sess.Status = "gameover"
		events = append(events, fmt.Sprintf("GAME OVER! %s crumbled on Floor %d with %d points.", sess.Avatar.Name, st.Floor, sess.Score))
		sfx = append(sfx, "game_over")
	}

	var newlyUnlocked []cartridge.AwardView
	if c.store != nil {
		sigCake := cartridge.FindAttribution(sess.AttributedCakes, "wing_theme").CakeName
		if awards, err := c.store.RecordStats(sigCake, func(ps *cartridge.PlayerStats) {
			ps.SweetsSlain += deltas.sweetsSlain
			ps.DemonsSlain += deltas.demonsSlain
			ps.TotalKills += deltas.sweetsSlain + deltas.demonsSlain
			ps.BossesSlain += deltas.bossesSlain
			ps.ScopeCreepSlain += deltas.scopeCreepSlain
			ps.CakeBurstsUsed += deltas.burstsUsed
			ps.LoreRead += deltas.loreRead
			ps.RelicsFound += deltas.relicsFound
			if deltas.floorReached > ps.DeepestFloor {
				ps.DeepestFloor = deltas.floorReached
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
	sess.UpdatedUnixMs = time.Now().UnixMilli()
	sess.Log = appendBounded(sess.Log, events, 35)

	musicTrack := "dungeon"
	if st.BossAlive {
		musicTrack = "boss"
	}

	return cartridge.ActionResponse{
		Session:             sess,
		Events:              events,
		SFX:                 sfx,
		MusicTrack:          musicTrack,
		NewlyUnlockedAwards: newlyUnlocked,
	}, nil
}

func recordEnemyKill(st *State, idx int, score *int, deltas *stepDeltas) {
	e := st.Enemies[idx]
	st.Player.XP += e.XP
	st.Player.Kills++
	st.Player.Crumbs += 5 + st.Floor*3
	*score += scaleScore(e.Score, st.ScoreMultiplier)
	if e.Kind == "sweet" {
		deltas.sweetsSlain++
	} else {
		deltas.demonsSlain++
	}
	if e.IsBoss {
		deltas.bossesSlain++
	}
	if strings.Contains(strings.ToLower(e.Name), "scope creep") {
		deltas.scopeCreepSlain++
	}
	st.Enemies = append(st.Enemies[:idx], st.Enemies[idx+1:]...)
}

func revealExplored(st *State, radius int) {
	if len(st.Explored) != st.Height {
		return
	}
	for y := max(0, st.Player.Y-radius); y <= min(st.Height-1, st.Player.Y+radius); y++ {
		row := []byte(st.Explored[y])
		for x := max(0, st.Player.X-radius); x <= min(st.Width-1, st.Player.X+radius); x++ {
			if abs(x-st.Player.X)+abs(y-st.Player.Y) <= radius+1 {
				row[x] = '1'
			}
		}
		st.Explored[y] = string(row)
	}
}

func scaleScore(base int, mult float64) int {
	if mult <= 0 {
		mult = 1.0
	}
	return int(float64(base)*mult + 0.5)
}

func parseShorthand(cmd string) (string, string) {
	c := strings.ToLower(strings.TrimSpace(cmd))
	switch c {
	case "n", "north", "up":
		return "move", "n"
	case "s", "south", "down":
		return "move", "s"
	case "e", "east", "right":
		return "move", "e"
	case "w", "west", "left":
		return "move", "w"
	case "a", "attack":
		return "attack", ""
	case "q", "burst", "cake_burst", "special":
		return "cake_burst", ""
	case "u", "use", "heal":
		return "use_item", ""
	case "d", "descend", ">":
		return "descend", ""
	case "wait", ".":
		return "wait", ""
	default:
		return c, ""
	}
}

func dirDelta(dir string) (int, int, bool) {
	switch strings.ToLower(strings.TrimSpace(dir)) {
	case "n", "north", "up":
		return 0, -1, true
	case "s", "south", "down":
		return 0, 1, true
	case "e", "east", "right":
		return 1, 0, true
	case "w", "west", "left":
		return -1, 0, true
	default:
		return 0, 0, false
	}
}

func isWalkable(grid []string, x, y int) bool {
	if y < 0 || y >= len(grid) || x < 0 || x >= len(grid[y]) {
		return false
	}
	return grid[y][x] != '#'
}

func setTile(grid []string, x, y int, ch byte) {
	row := []byte(grid[y])
	row[x] = ch
	grid[y] = string(row)
}

func enemyAt(enemies []Enemy, x, y int) int {
	for i := range enemies {
		if enemies[i].HP > 0 && enemies[i].X == x && enemies[i].Y == y {
			return i
		}
	}
	return -1
}

func adjacentEnemy(enemies []Enemy, x, y int) int {
	for i := range enemies {
		if enemies[i].HP <= 0 {
			continue
		}
		if abs(enemies[i].X-x)+abs(enemies[i].Y-y) == 1 {
			return i
		}
	}
	return -1
}

func playerAttack(st *State, idx int, rng *cartridge.RNG, score *int, deltas *stepDeltas) ([]string, []string) {
	e := &st.Enemies[idx]
	events := []string{}
	sfx := []string{"swing"}

	dmg := st.Player.ATK + rng.Range(0, 3) - e.DEF
	crit := rng.Intn(6) == 0
	if crit {
		dmg += 4
	}
	if dmg < 1 {
		dmg = 1
	}
	e.HP -= dmg
	label := fmt.Sprintf("-%d", dmg)
	color := "#ffd24d"
	if crit {
		label = fmt.Sprintf("CRIT -%d!", dmg)
		color = "#ff4d8d"
	}
	st.LastEffects = append(st.LastEffects, FloatingText{X: e.X, Y: e.Y, Text: label, Color: color})

	if e.HP <= 0 {
		name := e.Name
		xp := e.XP
		pts := scaleScore(e.Score, st.ScoreMultiplier)
		kind := e.Kind
		recordEnemyKill(st, idx, score, deltas)
		if kind == "sweet" {
			sfx = append(sfx, "sweet_splat")
		} else {
			sfx = append(sfx, "demon_growl")
		}
		events = append(events, fmt.Sprintf("You obliterate %s for %d dmg! (+%d XP, +%d score)", name, dmg, xp, pts))
	} else {
		sfx = append(sfx, "hit")
		events = append(events, fmt.Sprintf("You whack %s with %s for %d dmg (%d/%d HP). It %s", e.Name, st.Player.WeaponName, dmg, e.HP, e.MaxHP, e.Quip))
	}
	return events, sfx
}

func handleTileStep(st *State, attributed []cartridge.AttributedCake, rng *cartridge.RNG, score *int, deltas *stepDeltas) ([]string, []string) {
	tile := st.Grid[st.Player.Y][st.Player.X]
	switch tile {
	case 'C':
		setTile(st.Grid, st.Player.X, st.Player.Y, '.')
		potion := cartridge.FindAttribution(attributed, "consumable")
		relic := cartridge.FindAttribution(attributed, "relic")
		pts := scaleScore(65+st.Expansions.GildedPantry*15, st.ScoreMultiplier)
		*score += pts
		deltas.relicsFound++
		if rng.Intn(2) == 0 && len(st.Player.Inventory) < 6 {
			item := Item{
				ID:          fmt.Sprintf("tonic-%d-%d", st.Floor, rng.Intn(999)),
				Name:        potion.Title,
				Kind:        "consumable",
				Heal:        16 + st.Floor*2 + st.Expansions.GildedPantry*2,
				SourceCake:  potion.CakeName,
				Description: potion.Description,
			}
			st.Player.Inventory = append(st.Player.Inventory, item)
			st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: "LOOT!", Color: "#ffc82c"})
			return []string{fmt.Sprintf("Chest popped! Found %s (from %s)! (+%d score)", item.Name, potion.CakeName, pts)}, []string{"loot"}
		}
		atkGain := 1
		if st.Expansions.GildedPantry >= 3 && rng.Intn(3) == 0 {
			atkGain = 2
		}
		st.Player.ATK += atkGain
		st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: fmt.Sprintf("+%d ATK", atkGain), Color: "#57d2ff"})
		return []string{fmt.Sprintf("Chest popped! Your %s gleams brighter (+%d ATK, +%d score)!", relic.Title, atkGain, pts)}, []string{"loot"}

	case 'S':
		setTile(st.Grid, st.Player.X, st.Player.Y, '.')
		heal := st.Player.MaxHP / 2
		st.Player.HP += heal
		if st.Player.HP > st.Player.MaxHP {
			st.Player.HP = st.Player.MaxHP
		}
		pts := scaleScore(50, st.ScoreMultiplier)
		*score += pts
		extra := ""
		if st.Expansions.GildedPantry >= 2 {
			st.Player.ATK++
			extra = " & +1 ATK blessing"
		}
		st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: "BLESSED!", Color: "#4ade80"})
		return []string{fmt.Sprintf("You kneel at %s! Restored +%d HP%s (+%d score).", st.ShrineName, heal, extra, pts)}, []string{"shrine"}

	case 'L':
		setTile(st.Grid, st.Player.X, st.Player.Y, '.')
		tablet := cartridge.LoreTablets[(st.Floor-1+st.LoreFound)%len(cartridge.LoreTablets)]
		st.LoreFound++
		st.LastLore = tablet
		deltas.loreRead++
		st.Player.XP += 12
		pts := scaleScore(45, st.ScoreMultiplier)
		*score += pts
		st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: "LORE!", Color: "#c084fc"})
		return []string{fmt.Sprintf("LORE TABLET DISCOVERED (+12 XP, +%d score): %s", pts, tablet)}, []string{"shrine"}

	case 'F':
		if st.Player.Crumbs >= 15 {
			setTile(st.Grid, st.Player.X, st.Player.Y, '.')
			st.Player.Crumbs -= 15
			st.Player.ATK += 2
			st.Player.DEF++
			pts := scaleScore(90, st.ScoreMultiplier)
			*score += pts
			st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: "FORGED!", Color: "#fb923c"})
			return []string{fmt.Sprintf("RELIC FORGE! You temper %s with 15 crumbs (+2 ATK, +1 DEF, +%d score)!", st.Player.WeaponName, pts)}, []string{"level_up"}
		}
		return []string{fmt.Sprintf("Relic Forge ('F'): bring 15 crumbs to temper your gear (+2 ATK, +1 DEF). You have %d crumbs.", st.Player.Crumbs)}, nil

	case 'V':
		dmg := 3 + st.Floor/2
		st.Player.HP -= dmg
		st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: fmt.Sprintf("-%d VENT", dmg), Color: "#fb923c"})
		return []string{fmt.Sprintf("HISS! An 8-bit Oven Vent blasts you for %d HP! (Tip: lure enemies onto vents to scorch them!)", dmg)}, []string{"hit"}

	case '~':
		dmg := 2
		st.Player.HP -= dmg
		st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: "STICKY -2", Color: "#f472b6"})
		return []string{"SQUELCH! You slog through a Frosting Mire (-2 HP)."}, []string{"step"}

	case '^':
		setTile(st.Grid, st.Player.X, st.Player.Y, '.')
		dmg := 3 + st.Floor
		st.Player.HP -= dmg
		st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: fmt.Sprintf("-%d TRAP", dmg), Color: "#ff4d8d"})
		return []string{fmt.Sprintf("SPLAT! You stepped on a rogue caramelized-sugar trap (-%d HP)!", dmg)}, []string{"hit"}

	case '>':
		return []string{"You stand on the carved stone stairs ('>'). Press Enter or Descend to go deeper!"}, nil
	}
	return nil, nil
}

func stepEnemies(st *State, rng *cartridge.RNG) ([]string, []string) {
	events := []string{}
	sfx := []string{}
	for i := range st.Enemies {
		e := &st.Enemies[i]
		if e.HP <= 0 {
			continue
		}
		dist := abs(e.X-st.Player.X) + abs(e.Y-st.Player.Y)
		if dist == 1 {
			dmg := e.ATK + rng.Range(0, 2) - st.Player.DEF
			if dmg < 1 {
				dmg = 1
			}
			st.Player.HP -= dmg
			st.LastEffects = append(st.LastEffects, FloatingText{
				X: st.Player.X, Y: st.Player.Y, Text: fmt.Sprintf("-%d", dmg), Color: "#ff4d8d",
			})
			events = append(events, fmt.Sprintf("%s strikes you for %d dmg!", e.Name, dmg))
			sfx = append(sfx, "hit")
			continue
		}
		if dist <= 7 {
			dx := sign(st.Player.X - e.X)
			dy := sign(st.Player.Y - e.Y)
			candidates := [][2]int{{e.X + dx, e.Y}, {e.X, e.Y + dy}}
			if abs(st.Player.Y-e.Y) > abs(st.Player.X-e.X) {
				candidates[0], candidates[1] = candidates[1], candidates[0]
			}
			for _, c := range candidates {
				if c[0] == e.X && c[1] == e.Y {
					continue
				}
				if isWalkable(st.Grid, c[0], c[1]) && enemyAt(st.Enemies, c[0], c[1]) < 0 && !(c[0] == st.Player.X && c[1] == st.Player.Y) {
					e.X = c[0]
					e.Y = c[1]
					if st.Grid[e.Y][e.X] == 'V' {
						e.HP -= 6
						st.LastEffects = append(st.LastEffects, FloatingText{X: e.X, Y: e.Y, Text: "SCORCH -6", Color: "#fb923c"})
						events = append(events, fmt.Sprintf("An Oven Vent scorches %s for 6 dmg!", e.Name))
					}
					break
				}
			}
		}
	}
	return events, sfx
}

type rect struct{ x, y, w, h int }

func (r rect) cx() int { return r.x + r.w/2 }
func (r rect) cy() int { return r.y + r.h/2 }

func generateFloor(floor int, seed int64, player Player, attributed []cartridge.AttributedCake, exp cartridge.DungeonExpansions, loreFound int) State {
	rng := cartridge.NewRNG(seed)
	w, h, roomCount := dimensionsForTier(exp.CryptSize)
	cells := make([][]byte, h)
	for y := 0; y < h; y++ {
		row := make([]byte, w)
		for x := 0; x < w; x++ {
			row[x] = '#'
		}
		cells[y] = row
	}

	rooms := []rect{
		{x: 1, y: 1, w: rng.Range(4, 6), h: rng.Range(4, 5)},
		{x: w - 7, y: 1, w: rng.Range(4, 6), h: rng.Range(4, 5)},
		{x: 1, y: h - 6, w: rng.Range(4, 6), h: rng.Range(4, 5)},
		{x: w - 7, y: h - 6, w: rng.Range(4, 6), h: rng.Range(4, 5)},
		{x: w/2 - 3, y: h/2 - 2, w: rng.Range(5, 6), h: rng.Range(4, 5)},
	}
	for len(rooms) < roomCount {
		rw := rng.Range(4, 6)
		rh := rng.Range(3, 5)
		rx := rng.Range(2, max(2, w-rw-2))
		ry := rng.Range(2, max(2, h-rh-2))
		rooms = append(rooms, rect{x: rx, y: ry, w: rw, h: rh})
	}

	for _, rm := range rooms {
		for y := rm.y; y < rm.y+rm.h && y < h-1; y++ {
			for x := rm.x; x < rm.x+rm.w && x < w-1; x++ {
				cells[y][x] = '.'
			}
		}
	}

	connect := func(a, b rect) {
		x, y := a.cx(), a.cy()
		tx, ty := b.cx(), b.cy()
		for x != tx {
			cells[y][x] = '.'
			x += sign(tx - x)
		}
		for y != ty {
			cells[y][x] = '.'
			y += sign(ty - y)
		}
		cells[y][x] = '.'
	}
	for i := 0; i < len(rooms); i++ {
		if i != 4 {
			connect(rooms[i], rooms[4])
		}
	}
	connect(rooms[0], rooms[1])
	connect(rooms[2], rooms[3])

	player.X = rooms[0].cx()
	player.Y = rooms[0].cy()

	stairsX := rooms[3].cx()
	stairsY := rooms[3].cy()
	cells[stairsY][stairsX] = '>'

	cells[rooms[2].cy()][rooms[2].cx()] = 'S'
	cells[rooms[1].cy()][rooms[1].cx()] = 'C'
	if rooms[4].cx()+1 < w-1 {
		cells[rooms[4].cy()][rooms[4].cx()+1] = 'C'
	}
	lx, ly := rooms[4].cx()-1, rooms[4].cy()
	if lx > 1 && cells[ly][lx] == '.' {
		cells[ly][lx] = 'L'
	}
	for i := 0; i < exp.GildedPantry && 5+i < len(rooms); i++ {
		rm := rooms[5+i]
		if i%2 == 0 {
			cells[rm.cy()][rm.cx()] = 'C'
		} else {
			cells[rm.cy()][rm.cx()] = 'S'
		}
	}
	if exp.GildedPantry >= 1 && rooms[1].cx()-1 > 1 && cells[rooms[1].cy()][rooms[1].cx()-1] == '.' {
		cells[rooms[1].cy()][rooms[1].cx()-1] = 'S'
	}
	if cells[rooms[4].cy()-1][rooms[4].cx()] == '.' {
		cells[rooms[4].cy()-1][rooms[4].cx()] = '^'
	}
	// v4 interactive features: Relic Forge ('F'), Oven Vent ('V'), Frosting Mire ('~')
	if rooms[2].cx()+1 < w-1 && cells[rooms[2].cy()][rooms[2].cx()+1] == '.' {
		cells[rooms[2].cy()][rooms[2].cx()+1] = 'F'
	}
	if rooms[4].cy()+1 < h-1 && cells[rooms[4].cy()+1][rooms[4].cx()] == '.' {
		cells[rooms[4].cy()+1][rooms[4].cx()] = 'V'
	}
	if rooms[1].cy()+1 < h-1 && cells[rooms[1].cy()+1][rooms[1].cx()] == '.' {
		cells[rooms[1].cy()+1][rooms[1].cx()] = '~'
	}
	if exp.GildedPantry >= 2 && rooms[3].cx()-1 > 1 && cells[rooms[3].cy()][rooms[3].cx()-1] == '.' {
		cells[rooms[3].cy()][rooms[3].cx()-1] = 'F'
	}

	grid := make([]string, h)
	explored := make([]string, h)
	zeroRow := strings.Repeat("0", w)
	for y := 0; y < h; y++ {
		grid[y] = string(cells[y])
		explored[y] = zeroRow
	}

	wing := cartridge.FindAttribution(attributed, "wing_theme")
	shrine := cartridge.FindAttribution(attributed, "shrine")
	bossAttr := cartridge.FindAttribution(attributed, "boss")

	sweets := append([]enemyTemplate{}, sweetRoster...)
	demons := append([]enemyTemplate{}, demonRoster...)
	if exp.BakeryHorde >= 1 {
		sweets = append(sweets, hordeSweetRoster...)
	}
	if exp.BakeryHorde >= 2 {
		demons = append(demons, hordeDemonRoster...)
	}

	enemyCount := 4 + floor + exp.BakeryHorde
	if enemyCount > 12 {
		enemyCount = 12
	}
	enemies := make([]Enemy, 0, enemyCount+1)
	spawnRooms := rooms[1:]
	for i := 0; i < enemyCount; i++ {
		rm := spawnRooms[i%len(spawnRooms)]
		ex := rm.x + rng.Intn(rm.w)
		ey := rm.y + rng.Intn(rm.h)
		if (ex == player.X && ey == player.Y) || (ex == stairsX && ey == stairsY) || enemyAt(enemies, ex, ey) >= 0 {
			continue
		}
		var tmpl enemyTemplate
		if i%2 == 0 {
			tmpl = sweets[rng.Intn(len(sweets))]
		} else {
			tmpl = demons[rng.Intn(len(demons))]
		}
		scale := floor - 1
		isElite := exp.BakeryHorde >= 3 && i%3 == 0
		hp := tmpl.hp + scale*4
		atk := tmpl.atk + scale
		xp := tmpl.xp + scale*5
		sc := tmpl.score + scale*20
		name := tmpl.name
		if isElite {
			name = "Crowned " + name
			hp += 8
			atk += 2
			xp += 18
			sc += 65
		}
		enemies = append(enemies, Enemy{
			ID:      fmt.Sprintf("e-%d-%d", floor, i),
			Name:    name,
			Kind:    tmpl.kind,
			Sprite:  tmpl.sprite,
			X:       ex,
			Y:       ey,
			HP:      hp,
			MaxHP:   hp,
			ATK:     atk,
			DEF:     tmpl.def + scale/2,
			XP:      xp,
			Score:   sc,
			Quip:    tmpl.quip,
			IsElite: isElite,
		})
	}

	bossAlive := false
	if floor >= 2 {
		bx := rooms[3].cx() - 1
		by := rooms[3].cy()
		if bx > 0 && grid[by][bx] != '#' && enemyAt(enemies, bx, by) < 0 {
			enemies = append(enemies, Enemy{
				ID:         fmt.Sprintf("boss-%d", floor),
				Name:       bossAttr.Title,
				Kind:       "boss",
				Sprite:     "malakor",
				X:          bx,
				Y:          by,
				HP:         30 + floor*8,
				MaxHP:      30 + floor*8,
				ATK:        7 + floor*2,
				DEF:        2 + floor/2,
				XP:         60 + floor*15,
				Score:      250 * floor,
				Quip:       fmt.Sprintf("draws forbidden calories from %s!", bossAttr.CakeName),
				IsBoss:     true,
				SourceCake: bossAttr.CakeName,
			})
			bossAlive = true
		}
	}

	biomeID, biomeTitle := biomeForFloor(floor)
	st := State{
		Floor:           floor,
		Biome:           biomeID,
		FloorTheme:      fmt.Sprintf("Floor %d · %s — %s", floor, biomeTitle, wing.Title),
		ShrineName:      shrine.Title,
		Width:           w,
		Height:          h,
		Grid:            grid,
		Explored:        explored,
		Player:          player,
		Enemies:         enemies,
		BossAlive:       bossAlive,
		StairsX:         stairsX,
		StairsY:         stairsY,
		LoreFound:       loreFound,
		Expansions:      exp,
		ScoreMultiplier: multiplierForTier(exp.GildedPantry),
		RNGState:        int64(rng.Next() & 0x7fffffffffffffff), // #nosec G115 -- masked positive
	}
	revealExplored(&st, 4)
	return st
}

func appendBounded(log []string, add []string, limit int) []string {
	log = append(log, add...)
	if len(log) > limit {
		log = log[len(log)-limit:]
	}
	return log
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func sign(v int) int {
	if v < 0 {
		return -1
	}
	if v > 0 {
		return 1
	}
	return 0
}

func biomeForFloor(floor int) (string, string) {
	switch {
	case floor >= 8:
		return "astral_meringue", "Astral Meringue Abyss"
	case floor >= 6:
		return "oven_core", "Molten Oven Core"
	case floor == 5:
		return "sourdough", "Sourdough Sanctum"
	case floor >= 3:
		return "caramel", "Caramel Catacombs"
	default:
		return "sugarstone", "Sugarstone Cellars"
	}
}
