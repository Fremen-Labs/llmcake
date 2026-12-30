// Package cartridge implements the extensible Cartridge Arcade engine for llmcake.
// New game genres (e.g., 8-bit shooter, side-scroller) implement the Cartridge
// interface in their own package and register with Registry without modifying
// the HTTP router, unlock ledger, or cake-slice attribution engine.
package cartridge

import (
	"crypto/rand"
	"encoding/binary"
	"time"

	"context"
	"encoding/json"
	"errors"

	"llmcake/internal/catalog"
	"llmcake/internal/ledger"
)

// Sentinel errors returned by the cartridge engine and store.
var (
	ErrUnknownCartridge = errors.New("cartridge: unknown")
	ErrLocked           = errors.New("cartridge: locked")
	ErrInsufficient     = errors.New("cartridge: insufficient slices")
	ErrUnknownSession   = errors.New("cartridge: unknown session")
	ErrSessionEnded     = errors.New("cartridge: session ended")
	ErrInvalidAction    = errors.New("cartridge: invalid action")
	ErrMaxTier          = errors.New("cartridge: max tier reached")
	ErrUnknownUpgrade   = errors.New("cartridge: unknown upgrade")
)

// CartridgeMeta describes a playable cartridge in the arcade catalog.
type CartridgeMeta struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	Subtitle      string `json:"subtitle"`
	Genre         string `json:"genre"`
	UnlockSlices  int    `json:"unlock_slices"`
	Hidden        bool   `json:"hidden"`
	DiscoveryHint string `json:"discovery_hint,omitempty"`
	BotPlayable   bool   `json:"bot_playable"`
	HumanPlayable bool   `json:"human_playable"`
	MusicTrack    string `json:"music_track"`
	Version       string `json:"version"`
}

// AvatarSpec is the versioned 8-bit avatar contract shared across all cartridges.
// External avatar editors and dress-up systems supply an AvatarSpec directly on
// session creation or via an AvatarProvider implementation.
type AvatarSpec struct {
	Version   int               `json:"version"`
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Title     string            `json:"title"`
	Palette   map[string]string `json:"palette"`
	Grid      []string          `json:"grid"`
	Headgear  string            `json:"headgear,omitempty"`
	Accessory string            `json:"accessory,omitempty"`
}

// AttributedCake ties an in-game room, relic, boss, shrine, or consumable back
// to a specific slice of cake earned by the player in the llmcake ledger.
type AttributedCake struct {
	SliceID     string `json:"slice_id"`
	Seq         uint64 `json:"seq"`
	CakeID      string `json:"cake_id"`
	CakeName    string `json:"cake_name"`
	Origin      string `json:"origin"`
	Region      string `json:"region,omitempty"`
	Role        string `json:"role"`
	Title       string `json:"title"`
	Description string `json:"description"`
	AccentColor string `json:"accent_color,omitempty"`
}

// StartOptions supplies player context and earned cake history to Cartridge.Start.
type StartOptions struct {
	SessionID        string
	PlayerName       string
	Avatar           AvatarSpec
	SeedOverride     int64
	HasSeed          bool
	Claims           []ledger.Record
	Catalog          *catalog.Catalog
	NowUnixMs        int64
	Expansions       DungeonExpansions
	MUDExpansions    MUDExpansions
	BotID            string
	HasReleaseCake   bool
	HasBugSquashTart bool
	IsDaily          bool
	DailyRanked      bool
	DailyDate        string
	Hardcore         bool
	Difficulty       string
	Practice         bool
}

