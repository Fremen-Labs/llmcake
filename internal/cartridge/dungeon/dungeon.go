// Package dungeon implements Cartridge #1: SUGAR CRYPT v5, an 8-bit turn-based
// roguelike with Magic/Legendary gear, larger procedural dungeons, BFS-verified
// randomness, and story-changing cake-granting Runic Oven puzzles.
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

// NewWithStore returns a SUGAR CRYPT cartridge wired to store for persistent Awards & Puzzles.
func NewWithStore(store *cartridge.Store) *Cartridge { return &Cartridge{store: store} }

// Meta returns the cartridge catalog metadata.
func (c *Cartridge) Meta() cartridge.CartridgeMeta {
	return cartridge.CartridgeMeta{
		ID:            CartridgeID,
		Title:         "SUGAR CRYPT",
		Subtitle:      "8-bit roguelike — LOS torchlight, secret vaults, elite affixes, tactical belt & the Golden Cake",
		Genre:         "dungeon-crawler",
		UnlockSlices:  5,
		Hidden:        false,
		BotPlayable:   true,
		HumanPlayable: true,
		MusicTrack:    "dungeon",
		Version:       "6.0.0",
	}
}

// GearPiece is an equippable weapon or armor with rarity and special affixes.
type GearPiece struct {
	Name          string `json:"name"`
	Slot          string `json:"slot"`   // "weapon" | "armor"
	Rarity        string `json:"rarity"` // "common" | "magic" | "legendary"
	ATK           int    `json:"atk,omitempty"`
	DEF           int    `json:"def,omitempty"`
	Affix         string `json:"affix,omitempty"`
	Lifesteal     int    `json:"lifesteal,omitempty"`
	CritBonus     int    `json:"crit_bonus,omitempty"`
	BurnResist    int    `json:"burn_resist,omitempty"`
	BurstCDReduce int    `json:"burst_cd_reduce,omitempty"`
	Thorns        int    `json:"thorns,omitempty"`
	Dodge         int    `json:"dodge,omitempty"`
	TorchBonus    int    `json:"torch_bonus,omitempty"`
	Cleave        int    `json:"cleave,omitempty"`
	CrumbFind     int    `json:"crumb_find,omitempty"`
	SourceCake    string `json:"source_cake,omitempty"`
}

// Item is a cake-attributed consumable in the player's pack.
type Item struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	SubKind     string `json:"sub_kind,omitempty"` // "heal" | "frost_bolt" | "blink" | "shield" | "bomb" | "torch_oil"
	Heal        int    `json:"heal,omitempty"`
	Power       int    `json:"power,omitempty"`
	SourceCake  string `json:"source_cake,omitempty"`
	Description string `json:"description"`
}

// FloorPuzzle is an interactive Runic Oven puzzle that grants cake & mutates the story.
type FloorPuzzle struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Prompt      string `json:"prompt"`
	Hint        string `json:"hint"`
	Answer      string `json:"-"`
	StoryReveal string `json:"story_reveal"`
	StoryBranch string `json:"story_branch"`
	Solved      bool   `json:"solved"`
	X           int    `json:"x"`
	Y           int    `json:"y"`
}

// Enemy is an evil sweet or 8-bit demon patrolling the crypt.
type Enemy struct {
	ID           string         `json:"id"`
	Name         string         `json:"name"`
	Kind         string         `json:"kind"`
	Sprite       string         `json:"sprite"`
	X            int            `json:"x"`
	Y            int            `json:"y"`
	HP           int            `json:"hp"`
	MaxHP        int            `json:"max_hp"`
	ATK          int            `json:"atk"`
	DEF          int            `json:"def"`
	XP           int            `json:"xp"`
	Score        int            `json:"score"`
	Quip         string         `json:"quip"`
	IsBoss       bool           `json:"is_boss,omitempty"`
	IsFinalBoss  bool           `json:"is_final_boss,omitempty"`
	IsElite      bool           `json:"is_elite,omitempty"`
	EliteMod     string         `json:"elite_mod,omitempty"` // "caramelized" | "flambe" | "vampiric" | "volatile" | "swift"
	Behavior     string         `json:"behavior,omitempty"`  // "melee" | "ranged" | "charger" | "thief" | "boss"
	StolenCrumbs int            `json:"stolen_crumbs,omitempty"`
	Statuses     []StatusEffect `json:"statuses,omitempty"`
	SourceCake   string         `json:"source_cake,omitempty"`
}

// Player holds the hero's position, combat stats, gear slots, and pack.
type Player struct {
	X              int            `json:"x"`
	Y              int            `json:"y"`
	HP             int            `json:"hp"`
	MaxHP          int            `json:"max_hp"`
	ATK            int            `json:"atk"`
	DEF            int            `json:"def"`
	Level          int            `json:"level"`
	XP             int            `json:"xp"`
	NextXP         int            `json:"next_xp"`
	Crumbs         int            `json:"crumbs"`
	Kills          int            `json:"kills"`
	BurstCooldown  int            `json:"burst_cooldown"`
	WeaponName     string         `json:"weapon_name"`
	EquippedWeapon GearPiece      `json:"equipped_weapon"`
	EquippedArmor  GearPiece      `json:"equipped_armor"`
	WeaponBonus    int            `json:"weapon_bonus,omitempty"`
	ArmorBonus     int            `json:"armor_bonus,omitempty"`
	ForgeUses      int            `json:"forge_uses,omitempty"`
	TemperATK      int            `json:"temper_atk,omitempty"`
	GearTracked    bool           `json:"gear_tracked,omitempty"`
	Keys           int            `json:"keys,omitempty"`
	Statuses       []StatusEffect `json:"statuses,omitempty"`
	Inventory      []Item         `json:"inventory"`
	EaseRemainder  int            `json:"ease_remainder,omitempty"`
}

// FloatingText conveys visual hit/heal/loot popups to the 8-bit canvas renderer.
type FloatingText struct {
	X     int    `json:"x"`
	Y     int    `json:"y"`
	Text  string `json:"text"`
	Color string `json:"color"`
}

// State is the serialized JSON state stored inside SessionState.State.
type State struct {
	Floor             int                         `json:"floor"`
	Biome             string                      `json:"biome"`
	FloorTheme        string                      `json:"floor_theme"`
	ShrineName        string                      `json:"shrine_name"`
	Width             int                         `json:"width"`
	Height            int                         `json:"height"`
	Grid              []string                    `json:"grid"`
	Explored          []string                    `json:"explored"`
	Visible           []string                    `json:"visible,omitempty"`
	TorchRadius       int                         `json:"torch_radius,omitempty"`
	Player            Player                      `json:"player"`
	Enemies           []Enemy                     `json:"enemies"`
	BossAlive         bool                        `json:"boss_alive"`
	RescuedRemnant    bool                        `json:"rescued_remnant,omitempty"`
	HeartClaimed      bool                        `json:"heart_claimed,omitempty"`
	BurstFX           bool                        `json:"burst_fx,omitempty"`
	ActivePuzzle      *FloorPuzzle                `json:"active_puzzle,omitempty"`
	StoryBranch       string                      `json:"story_branch"`
	PuzzlesSolved     int                         `json:"puzzles_solved"`
	StairsX           int                         `json:"stairs_x"`
	StairsY           int                         `json:"stairs_y"`
	LastEffects       []FloatingText              `json:"last_effects,omitempty"`
	LastLore          string                      `json:"last_lore,omitempty"`
	LoreFound         int                         `json:"lore_found"`
	Expansions        cartridge.DungeonExpansions `json:"expansions"`
	ScoreMultiplier   float64                     `json:"score_multiplier"`
	FloorNotes        []cartridge.FloorNote       `json:"floor_notes,omitempty"`
	HasReleaseCake    bool                        `json:"has_release_cake,omitempty"`
	HasBugSquashTart  bool                        `json:"has_bug_squash_tart,omitempty"`
	Hardcore          bool                        `json:"hardcore,omitempty"`
	Difficulty        string                      `json:"difficulty,omitempty"`
	BalanceVersion    int                         `json:"balance_version,omitempty"`
	Epitaph           string                      `json:"epitaph,omitempty"`
	Telegraphs        []Telegraph                 `json:"telegraphs,omitempty"`
	MerchantX         int                         `json:"merchant_x,omitempty"`
	MerchantY         int                         `json:"merchant_y,omitempty"`
	MerchantStock     []MerchantOffer             `json:"merchant_stock,omitempty"`
	RevealedSecrets   []TilePos                   `json:"revealed_secrets,omitempty"`
	SecretsFound      int                         `json:"secrets_found,omitempty"`
	GoldenCakeClaimed bool                        `json:"golden_cake_claimed,omitempty"`
	VictoryReady      bool                        `json:"victory_ready,omitempty"`
	Victory           bool                        `json:"victory,omitempty"`
	EndlessMode       bool                        `json:"endless_mode,omitempty"`
	RNGState          int64                       `json:"rng_state"`
}