// SessionState is the persisted state of one cartridge run.
type SessionState struct {
	ID              string           `json:"id"`
	CartridgeID     string           `json:"cartridge_id"`
	Status          string           `json:"status"`
	Turn            int              `json:"turn"`
	Score           int              `json:"score"`
	PlayerName      string           `json:"player_name"`
	BotID           string           `json:"bot_id,omitempty"`
	Seed            int64            `json:"seed"`
	SeedCode        string           `json:"seed_code"`
	IsDaily         bool             `json:"is_daily,omitempty"`
	DailyRanked     bool             `json:"daily_ranked,omitempty"`
	DailyDate       string           `json:"daily_date,omitempty"`
	Hardcore        bool             `json:"hardcore,omitempty"`
	Practice        bool             `json:"practice,omitempty"`
	Avatar          AvatarSpec       `json:"avatar"`
	AvatarASCII     []string         `json:"avatar_ascii,omitempty"`
	AttributedCakes []AttributedCake `json:"attributed_cakes"`
	State           json.RawMessage  `json:"state"`
	Log             []string         `json:"log"`
	CreatedUnixMs   int64            `json:"created_unix_ms"`
	UpdatedUnixMs   int64            `json:"updated_unix_ms"`
}

// ActionRequest is the unified human and bot turn/command envelope.
type ActionRequest struct {
	Type    string `json:"type,omitempty"`
	Dir     string `json:"dir,omitempty"`
	Command string `json:"command,omitempty"`
	Item    string `json:"item,omitempty"`
	Target  string `json:"target,omitempty"`
	Answer  string `json:"answer,omitempty"`
}

// ActionResponse is returned after executing one turn or command.
type ActionResponse struct {
	Session             SessionState `json:"session"`
	Events              []string     `json:"events"`
	SFX                 []string     `json:"sfx,omitempty"`
	MusicTrack          string       `json:"music_track,omitempty"`
	Notice              string       `json:"notice,omitempty"`
	NewlyUnlockedAwards []AwardView  `json:"newly_unlocked_awards,omitempty"`
	PuzzleCakeGranted   bool         `json:"puzzle_cake_granted,omitempty"`
	PuzzleCakeName      string       `json:"puzzle_cake_name,omitempty"`
}

// LeaderboardEntry records a high score for a cartridge run.
type LeaderboardEntry struct {
	ID             string `json:"id"`
	CartridgeID    string `json:"cartridge_id"`
	PlayerName     string `json:"player_name"`
	BotID          string `json:"bot_id,omitempty"`
	AvatarID       string `json:"avatar_id"`
	AvatarName     string `json:"avatar_name"`
	Score          int    `json:"score"`
	Turns          int    `json:"turns"`
	SignatureCake  string `json:"signature_cake"`
	AchievedUnixMs int64  `json:"achieved_unix_ms"`
}

// Cartridge is the core interface every playable game implements.
type Cartridge interface {
	Meta() CartridgeMeta
	Start(ctx context.Context, opts StartOptions) (SessionState, error)
	Step(ctx context.Context, sess SessionState, act ActionRequest) (ActionResponse, error)
}

// RNG is a deterministic SplitMix64 generator for seeded procedural generation.
// It is not used for cryptography.
type RNG struct {
	state uint64
}

// CryptoSeed returns a cryptographically random positive int64 run seed.
func CryptoSeed() int64 {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err == nil {
		v := int64(binary.LittleEndian.Uint64(buf[:]) & 0x7fffffffffffffff) // #nosec G115 -- masked positive
		if v > 0 {
			return v
		}
	}
	return time.Now().UnixNano()
}

// NewRNG initializes a deterministic generator from seed.
func NewRNG(seed int64) *RNG {
	s := uint64(seed) // #nosec G115 -- deterministic game seed conversion
	if s == 0 {
		s = 0x9e3779b97f4a7c15
	}
	return &RNG{state: s}
}