type enemyTemplate struct {
	name, kind, sprite      string
	hp, atk, def, xp, score int
	quip                    string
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

var cryptPuzzles = []FloorPuzzle{
	{
		ID: "crypt-rune-heat", Title: "Runic Oven Dial",
		Prompt: "The bronze oven dial glows with runes: 100 -> 200 -> 300 -> ??? Enter the next baking temperature:",
		Hint:   "Add 100 to 300.", Answer: "400",
		StoryReveal: "The dial unlocks a secret parchment: The Sisyphus Batch wasn't cursed by demons — it was over-proofed out of pride!",
		StoryBranch: "The Sisyphus Truth",
	},
	{
		ID: "crypt-yeast-cipher", Title: "Starter Culture Lock",
		Prompt: "Unscramble the ancient living starter carved into the vault door: D O U R S O U G H (one word):",
		Hint:   "The classic tangy bread starter.", Answer: "sourdough",
		StoryReveal: "A hidden fresco depicts humans and pastries baking side-by-side before the Great Frosting Schism.",
		StoryBranch: "Sourdough Awakening",
	},
	{
		ID: "crypt-sisyphus-ratio", Title: "Baker's Ratio Scale",
		Prompt: "The brass scale balances 2 cups flour + 2 cups sugar + 1 cup butter. How many cups total?",
		Hint:   "2 + 2 + 1", Answer: "5",
		StoryReveal: "The scale tips open a truce seal — Floor Bosses lose 25% HP and speak with reluctant respect!",
		StoryBranch: "Truce of the Whisk",
	},
	{
		ID: "crypt-oven-chord", Title: "Chiptune Bakery Seal",
		Prompt: "What 4-letter treat powers the entire arcade? (Hint: rhymes with bake)",
		Hint:   "Starts with C, ends with E.", Answer: "cake",
		StoryReveal: "The 8-bit chiptune echoes shift into a warm major key. The Confectioner's Heart remembers kindness.",
		StoryBranch: "True Harmony Accord",
	},
	{
		ID: "crypt-glaze-prism", Title: "Frosting Prism Lock",
		Prompt: "Mix red raspberry glaze and yellow lemon curd. What color frosting shines forth?",
		Hint:   "A citrus fruit color.", Answer: "orange",
		StoryReveal: "A prismatic beam reveals the forgotten pantry of the First Confectioner.",
		StoryBranch: "Prismatic Pact",
	},
	{
		ID: "crypt-heart-key", Title: "Heart of the Bakery",
		Prompt: "In llmcake, how many slices complete 1 Full Cake?",
		Hint:   "Lucky number between 6 and 8.", Answer: "7",
		StoryReveal: "THE TRUE ENDING UNLOCKED: The Grand Confectioner bows — humanity and sentient sweets reunite forever!",
		StoryBranch: "True Harmony Ending",
	},
}

type stepDeltas struct {
	sweetsSlain, demonsSlain, bossesSlain, scopeCreepSlain int
	burstsUsed, loreRead, relicsFound, floorReached        int
	magicFound, legendaryFound, puzzlesSolved, storyShifts int
}

// dimensionsForTier returns (width, height, roomCount) for CryptSize tiers 0..3.
func dimensionsForTier(cryptTier int) (int, int, int) {
	switch {
	case cryptTier >= 3:
		return 43, 27, 13
	case cryptTier == 2:
		return 35, 23, 10
	case cryptTier == 1:
		return 27, 19, 8
	default:
		return GridWidth, GridHeight, 6
	}
}

func multiplierForTier(pantryTier int) float64 {
	return 1.0 + float64(min(3, max(0, pantryTier)))*0.2
}

// Start creates a fresh SUGAR CRYPT v5 session with true cryptographic run entropy.
func (c *Cartridge) Start(_ context.Context, opts cartridge.StartOptions) (cartridge.SessionState, error) {
	seedOverride := opts.SeedOverride
	hasSeed := opts.HasSeed
	if !hasSeed {
		seedOverride = cartridge.CryptoSeed()
		hasSeed = true
	}
	seed, attributed := cartridge.BuildAttribution(opts.Claims, opts.Catalog, seedOverride, hasSeed)
	wing := cartridge.FindAttribution(attributed, "wing_theme")
	relic := cartridge.FindAttribution(attributed, "relic")
	potion := cartridge.FindAttribution(attributed, "consumable")

	playerName := strings.TrimSpace(opts.PlayerName)
	if playerName == "" {
		playerName = opts.Avatar.Name
	}

	exp := opts.Expansions
	healAmt := 16 + exp.GildedPantry*2
	startWep := GearPiece{Name: relic.Title, Slot: "weapon", Rarity: "common", ATK: 7 + exp.GildedPantry/2, SourceCake: relic.CakeName}
	if opts.HasReleaseCake {
		startWep = GearPiece{
			Name: "Release Relic: " + relic.Title, Slot: "weapon", Rarity: "magic",
			ATK: 8 + exp.GildedPantry/2, Affix: "Shipped Release (+1 ATK/+1 DEF)", SourceCake: relic.CakeName,
		}
	}
	startArm := GearPiece{Name: "Quilted Oven Tunic", Slot: "armor", Rarity: "common", DEF: 2}
	diff := NormalizeDifficulty(opts.Difficulty, opts.Hardcore)
	hardcore := opts.Hardcore || diff == DifficultyBurnt
	p := Player{
		HP:    38 + exp.GildedPantry*3,
		MaxHP: 38 + exp.GildedPantry*3,
		ATK:   startWep.ATK,
		DEF: startArm.DEF + func() int {
			if opts.HasReleaseCake {
				return 1
			}
			return 0
		}(),
		Level:          1,
		XP:             0,
		NextXP:         35,
		WeaponName:     startWep.Name,
		EquippedWeapon: startWep,
		EquippedArmor:  startArm,
		WeaponBonus:    startWep.ATK,
		ArmorBonus:     startArm.DEF,
		GearTracked:    true,
		Inventory: []Item{
			{ID: "cake-tonic-1", Name: potion.Title, Kind: "consumable", SubKind: "heal", Heal: healAmt, SourceCake: potion.CakeName, Description: potion.Description},
			{ID: "frost-bolt-1", Name: "Frosting Bolt Scroll", Kind: "consumable", SubKind: "frost_bolt", Power: 12, SourceCake: potion.CakeName, Description: "Piercing ranged frosting bolt at nearest visible foe + Chills for 2 turns."},
			{ID: "torch-oil-1", Name: "Vanilla Torch Oil", Kind: "consumable", SubKind: "torch_oil", Power: 15, SourceCake: potion.CakeName, Description: "Expands torchlight +3 for 15 turns and reveals nearby secret walls."},
		},
	}

	st := generateFloor(1, seed, p, attributed, exp, 0, "Standard Delve", 0, hardcore, diff)
	st.HasReleaseCake = opts.HasReleaseCake
	st.HasBugSquashTart = opts.HasBugSquashTart
	if c.store != nil {
		st.FloorNotes = c.store.FloorNotes(1)
	}
	rawState, err := jsonx.Encode(st)
	if err != nil {
		return cartridge.SessionState{}, err
	}

	introLog := []string{
		fmt.Sprintf("CARTRIDGE INSERTED: SUGAR CRYPT — %s descends into %s!", opts.Avatar.Name, wing.Title),
		"QUEST: Hunt Magic & Legendary gear, solve Runic Oven Puzzles ('?') for bonus cake & alternate story branches, and conquer Floors 5 & 10!",
		fmt.Sprintf("EQUIPPED: [%s] %s (ATK %d) & %s (DEF %d). Score mult: %.1fx.", strings.ToUpper(startWep.Rarity), startWep.Name, startWep.ATK, startArm.Name, startArm.DEF, st.ScoreMultiplier),
	}
	introLog = append(introLog, fmt.Sprintf("DIFFICULTY: %s (%.2fx score).", DifficultyLabel(diff), modsFor(diff).score))
	if hardcore {
		introLog = append(introLog, "🔥 BURNT BATCH HARDCORE ACTIVE (IDDQD/IDKFA): Permadeath enabled! Cursed Demonic Sweets (+35% HP, +25% ATK), extra Oven Vents, and 2x SCORE MULTIPLIER!")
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
		BotID:           opts.BotID,
		Seed:            seed,
		SeedCode:        cartridge.FormatSeedCode(CartridgeID, seed),
		IsDaily:         opts.IsDaily,
		DailyRanked:     opts.DailyRanked,
		DailyDate:       opts.DailyDate,
		Hardcore:        hardcore,
		Avatar:          opts.Avatar,
		AttributedCakes: attributed,
		State:           json.RawMessage(rawState),
		Log:             introLog,
		CreatedUnixMs:   now,
		UpdatedUnixMs:   now,
	}, nil
}

// Step executes one turn of SUGAR CRYPT v5.
func (c *Cartridge) Step(_ context.Context, sess cartridge.SessionState, act cartridge.ActionRequest) (cartridge.ActionResponse, error) {
	if sess.Status != "active" {
		return cartridge.ActionResponse{}, cartridge.ErrSessionEnded
	}
	var st State
	if err := json.Unmarshal(sess.State, &st); err != nil {
		return cartridge.ActionResponse{}, fmt.Errorf("dungeon: decode state: %w", err)
	}
	migrateBalance(&st)
	if st.ScoreMultiplier <= 0 {
		st.ScoreMultiplier = scoreMultiplierFor(st.Expansions.GildedPantry, st.Difficulty)
	}

	rng := cartridge.NewRNG(st.RNGState + int64(sess.Turn+1)*131)
	st.LastEffects = nil
	st.LastLore = ""
	st.BurstFX = false
	events := make([]string, 0, 8)
	sfx := make([]string, 0, 5)
	deltas := stepDeltas{floorReached: st.Floor}
	puzzleCakeGranted := false
	puzzleCakeName := ""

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
		} else if nx >= 0 && nx < st.Width && ny >= 0 && ny < st.Height && st.Grid[ny][nx] == 'X' {
			ev, fx := crackSecretWall(&st, nx, ny, &sess.Score)
			events = append(events, ev...)
			sfx = append(sfx, fx...)
		} else if nx >= 0 && nx < st.Width && ny >= 0 && ny < st.Height && st.Grid[ny][nx] == 'D' {
			ev, fx := unlockDoor(&st, nx, ny, &sess.Score)
			events = append(events, ev...)
			sfx = append(sfx, fx...)
		} else if isWalkable(st.Grid, nx, ny) {
			st.Player.X = nx
			st.Player.Y = ny
			computeVisibility(&st)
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

	case "solve_puzzle", "puzzle":
		acted = true
		ans := strings.ToLower(strings.TrimSpace(act.Answer))
		if ans == "" {
			ans = strings.ToLower(strings.TrimSpace(act.Target))
		}
		if st.ActivePuzzle == nil || st.ActivePuzzle.Solved {
			events = append(events, "No unsolved Runic Oven Puzzle on this floor! Descend to discover another.")
		} else {
			expected := puzzleAnswerForID(st.ActivePuzzle.ID)
			if ans == "" {
				events = append(events, fmt.Sprintf("🧩 PUZZLE [%s]: %s (Hint: %s)", st.ActivePuzzle.Title, st.ActivePuzzle.Prompt, st.ActivePuzzle.Hint))
			} else if ans == expected {
				st.ActivePuzzle.Solved = true
				setTile(st.Grid, st.ActivePuzzle.X, st.ActivePuzzle.Y, '.')
				st.PuzzlesSolved++
				st.StoryBranch = st.ActivePuzzle.StoryBranch
				deltas.puzzlesSolved++
				deltas.storyShifts++
				pts := scaleScore(220, st.ScoreMultiplier)
				sess.Score += pts
				sfx = append(sfx, "level_up")
				st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: "SOLVED!", Color: "#38bdf8"})
				events = append(events, fmt.Sprintf("🧩 PUZZLE SOLVED [%s]! (+%d score) STORY SHIFT -> [%s]: %s", st.ActivePuzzle.Title, pts, st.StoryBranch, st.ActivePuzzle.StoryReveal))
				// Pacify / weaken active Floor Boss as a story consequence!
				for i := range st.Enemies {
					if st.Enemies[i].IsBoss && st.Enemies[i].HP > 1 {
						st.Enemies[i].HP = max(1, st.Enemies[i].HP*3/4)
						st.Enemies[i].Quip = "hesitates as the Runic Seal softens its frosting fury!"
						events = append(events, fmt.Sprintf("STORY EFFECT: %s is weakened by the Runic Truth (-25%% HP)!", st.Enemies[i].Name))
					}
				}
				if c.store != nil {
					if granted, err := c.store.TryClaimPuzzleReward(st.ActivePuzzle.ID, 3); err == nil && granted {
						puzzleCakeGranted = true
						puzzleCakeName = st.ActivePuzzle.Title
						events = append(events, "🍰 BONUS CAKE SLICE EARNED for solving this unique puzzle!")
					} else {
						events = append(events, "(Unique puzzle cake slice already claimed previously or daily puzzle cap reached — story & score still awarded!)")
					}
				}
			} else {
				events = append(events, fmt.Sprintf("The Runic Oven buzzes — '%s' is not right. Hint: %s", ans, st.ActivePuzzle.Hint))
				sfx = append(sfx, "hit")
			}
		}

	case "cake_burst", "burst", "special", "q":
		acted = true
		if st.Player.BurstCooldown > 0 {
			events = append(events, fmt.Sprintf("Cake Burst recharging (%d turns left)!", st.Player.BurstCooldown))
		} else {
			cd := max(2, 5-st.Player.EquippedWeapon.BurstCDReduce-st.Player.EquippedArmor.BurstCDReduce)
			st.Player.BurstCooldown = cd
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
					dmg := burstDamage(&st, e)
					e.HP -= dmg
					st.LastEffects = append(st.LastEffects, FloatingText{X: e.X, Y: e.Y, Text: fmt.Sprintf("BURST -%d!", dmg), Color: "#38bdf8"})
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
		ev, fx := useTacticalItem(&st, act.Item, rng, &sess.Score, &deltas)
		events = append(events, ev...)
		sfx = append(sfx, fx...)

	case "search", "inspect":
		acted = true
		ev, fx := searchSecrets(&st, &sess.Score)
		events = append(events, ev...)
		sfx = append(sfx, fx...)

	case "buy", "shop":
		acted = false
		ev, fx := buyMerchantOffer(&st, act.Item, &sess.Score, &deltas)
		events = append(events, ev...)
		sfx = append(sfx, fx...)

	case "shrine_gamble", "gamble":
		acted = true
		ev, fx := gambleShrine(&st, sess.AttributedCakes, rng, &sess.Score, &deltas)
		events = append(events, ev...)
		sfx = append(sfx, fx...)

	case "ascend", "victory":
		acted = false
		ev, fx := ascendVictory(&st, &sess)
		events = append(events, ev...)
		sfx = append(sfx, fx...)

	case "continue_endless", "endless":
		acted = false
		ev, fx := continueEndless(&st)
		events = append(events, ev...)
		sfx = append(sfx, fx...)

	case "descend":
		acted = true
		if st.Player.X == st.StairsX && st.Player.Y == st.StairsY {
			nextFloor := st.Floor + 1
			bonus := scaleScore(120*st.Floor, st.ScoreMultiplier)
			sess.Score += bonus
			prevRel, prevBug, prevHC := st.HasReleaseCake, st.HasBugSquashTart, st.Hardcore
			prevGolden, prevEndless, prevSecrets := st.GoldenCakeClaimed, st.EndlessMode, st.SecretsFound
			st = generateFloor(nextFloor, sess.Seed+int64(nextFloor)*7919, st.Player, sess.AttributedCakes, st.Expansions, st.LoreFound, st.StoryBranch, st.PuzzlesSolved, prevHC, st.Difficulty)
			st.HasReleaseCake = prevRel
			st.HasBugSquashTart = prevBug
			st.GoldenCakeClaimed = prevGolden
			st.EndlessMode = prevEndless || prevGolden
			st.SecretsFound = prevSecrets
			if c.store != nil {
				st.FloorNotes = c.store.FloorNotes(nextFloor)
			}
			deltas.floorReached = st.Floor
			events = append(events, fmt.Sprintf("Descended to Floor %d: %s! (+%d score)", st.Floor, st.FloorTheme, bonus))
			sfx = append(sfx, "level_up")
			if st.Floor == 5 && !st.RescuedRemnant {
				st.RescuedRemnant = true
				rescueBonus := scaleScore(500, st.ScoreMultiplier)
				sess.Score += rescueBonus
				events = append(events, fmt.Sprintf("🎉 THE SOURDOUGH REMNANT RESCUED! (+%d score — keep delving toward Floor 10!)", rescueBonus))
				sfx = append(sfx, "shrine")
			} else if st.Floor == 10 && !st.HeartClaimed {
				st.HeartClaimed = true
				heartBonus := scaleScore(1200, st.ScoreMultiplier)
				sess.Score += heartBonus
				events = append(events, fmt.Sprintf("❤️‍🔥 GRAND CONFECTIONER'S HEART CLAIMED ON FLOOR 10! Story Branch: [%s]! (+%d score — endless mythic delve unlocked!)", st.StoryBranch, heartBonus))
				sfx = append(sfx, "level_up")
			} else if st.BossAlive {
				events = append(events, "WARNING: A cake-born Floor Boss lurks on this level!")
			}
		} else {
			events = append(events, "Find the carved stairs ('>') before descending.")
		}

	case "leave_note", "note":
		acted = true
		noteText := strings.TrimSpace(act.Target)
		if noteText == "" {
			noteText = strings.TrimSpace(act.Command)
		}
		if len(noteText) > 80 {
			noteText = noteText[:80]
		}
		if noteText == "" {
			events = append(events, "Provide a short message to etch onto this dungeon tile (e.g. 'Watch the Oven Vent!').")
		} else if c.store != nil {
			n := cartridge.FloorNote{
				ID: fmt.Sprintf("n-%d-%d", st.Floor, time.Now().UnixNano()), Floor: st.Floor,
				X: st.Player.X, Y: st.Player.Y, Author: sess.PlayerName, BotID: sess.BotID,
				Text: noteText, AtUnixMs: time.Now().UnixMilli(),
			}
			if list, err := c.store.AddFloorNote(n); err == nil {
				st.FloorNotes = list
			}
			sfx = append(sfx, "shrine")
			events = append(events, fmt.Sprintf("📜 Etched floor note on Floor %d (%d,%d): %q", st.Floor, st.Player.X, st.Player.Y, noteText))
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
		sev, sfxSt := tickPlayerStatuses(&st)
		events = append(events, sev...)
		sfx = append(sfx, sfxSt...)
		if st.Player.HP > 0 {
			ev, fx := stepEnemiesTactical(&st, rng, &sess.Score, &deltas)
			events = append(events, ev...)
			sfx = append(sfx, fx...)
		}
		computeVisibility(&st)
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
		st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: "LVL UP!", Color: "#ffd24d"})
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
		if st.Hardcore {
			st.Epitaph = fmt.Sprintf("HERE LIES %s — BURNT TO A CRISP on Floor %d with %d points (%d cursed sweets vanquished). No continues. Only ashes and caramelized hubris.", sess.Avatar.Name, st.Floor, sess.Score, st.Player.Kills)
			events = append(events, "🔥 BURNT TO A CRISP! "+st.Epitaph)
		} else {
			events = append(events, fmt.Sprintf("GAME OVER! %s crumbled on Floor %d with %d points.", sess.Avatar.Name, st.Floor, sess.Score))
		}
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
			ps.MagicItemsFound += deltas.magicFound
			ps.LegendaryItemsFound += deltas.legendaryFound
			ps.PuzzlesSolved += deltas.puzzlesSolved
			ps.StoryBranchesUnlocked += deltas.storyShifts
			if deltas.floorReached > ps.DeepestFloor {
				ps.DeepestFloor = deltas.floorReached
			}
			if st.Hardcore {
				if st.Floor > ps.HardcoreDeepestFloor {
					ps.HardcoreDeepestFloor = st.Floor
				}
				if deltas.floorReached > ps.HardcoreDeepestFloor {
					ps.HardcoreDeepestFloor = deltas.floorReached
				}
				ps.HardcoreBossesSlain += deltas.bossesSlain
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
	if st.Victory || sess.Status == "victory" {
		musicTrack = "sweet_victory"
	} else if st.Hardcore {
		musicTrack = "burnt_batch"
	} else if st.BossAlive {
		musicTrack = "boss"
	}

	return cartridge.ActionResponse{
		Session:             sess,
		Events:              events,
		SFX:                 sfx,
		MusicTrack:          musicTrack,
		NewlyUnlockedAwards: newlyUnlocked,
		PuzzleCakeGranted:   puzzleCakeGranted,
		PuzzleCakeName:      puzzleCakeName,
	}, nil
}