// Next returns the next pseudo-random uint64.
func (r *RNG) Next() uint64 {
	r.state += 0x9e3779b97f4a7c15
	z := r.state
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

// Intn returns a pseudo-random int in [0, n).
func (r *RNG) Intn(n int) int {
	if n <= 1 {
		return 0
	}
	return int(r.Next() % uint64(n)) // #nosec G115 -- bounded by positive n
}

// Range returns a pseudo-random int in [minVal, maxVal].
func (r *RNG) Range(minVal, maxVal int) int {
	if maxVal <= minVal {
		return minVal
	}
	return minVal + r.Intn(maxVal-minVal+1)
}

// DungeonExpansions tracks permanent cake-funded upgrades to Sugar Crypt.
type DungeonExpansions struct {
	CryptSize    int `json:"crypt_size"`
	BakeryHorde  int `json:"bakery_horde"`
	GildedPantry int `json:"gilded_pantry"`
	ArcaneVault  int `json:"arcane_vault"`
}

// TotalTiers returns the sum of all purchased expansion tiers.
func (e DungeonExpansions) TotalTiers() int {
	return e.CryptSize + e.BakeryHorde + e.GildedPantry + e.ArcaneVault
}

// ExpansionTrackInfo describes one upgrade track for the Arcade UI & API.
type ExpansionTrackInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Tier        int    `json:"tier"`
	MaxTier     int    `json:"max_tier"`
	NextCost    int    `json:"next_cost"`
	Effect      string `json:"effect"`
}

// ExpansionTierCost returns the slice cost for upgrading from currentTier -> currentTier+1.
// Tuned progression curve: 0->1 costs 3 slices, 1->2 costs 6 slices, 2->3 costs 10 slices
// (19 slices per maxed track, 57 per game) so expansions are genuinely earned.
func ExpansionTierCost(currentTier int) (int, bool) {
	switch currentTier {
	case 0:
		return 3, true
	case 1:
		return 6, true
	case 2:
		return 10, true
	default:
		return 0, false
	}
}

// MUDExpansions tracks permanent cake-funded upgrades to Crumb Zero MUD.
type MUDExpansions struct {
	OuterDistricts     int `json:"outer_districts"`
	FortressBlueprints int `json:"fortress_blueprints"`
	SurvivorNetwork    int `json:"survivor_network"`
	UndergroundTunnels int `json:"underground_tunnels"`
}

// TotalTiers returns the sum of all purchased Crumb Zero expansion tiers.
func (e MUDExpansions) TotalTiers() int {
	return e.OuterDistricts + e.FortressBlueprints + e.SurvivorNetwork + e.UndergroundTunnels
}

// DescribeMUDExpansions builds the API/UI catalog of the 3 Crumb Zero expansion tracks.
func DescribeMUDExpansions(e MUDExpansions) []ExpansionTrackInfo {
	oCost, _ := ExpansionTierCost(e.OuterDistricts)
	fCost, _ := ExpansionTierCost(e.FortressBlueprints)
	sCost, _ := ExpansionTierCost(e.SurvivorNetwork)
	uCost, _ := ExpansionTierCost(e.UndergroundTunnels)
	return []ExpansionTrackInfo{
		{
			ID:          "outer_districts",
			Name:        "Outer Districts",
			Description: "Unlock new high-risk town buildings on the live ASCII map with rare gear and mini-bosses.",
			Tier:        e.OuterDistricts,
			MaxTier:     3,
			NextCost:    oCost,
			Effect:      []string{"8 Core Buildings", "+Harbor Flour Mill", "+Old Firehouse", "+Abandoned 1989 Arcade"}[min(3, max(0, e.OuterDistricts))],
		},
		{
			ID:          "fortress_blueprints",
			Name:        "Fortress Blueprints",
			Description: "Raise safehouse defense caps and unlock advanced structures (solar-gen, triage-ward, rail-mortar).",
			Tier:        e.FortressBlueprints,
			MaxTier:     3,
			NextCost:    fCost,
			Effect:      []string{"Standard Defenses", "+20 Cap · Solar Gen", "+40 Cap · Triage Ward", "+60 Cap · Rail Mortar"}[min(3, max(0, e.FortressBlueprints))],
		},
		{
			ID:          "survivor_network",
			Name:        "Survivor Network",
			Description: "Unlock roaming supply couriers ('supply'), richer NPC rescue/trade payoffs, and high-value sieges.",
			Tier:        e.SurvivorNetwork,
			MaxTier:     3,
			NextCost:    sCost,
			Effect:      []string{"Solo Scavenger", "Supply Drops · +1 Trade", "Allied Scouts · +2 Trade", "Coalition Command · 2× Siege"}[min(3, max(0, e.SurvivorNetwork))],
		},
		{
			ID:          "underground_tunnels",
			Name:        "Subterranean Vaults",
			Description: "Unlock multi-level underground & skyline zones (Metro Boilerworks, Bio-Vault, Penthouse Lab) with Legendary caches.",
			Tier:        e.UndergroundTunnels,
			MaxTier:     3,
			NextCost:    uCost,
			Effect:      []string{"Street Level Only", "+Metro Boilerworks", "+Bio-Containment Vault", "+Skyline Penthouse Lab"}[min(3, max(0, e.UndergroundTunnels))],
		},
	}
}