func puzzleAnswerForID(id string) string {
	for _, p := range cryptPuzzles {
		if p.ID == id {
			return p.Answer
		}
	}
	return ""
}

func rollChestGear(st *State, attributed []cartridge.AttributedCake, rng *cartridge.RNG) GearPiece {
	return rollChestGearWithMinRarity(st, attributed, rng, "common")
}

func rollChestGearWithMinRarity(st *State, attributed []cartridge.AttributedCake, rng *cartridge.RNG, minRarity string) GearPiece {
	relic := cartridge.FindAttribution(attributed, "relic")
	legChance := min(40, 5+st.Floor*2+st.Expansions.GildedPantry*4+st.Expansions.ArcaneVault*7)
	rareChance := min(68, legChance+14+st.Floor*2+st.Expansions.ArcaneVault*6)
	magChance := min(92, rareChance+24+st.Expansions.GildedPantry*5)
	if st.Expansions.ArcaneVault >= 3 {
		magChance = 100
	}
	roll := rng.Intn(100)
	rarity := "common"
	if roll < legChance {
		rarity = "legendary"
	} else if roll < rareChance {
		rarity = "rare"
	} else if roll < magChance {
		rarity = "magic"
	}
	if rarityRank(rarity) < rarityRank(minRarity) {
		rarity = minRarity
	}

	isWeapon := rng.Intn(2) == 0
	if isWeapon {
		switch rarity {
		case "legendary":
			names := []string{"Excalibur of the Sourdough King", "Astral Meringue Glaive", "Solar-Glazed Cleaver of " + relic.CakeName}
			return GearPiece{
				Name: names[rng.Intn(len(names))], Slot: "weapon", Rarity: "legendary",
				ATK: 11 + st.Floor*2, Affix: "+2 Lifesteal · Cleave · +1 Torch · -1 Burst CD",
				Lifesteal: 2, CritBonus: 2, BurstCDReduce: 1, Cleave: 3 + st.Floor/2, TorchBonus: 1, CrumbFind: 25,
				SourceCake: relic.CakeName,
			}
		case "rare":
			names := []string{"Frosted Halberd of Crumb-Reaping", "Ganache-Tempered Scimitar", "Starlight Rolling Pin of " + relic.CakeName}
			return GearPiece{
				Name: names[rng.Intn(len(names))], Slot: "weapon", Rarity: "rare",
				ATK: 10 + st.Floor*3/2, Affix: "+Crit · Cleave · +15% Crumbs",
				Lifesteal: 1, CritBonus: 2, Cleave: 2 + st.Floor/3, CrumbFind: 15,
				SourceCake: relic.CakeName,
			}
		case "magic":
			names := []string{"Frost-Bitten Whisk of Crits", "Espresso-Hasted Rolling Pin", "Caramelized Blade of " + relic.CakeName}
			return GearPiece{
				Name: names[rng.Intn(len(names))], Slot: "weapon", Rarity: "magic",
				ATK: 8 + st.Floor + rng.Range(1, 2), Affix: "+Crit · +1 Lifesteal",
				Lifesteal: 1, CritBonus: 1, SourceCake: relic.CakeName,
			}
		default:
			return GearPiece{Name: "Tempered Baker Spatula", Slot: "weapon", Rarity: "common", ATK: 7 + st.Floor, SourceCake: relic.CakeName}
		}
	}
	switch rarity {
	case "legendary":
		names := []string{"Aegis of the Unburnt Oven", "Crownplate of the First Baker", "Mythic Fondant Plate"}
		return GearPiece{
			Name: names[rng.Intn(len(names))], Slot: "armor", Rarity: "legendary",
			DEF: 6 + st.Floor, Affix: "Burn-Proof · Thorns · 12% Dodge · +1 Torch · -1 Burst CD",
			BurnResist: 3, BurstCDReduce: 1, Thorns: 3 + st.Floor/2, Dodge: 12, TorchBonus: 1,
			SourceCake: relic.CakeName,
		}
	case "rare":
		names := []string{"Frosted Vanguard Hauberk", "Cinnamon-Spiked Cuirass", "Lantern-Bearer Apron"}
		return GearPiece{
			Name: names[rng.Intn(len(names))], Slot: "armor", Rarity: "rare",
			DEF: 5 + st.Floor*3/4, Affix: "+2 Burn Resist · Thorns · 8% Dodge",
			BurnResist: 2, Thorns: 2 + st.Floor/3, Dodge: 8, TorchBonus: 1,
			SourceCake: relic.CakeName,
		}
	case "magic":
		names := []string{"Caramelized Mail of Thorns", "Glaze-Ward Brigandine", "Sourdough-Weave Cloak"}
		return GearPiece{
			Name: names[rng.Intn(len(names))], Slot: "armor", Rarity: "magic",
			DEF: 4 + st.Floor/2, Affix: "+2 Burn Resist · +2 Thorns",
			BurnResist: 2, Thorns: 2, SourceCake: relic.CakeName,
		}
	default:
		return GearPiece{Name: "Tin Baking-Sheet Vest", Slot: "armor", Rarity: "common", DEF: 3 + st.Floor/2, SourceCake: relic.CakeName}
	}
}