// DescribeExpansions builds the API/UI catalog of the 3 dungeon expansion tracks.
func DescribeExpansions(e DungeonExpansions) []ExpansionTrackInfo {
	cCost, _ := ExpansionTierCost(e.CryptSize)
	hCost, _ := ExpansionTierCost(e.BakeryHorde)
	gCost, _ := ExpansionTierCost(e.GildedPantry)
	aCost, _ := ExpansionTierCost(e.ArcaneVault)
	return []ExpansionTrackInfo{
		{
			ID:          "crypt_size",
			Name:        "Expand Crypts",
			Description: "Carve larger procedural dungeons with extra chambers, alcoves, and corridors.",
			Tier:        e.CryptSize,
			MaxTier:     3,
			NextCost:    cCost,
			Effect:      []string{"21×15 · 5–6 rooms", "27×19 · 7–8 rooms", "35×23 · 9–11 rooms", "43×27 · 12–14 rooms"}[min(3, max(0, e.CryptSize))],
		},
		{
			ID:          "bakery_horde",
			Name:        "Unleash the Bakery Horde",
			Description: "Unlock existential pastries, microtransaction demons, and elite crowned baddies for higher XP & score.",
			Tier:        e.BakeryHorde,
			MaxTier:     3,
			NextCost:    hCost,
			Effect:      []string{"Classic roster", "+Existential Sweets", "+Microtransaction Demons", "+Elite Crowned Horde"}[min(3, max(0, e.BakeryHorde))],
		},
		{
			ID:          "gilded_pantry",
			Name:        "Gilded Pantry",
			Description: "Add extra treasure chests, blessed Cake Shrines, rare relics, and a score multiplier.",
			Tier:        e.GildedPantry,
			MaxTier:     3,
			NextCost:    gCost,
			Effect:      []string{"1.0× score · 2 chests", "1.2× score · +Shrine & Chest", "1.4× score · +ATK Blessing", "1.6× score · Royal Pantry"}[min(3, max(0, e.GildedPantry))],
		},
		{
			ID:          "arcane_vault",
			Name:        "Arcane Vaults & Mythic Relics",
			Description: "Supercharge chests with Magic & Legendary weapons/armor and unlock deeper Runic Puzzle Chambers.",
			Tier:        e.ArcaneVault,
			MaxTier:     3,
			NextCost:    aCost,
			Effect:      []string{"Standard Loot Odds", "+Magic Gear & Runes", "+High Legendary Odds", "Mythic Vault · Guaranteed Magic+"}[min(3, max(0, e.ArcaneVault))],
		},
	}
}

// FloorNote is a Dark Souls-style persistent message left on a Sugar Crypt floor tile.
type FloorNote struct {
	ID       string `json:"id"`
	Floor    int    `json:"floor"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
	Author   string `json:"author"`
	BotID    string `json:"bot_id,omitempty"`
	Text     string `json:"text"`
	AtUnixMs int64  `json:"at_unix_ms"`
}