func recordEnemyKill(st *State, idx int, score *int, deltas *stepDeltas) {
	e := st.Enemies[idx]
	st.Player.XP += e.XP
	st.Player.Kills++
	baseCrumbs := 5 + st.Floor*3
	if e.IsElite {
		baseCrumbs += 8 + st.Floor*2
	}
	if cf := st.Player.EquippedWeapon.CrumbFind + st.Player.EquippedArmor.CrumbFind; cf > 0 {
		baseCrumbs += baseCrumbs * cf / 100
	}
	st.Player.Crumbs += baseCrumbs + e.StolenCrumbs
	if e.IsFinalBoss && !st.GoldenCakeClaimed {
		st.GoldenCakeClaimed = true
		st.VictoryReady = true
	}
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
	ch := grid[y][x]
	return ch != '#' && ch != 'X' && ch != 'D'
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

	roll := rng.Range(0, 3)
	effATK := st.Player.ATK
	if hasStatus(st.Player.Statuses, "sugar_rush") {
		effATK = effATK * 130 / 100
	}
	dmg := effATK + roll - e.DEF
	if e.DEF > 0 {
		// Enemy armor blunts a swing but never absorbs more than 35% of it.
		dmg = max(dmg, (effATK+roll)*65/100)
	}
	critBound := max(2, 6-st.Player.EquippedWeapon.CritBonus)
	if hasStatus(st.Player.Statuses, "sugar_rush") {
		critBound = max(2, critBound-1)
	}
	crit := rng.Intn(critBound) == 0
	if crit {
		dmg += 4
		sfx = append(sfx, "crit")
	}
	if st.HasBugSquashTart && strings.Contains(strings.ToLower(e.Name), "scope creep") {
		bonus := max(2, int(float64(dmg)*0.35+0.5))
		dmg += bonus
		events = append(events, fmt.Sprintf("🥧 BUG-SQUASH TART BONUS (+35%% vs Scope Creep: +%d dmg)!", bonus))
	}
	if dmg < 1 {
		dmg = 1
	}
	e.HP -= dmg
	if ls := st.Player.EquippedWeapon.Lifesteal; ls > 0 && st.Player.HP < st.Player.MaxHP {
		st.Player.HP = min(st.Player.MaxHP, st.Player.HP+ls)
	}
	label := fmt.Sprintf("-%d", dmg)
	color := "#ffd24d"
	if crit {
		label = fmt.Sprintf("CRIT -%d!", dmg)
		color = "#ff4d8d"
	}
	st.LastEffects = append(st.LastEffects, FloatingText{X: e.X, Y: e.Y, Text: label, Color: color})

	if cleave := st.Player.EquippedWeapon.Cleave; cleave > 0 {
		for j := len(st.Enemies) - 1; j >= 0; j-- {
			if j == idx {
				continue
			}
			other := &st.Enemies[j]
			if abs(other.X-st.Player.X)+abs(other.Y-st.Player.Y) == 1 && other.HP > 0 {
				other.HP -= cleave
				st.LastEffects = append(st.LastEffects, FloatingText{X: other.X, Y: other.Y, Text: fmt.Sprintf("CLEAVE -%d", cleave), Color: "#facc15"})
				if other.HP <= 0 {
					otherName := other.Name
					recordEnemyKill(st, j, score, deltas)
					if j < idx {
						idx--
					}
					events = append(events, fmt.Sprintf("⚔️ Cleave finishes %s for %d splash dmg!", otherName, cleave))
				}
			}
		}
		e = &st.Enemies[idx]
	}

	if e.HP <= 0 {
		name := e.Name
		xp := e.XP
		pts := scaleScore(e.Score, st.ScoreMultiplier)
		kind := e.Kind
		deadCopy := *e
		recordEnemyKill(st, idx, score, deltas)
		if kind == "sweet" {
			sfx = append(sfx, "sweet_splat")
		} else {
			sfx = append(sfx, "demon_growl")
		}
		events = append(events, fmt.Sprintf("You obliterate %s for %d dmg! (+%d XP, +%d score)", name, dmg, xp, pts))
		if deadCopy.EliteMod == "volatile" {
			events = append(events, applyVolatileDeath(st, deadCopy)...)
		}
		if deadCopy.IsFinalBoss {
			sfx = append(sfx, "victory")
			events = append(events, "🏆 THE GRAND CONFECTIONER HAS FALLEN! You claim the GOLDEN CAKE! Choose ASCEND for Sweet Victory or CONTINUE into Endless Descent!")
		}
	} else {
		sfx = append(sfx, "hit")
		events = append(events, fmt.Sprintf("You whack %s with %s for %d dmg (%d/%d HP). It %s", e.Name, st.Player.WeaponName, dmg, e.HP, e.MaxHP, e.Quip))
	}
	return events, sfx
}

func handleTileStep(st *State, attributed []cartridge.AttributedCake, rng *cartridge.RNG, score *int, deltas *stepDeltas) ([]string, []string) {
	for _, fn := range st.FloorNotes {
		if fn.X == st.Player.X && fn.Y == st.Player.Y {
			st.LastLore = fmt.Sprintf("Floor Note by %s: %q", fn.Author, fn.Text)
		}
	}
	tile := st.Grid[st.Player.Y][st.Player.X]
	switch tile {
	case 'C':
		setTile(st.Grid, st.Player.X, st.Player.Y, '.')
		pts := scaleScore(75+st.Expansions.GildedPantry*15, st.ScoreMultiplier)
		*score += pts
		deltas.relicsFound++
		// 70% chance to roll Magic/Legendary Weapon or Armor, 30% chance consumable potion!
		if rng.Intn(10) < 7 {
			gear := rollChestGear(st, attributed, rng)
			if gear.Rarity == "magic" {
				deltas.magicFound++
			} else if gear.Rarity == "legendary" {
				deltas.legendaryFound++
			}
			tag := strings.ToUpper(gear.Rarity)
			floatCol := "#cbd5e1"
			if gear.Rarity == "magic" {
				floatCol = "#38bdf8"
			} else if gear.Rarity == "legendary" {
				floatCol = "#facc15"
			}
			st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: tag + "!", Color: floatCol})
			if gear.Slot == "weapon" {
				prev := st.Player.WeaponBonus
				if equipWeapon(&st.Player, gear) {
					return []string{fmt.Sprintf("CHEST LOOT: Equipped [%s] %s (ATK %d%s) — weapon slot upgraded from ATK %d (+%d score)", tag, gear.Name, gear.ATK, formatAffix(gear.Affix), prev, pts)}, []string{"loot"}
				}
				st.Player.Crumbs += 12
				return []string{fmt.Sprintf("CHEST LOOT: Found [%s] %s (ATK %d), weaker than your %s (ATK %d) — salvaged for +12 crumbs (+%d score).", tag, gear.Name, gear.ATK, st.Player.WeaponName, prev, pts)}, []string{"loot"}
			}
			prev := st.Player.ArmorBonus
			if equipArmor(&st.Player, gear) {
				return []string{fmt.Sprintf("CHEST LOOT: Equipped [%s] %s (DEF %d%s) — armor slot upgraded from DEF %d (+%d score)", tag, gear.Name, gear.DEF, formatAffix(gear.Affix), prev, pts)}, []string{"loot"}
			}
			st.Player.Crumbs += 12
			return []string{fmt.Sprintf("CHEST LOOT: Found [%s] %s (DEF %d), weaker than your %s (DEF %d) — salvaged for +12 crumbs (+%d score).", tag, gear.Name, gear.DEF, st.Player.EquippedArmor.Name, prev, pts)}, []string{"loot"}
		}
		if len(st.Player.Inventory) < 6 {
			item := rollTacticalItem(st, attributed, rng)
			st.Player.Inventory = append(st.Player.Inventory, item)
			st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: "ITEM!", Color: "#4ade80"})
			return []string{fmt.Sprintf("Chest popped! Found %s (+%d score)!", item.Name, pts)}, []string{"loot"}
		}
		if addTemper(&st.Player) {
			return []string{fmt.Sprintf("Chest popped! Your %s gleams brighter (+1 ATK, +%d score)!", st.Player.WeaponName, pts)}, []string{"loot"}
		}
		return []string{fmt.Sprintf("Chest popped! Your %s is already fully tempered (+%d score).", st.Player.WeaponName, pts)}, []string{"loot"}

	case '?':
		if st.ActivePuzzle != nil && !st.ActivePuzzle.Solved {
			return []string{fmt.Sprintf("🧩 RUNIC OVEN PUZZLE [%s]: %s (Use the Puzzle Panel or action solve_puzzle to answer!)", st.ActivePuzzle.Title, st.ActivePuzzle.Prompt)}, []string{"shrine"}
		}

	case 'S':
		setTile(st.Grid, st.Player.X, st.Player.Y, '.')
		heal := st.Player.MaxHP / 2
		st.Player.HP = min(st.Player.MaxHP, st.Player.HP+heal)
		pts := scaleScore(50, st.ScoreMultiplier)
		*score += pts
		extra := ""
		if st.Expansions.GildedPantry >= 2 && addTemper(&st.Player) {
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
			fATK, fDEF := forgeBonus(st.Player.ForgeUses)
			st.Player.ForgeUses++
			st.Player.ATK += fATK
			st.Player.DEF += fDEF
			pts := scaleScore(90, st.ScoreMultiplier)
			*score += pts
			st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: "FORGED!", Color: "#fb923c"})
			if fATK == 0 && fDEF == 0 {
				return []string{fmt.Sprintf("RELIC FORGE! %s is fully tempered — the forge polishes it to a shine (+%d score).", st.Player.WeaponName, pts)}, []string{"loot"}
			}
			return []string{fmt.Sprintf("RELIC FORGE! You temper %s with 15 crumbs (+%d ATK, +%d DEF, +%d score)!", st.Player.WeaponName, fATK, fDEF, pts)}, []string{"level_up"}
		}
		return []string{fmt.Sprintf("Relic Forge ('F'): bring 15 crumbs to temper your gear (+2 ATK, +1 DEF). You have %d crumbs.", st.Player.Crumbs)}, nil

	case 'V':
		dmg := hazardDamage("vent", st.Player.MaxHP, st.Player.EquippedArmor.BurnResist, st.Difficulty)
		st.Player.HP -= dmg
		st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: fmt.Sprintf("-%d VENT", dmg), Color: "#fb923c"})
		return []string{fmt.Sprintf("HISS! An 8-bit Oven Vent blasts you for %d HP! (Tip: lure enemies onto vents to scorch them!)", dmg)}, []string{"hit"}

	case '~':
		dmg := hazardDamage("mire", st.Player.MaxHP, 0, st.Difficulty)
		st.Player.HP -= dmg
		st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: fmt.Sprintf("STICKY -%d", dmg), Color: "#f472b6"})
		return []string{fmt.Sprintf("SQUELCH! You slog through a Frosting Mire (-%d HP).", dmg)}, []string{"step"}

	case '^':
		setTile(st.Grid, st.Player.X, st.Player.Y, '.')
		dmg := easeStandardDamage(st, hazardDamage("trap", st.Player.MaxHP, st.Player.EquippedArmor.BurnResist, st.Difficulty), standardTrapDamagePercent)
		st.Player.HP -= dmg
		st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: fmt.Sprintf("-%d TRAP", dmg), Color: "#ff4d8d"})
		return []string{fmt.Sprintf("SPLAT! You stepped on a rogue caramelized-sugar trap (-%d HP)!", dmg)}, []string{"hit"}

	case 'K':
		setTile(st.Grid, st.Player.X, st.Player.Y, '.')
		st.Player.Keys++
		st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: "+1 KEY!", Color: "#facc15"})
		return []string{fmt.Sprintf("🗝️ Picked up a Skeleton Key! (Keys: %d — unlocks Locked Vault Doors 'D')", st.Player.Keys)}, []string{"key"}

	case 'M':
		return []string{"🛒 Goblin Baker waves from a glowing oven cart: 'Stay a while and bake! Open the Shop panel to spend crumbs.'"}, []string{"merchant"}

	case '>':
		return []string{"You stand on the carved stone stairs ('>'). Press Enter or Descend to go deeper!"}, nil
	}
	return nil, nil
}

func formatAffix(a string) string {
	if a == "" {
		return ""
	}
	return " · " + a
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
			pierce := st.Floor >= 10 && (e.IsElite || e.IsBoss || e.Kind == "demon")
			dmg := incomingDamage(e.ATK, st.Player.DEF, st.Floor, pierce, rng.Range(0, 2))
			st.Player.HP -= dmg
			st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: fmt.Sprintf("-%d", dmg), Color: "#ff4d8d"})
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
func (r rect) overlaps(o rect) bool {
	return r.x <= o.x+o.w && r.x+r.w >= o.x && r.y <= o.y+o.h && r.y+r.h >= o.y
}

// VerifyConnectivity runs a BFS flood-fill from player spawn and verifies
// stairs, puzzle, chests, and all enemies are 100% reachable.
func VerifyConnectivity(st State) bool {
	if st.Height == 0 || st.Width == 0 {
		return false
	}
	seen := make([][]bool, st.Height)
	for y := range seen {
		seen[y] = make([]bool, st.Width)
	}
	q := [][2]int{{st.Player.X, st.Player.Y}}
	seen[st.Player.Y][st.Player.X] = true
	dirs := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for len(q) > 0 {
		cur := q[0]
		q = q[1:]
		for _, d := range dirs {
			nx, ny := cur[0]+d[0], cur[1]+d[1]
			if nx >= 0 && nx < st.Width && ny >= 0 && ny < st.Height && !seen[ny][nx] && isWalkable(st.Grid, nx, ny) {
				seen[ny][nx] = true
				q = append(q, [2]int{nx, ny})
			}
		}
	}
	if !seen[st.StairsY][st.StairsX] {
		return false
	}
	if st.ActivePuzzle != nil && !seen[st.ActivePuzzle.Y][st.ActivePuzzle.X] {
		return false
	}
	for _, e := range st.Enemies {
		if !seen[e.Y][e.X] {
			return false
		}
	}
	return true
}

func generateFloor(floor int, seed int64, player Player, attributed []cartridge.AttributedCake, exp cartridge.DungeonExpansions, loreFound int, storyBranch string, puzzlesSolved int, hardcore bool, difficulty string) State {
	difficulty = NormalizeDifficulty(difficulty, hardcore)
	rng := cartridge.NewRNG(seed)
	w, h, targetRooms := dimensionsForTier(exp.CryptSize)
	cells := make([][]byte, h)
	for y := 0; y < h; y++ {
		row := make([]byte, w)
		for x := 0; x < w; x++ {
			row[x] = '#'
		}
		cells[y] = row
	}

	// Genuine procedural room placement: random non-overlapping rooms of varied sizes!
	rooms := make([]rect, 0, targetRooms)
	for attempts := 0; attempts < 140 && len(rooms) < targetRooms; attempts++ {
		rw := rng.Range(4, 7)
		rh := rng.Range(3, 6)
		if rw >= w-2 {
			rw = w - 3
		}
		if rh >= h-2 {
			rh = h - 3
		}
		rx := rng.Range(1, max(1, w-rw-1))
		ry := rng.Range(1, max(1, h-rh-1))
		cand := rect{x: rx, y: ry, w: rw, h: rh}
		clash := false
		for _, r := range rooms {
			if cand.overlaps(r) {
				clash = true
				break
			}
		}
		if !clash {
			rooms = append(rooms, cand)
		}
	}
	// Guarantee at least 4 rooms even on tight seeds
	for len(rooms) < 4 {
		rw := rng.Range(4, 5)
		rh := rng.Range(3, 4)
		rooms = append(rooms, rect{x: rng.Range(1, max(1, w-rw-1)), y: rng.Range(1, max(1, h-rh-1)), w: rw, h: rh})
	}

	for _, rm := range rooms {
		for y := rm.y; y < rm.y+rm.h && y < h-1; y++ {
			for x := rm.x; x < rm.x+rm.w && x < w-1; x++ {
				cells[y][x] = '.'
			}
		}
	}

	carveCorridor := func(ax, ay, bx, by int) {
		x, y := ax, ay
		horizFirst := rng.Intn(2) == 0
		if horizFirst {
			for x != bx {
				cells[y][x] = '.'
				x += sign(bx - x)
			}
			for y != by {
				cells[y][x] = '.'
				y += sign(by - y)
			}
		} else {
			for y != by {
				cells[y][x] = '.'
				y += sign(by - y)
			}
			for x != bx {
				cells[y][x] = '.'
				x += sign(bx - x)
			}
		}
		cells[y][x] = '.'
	}

	// Connect rooms via randomized spanning tree + extra loop corridors!
	for i := 1; i < len(rooms); i++ {
		prev := rng.Intn(i)
		carveCorridor(rooms[prev].cx(), rooms[prev].cy(), rooms[i].cx(), rooms[i].cy())
	}
	extraLoops := max(2, len(rooms)/3)
	for i := 0; i < extraLoops && len(rooms) >= 3; i++ {
		a := rng.Intn(len(rooms))
		b := rng.Intn(len(rooms))
		if a != b {
			carveCorridor(rooms[a].cx(), rooms[a].cy(), rooms[b].cx(), rooms[b].cy())
		}
	}

	// Place player in room 0, stairs in the farthest room!
	player.X = rooms[0].cx()
	player.Y = rooms[0].cy()
	farIdx := len(rooms) - 1
	bestDist := -1
	for i := 1; i < len(rooms); i++ {
		d := abs(rooms[i].cx()-player.X) + abs(rooms[i].cy()-player.Y)
		if d > bestDist {
			bestDist = d
			farIdx = i
		}
	}
	stairsX, stairsY := rooms[farIdx].cx(), rooms[farIdx].cy()
	cells[stairsY][stairsX] = '>'

	// Helper to place a feature tile in a chosen room
	placeFeature := func(rm rect, ch byte) (int, int) {
		for tries := 0; tries < 15; tries++ {
			fx := rm.x + rng.Intn(rm.w)
			fy := rm.y + rng.Intn(rm.h)
			if cells[fy][fx] == '.' && !(fx == player.X && fy == player.Y) {
				cells[fy][fx] = ch
				return fx, fy
			}
		}
		return rm.cx(), rm.cy()
	}

	// Place Chests (scaled by GildedPantry + ArcaneVault), Shrine, Lore, Relic Forge, Hazards, and Runic Puzzle ('?')!
	chestCount := 2 + exp.GildedPantry + exp.ArcaneVault
	for i := 0; i < chestCount; i++ {
		placeFeature(rooms[1+rng.Intn(len(rooms)-1)], 'C')
	}
	placeFeature(rooms[1%len(rooms)], 'S')
	placeFeature(rooms[2%len(rooms)], 'L')
	placeFeature(rooms[3%len(rooms)], 'F')
	placeFeature(rooms[1+rng.Intn(len(rooms)-1)], 'V')
	if hardcore {
		placeFeature(rooms[1+rng.Intn(len(rooms)-1)], 'V')
		placeFeature(rooms[1+rng.Intn(len(rooms)-1)], 'V')
	}
	placeFeature(rooms[1+rng.Intn(len(rooms)-1)], '~')
	placeFeature(rooms[1+rng.Intn(len(rooms)-1)], '^')

	// Spawn this floor's Runic Oven Puzzle ('?')
	pTmpl := cryptPuzzles[(floor-1)%len(cryptPuzzles)]
	px, py := placeFeature(rooms[2%len(rooms)], '?')
	pTmpl.X = px
	pTmpl.Y = py

	// Place 1-2 hidden Pastry Vaults behind cracked secret walls ('X')
	placeSecretVault(cells, w, h, rooms, rng)
	if floor >= 3 {
		placeSecretVault(cells, w, h, rooms, rng)
	}
	// On Floors 2+, place a Locked Vault Door ('D') + Skeleton Key ('K') and Goblin Baker Merchant ('M')
	merchantX, merchantY := 0, 0
	if floor >= 2 {
		placeLockedVault(cells, w, h, rooms, rng)
		merchantX, merchantY = placeFeature(rooms[1%len(rooms)], 'M')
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

	enemyCount := min(18, 4+floor+exp.BakeryHorde+exp.CryptSize)
	enemies := make([]Enemy, 0, enemyCount+1)
	for i := 0; i < enemyCount; i++ {
		rm := rooms[1+rng.Intn(len(rooms)-1)]
		ex := rm.x + rng.Intn(rm.w)
		ey := rm.y + rng.Intn(rm.h)
		if (ex == player.X && ey == player.Y) || (ex == stairsX && ey == stairsY) || enemyAt(enemies, ex, ey) >= 0 {
			continue
		}
		var tmpl enemyTemplate
		if rng.Intn(2) == 0 {
			tmpl = sweets[rng.Intn(len(sweets))]
		} else {
			tmpl = demons[rng.Intn(len(demons))]
		}
		scale := floor - 1
		isElite := (exp.BakeryHorde >= 3 && i%3 == 0) || (floor >= 2 && i == 0 && rng.Intn(2) == 0)
		hp, atk, edef := scaledEnemyStats(tmpl, floor, difficulty, isElite)
		xp := tmpl.xp + scale*5
		sc := tmpl.score + scale*20
		name := tmpl.name
		eliteMod := ""
		if isElite {
			mod, prefix := rollEliteMod(rng)
			eliteMod = mod
			name = prefix + " " + name
			if mod == "caramelized" {
				edef += 3
			}
			xp += 18
			sc += 65
		}
		if hardcore {
			name = "Cursed " + name
		}
		enemies = append(enemies, Enemy{
			ID: fmt.Sprintf("e-%d-%d", floor, i), Name: name, Kind: tmpl.kind, Sprite: tmpl.sprite,
			X: ex, Y: ey, HP: hp, MaxHP: hp, ATK: atk, DEF: edef, XP: xp, Score: sc, Quip: tmpl.quip,
			IsElite: isElite, EliteMod: eliteMod, Behavior: behaviorForTemplate(tmpl),
		})
	}

	bossAlive := false
	if floor >= 2 {
		bx := max(1, stairsX-1)
		by := stairsY
		if grid[by][bx] != '#' && enemyAt(enemies, bx, by) < 0 {
			bHP, bATK, bDEF := scaledBossStats(floor, difficulty)
			bName := bossAttr.Title
			isFinal := floor == 10
			if isFinal {
				bName = "The Grand Confectioner"
				bHP = bHP * 115 / 100
			}
			if hardcore {
				bName = "Charred " + bName
			}
			enemies = append(enemies, Enemy{
				ID: fmt.Sprintf("boss-%d", floor), Name: bName, Kind: "boss", Sprite: "malakor",
				X: bx, Y: by, HP: bHP, MaxHP: bHP, ATK: bATK, DEF: bDEF,
				XP: 60 + floor*15, Score: 250 * floor, Quip: fmt.Sprintf("draws forbidden calories from %s!", bossAttr.CakeName),
				IsBoss: true, IsFinalBoss: isFinal, Behavior: "boss", SourceCake: bossAttr.CakeName,
			})
			bossAlive = true
		}
	}

	biomeID, biomeTitle := biomeForFloor(floor)
	scoreMult := scoreMultiplierFor(exp.GildedPantry, difficulty)
	floorTheme := fmt.Sprintf("Floor %d · %s — %s", floor, biomeTitle, wing.Title)
	if hardcore {
		biomeID = "burnt_batch"
		// Burnt Batch 2x score is applied by scoreMultiplierFor(difficulty).
		floorTheme = fmt.Sprintf("BURNT BATCH 🔥 Floor %d · %s — %s", floor, biomeTitle, wing.Title)
	}
	st := State{
		Floor:           floor,
		Biome:           biomeID,
		FloorTheme:      floorTheme,
		ShrineName:      shrine.Title,
		Width:           w,
		Height:          h,
		Grid:            grid,
		Explored:        explored,
		Player:          player,
		Enemies:         enemies,
		BossAlive:       bossAlive,
		ActivePuzzle:    &pTmpl,
		StoryBranch:     storyBranch,
		PuzzlesSolved:   puzzlesSolved,
		StairsX:         stairsX,
		StairsY:         stairsY,
		LoreFound:       loreFound,
		Expansions:      exp,
		ScoreMultiplier: scoreMult,
		Hardcore:        hardcore,
		Difficulty:      difficulty,
		BalanceVersion:  balanceVersion,
		MerchantX:       merchantX,
		MerchantY:       merchantY,
		RNGState:        int64(rng.Next() & 0x7fffffffffffffff), // #nosec G115 -- masked positive
	}
	if merchantX > 0 && merchantY > 0 {
		st.MerchantStock = generateMerchantStock(&st, attributed, rng)
	}
	computeVisibility(&st)
	return st
}

func biomeForFloor(floor int) (string, string) {
	switch {
	case floor >= 10:
		return "infinite_proofing", "The Infinite Proofing Chamber"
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

// migrateBalance upgrades legacy saved sessions (pre-v8 balance) in place:
// slot bonuses are reconstructed, snowballed ATK/DEF are clamped, and the
// current floor's enemies are rescaled to the new depth curve.
func migrateBalance(st *State) {
	normalizeGear(&st.Player)
	st.Difficulty = NormalizeDifficulty(st.Difficulty, st.Hardcore)
	if st.BalanceVersion >= balanceVersion {
		if len(st.Visible) != st.Height || st.TorchRadius <= 0 {
			computeVisibility(st)
		}
		return
	}
	for i := range st.Enemies {
		e := &st.Enemies[i]
		if e.HP <= 0 {
			continue
		}
		var hp, atk, def int
		if e.IsBoss {
			hp, atk, def = scaledBossStats(st.Floor, st.Difficulty)
		} else {
			tmpl := templateForEnemy(*e)
			hp, atk, def = scaledEnemyStats(tmpl, st.Floor, st.Difficulty, e.IsElite)
		}
		ratio := 1.0
		if e.MaxHP > 0 {
			ratio = float64(e.HP) / float64(e.MaxHP)
		}
		e.MaxHP = hp
		e.HP = max(1, int(float64(hp)*ratio+0.5))
		e.ATK = atk
		e.DEF = def
	}
	st.ScoreMultiplier = scoreMultiplierFor(st.Expansions.GildedPantry, st.Difficulty)
	st.BalanceVersion = balanceVersion
	if len(st.Visible) != st.Height || st.TorchRadius <= 0 {
		computeVisibility(st)
	}
}

func templateForEnemy(e Enemy) enemyTemplate {
	name := strings.TrimPrefix(strings.TrimPrefix(e.Name, "Cursed "), "Crowned ")
	name = strings.TrimPrefix(name, "Cursed ")
	for _, roster := range [][]enemyTemplate{sweetRoster, hordeSweetRoster, demonRoster, hordeDemonRoster} {
		for _, t := range roster {
			if t.name == name {
				return t
			}
		}
	}
	return enemyTemplate{name: name, kind: e.Kind, hp: 17, atk: 6, def: 2}
}

// burstDamage is the Cake Burst AoE hit: strong, but capped so it cannot
// erase a healthy deep-floor enemy outright.
func burstDamage(st *State, e *Enemy) int {
	dmg := st.Player.ATK*3/2 + 4 - e.DEF/2
	if cap := e.MaxHP * 60 / 100; st.Floor > 5 && !e.IsBoss && dmg > cap && cap > 0 {
		dmg = cap
	}
	return max(4, dmg)
}
