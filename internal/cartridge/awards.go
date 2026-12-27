package cartridge

import "time"

// PlayerStats tracks cumulative arcade milestones across both cartridges.
type PlayerStats struct {
	TotalKills            int `json:"total_kills"`
	SweetsSlain           int `json:"sweets_slain"`
	DemonsSlain           int `json:"demons_slain"`
	BossesSlain           int `json:"bosses_slain"`
	ScopeCreepSlain       int `json:"scope_creep_slain"`
	CakeBurstsUsed        int `json:"cake_bursts_used"`
	DeepestFloor          int `json:"deepest_floor"`
	LoreRead              int `json:"lore_read"`
	ExpansionsBought      int `json:"expansions_bought"`
	BestScore             int `json:"best_score"`
	RelicsFound           int `json:"relics_found"`
	MudSessions           int `json:"mud_sessions"`
	MudRoomsVisited       int `json:"mud_rooms_visited"`
	MudGraffiti           int `json:"mud_graffiti"`
	BuildingsClaimed      int `json:"buildings_claimed"`
	BuildingsBuilt        int `json:"buildings_built"`
	InfectionsCured       int `json:"infections_cured"`
	SurvivorsRescued      int `json:"survivors_rescued"`
	HumanitySaved         int `json:"humanity_saved"`
	MagicItemsFound       int `json:"magic_items_found"`
	LegendaryItemsFound   int `json:"legendary_items_found"`
	PuzzlesSolved         int `json:"puzzles_solved"`
	StoryBranchesUnlocked int `json:"story_branches_unlocked"`
	DailyRunsCompleted    int `json:"daily_runs_completed"`
	HardcoreDeepestFloor  int `json:"hardcore_deepest_floor"`
	HardcoreBossesSlain   int `json:"hardcore_bosses_slain"`
}

// AwardRecord stores when an award was unlocked and which cake slice attributed it.
type AwardRecord struct {
	UnlockedAtUnixMs int64  `json:"unlocked_at_unix_ms"`
	AttributedCake   string `json:"attributed_cake,omitempty"`
}

// AwardView is the API/UI representation of one trophy in the Trophy Case.
type AwardView struct {
	ID             string `json:"id"`
	Title          string `json:"title"`
	Description    string `json:"description"`
	Icon           string `json:"icon"`
	Rarity         string `json:"rarity"` // bronze | silver | gold | mythic
	Game           string `json:"game"`   // dungeon-crawler | hidden-mud | arcade
	Target         int    `json:"target"`
	Current        int    `json:"current"`
	Unlocked       bool   `json:"unlocked"`
	UnlockedAtMs   int64  `json:"unlocked_at_unix_ms,omitempty"`
	AttributedCake string `json:"attributed_cake,omitempty"`
	BonusPoints    int    `json:"bonus_points"`
}

type awardDef struct {
	id          string
	title       string
	description string
	icon        string
	rarity      string
	game        string
	target      int
	bonusPoints int
	metric      func(s PlayerStats, unlockedCount int) int
}

var awardCatalog = []awardDef{
	{
		id: "first-crumb", title: "First Crumb",
		description: "Vanquish your first evil sweet or Sweets Zombie.",
		icon:        "🧁", rarity: "bronze", game: "arcade", target: 1, bonusPoints: 50,
		metric: func(s PlayerStats, _ int) int { return s.SweetsSlain },
	},
	{
		id: "oven-exorcist", title: "Oven Exorcist",
		description: "Banish your first 8-bit Oven Demon in Sugar Crypt.",
		icon:        "🔥", rarity: "bronze", game: "dungeon-crawler", target: 1, bonusPoints: 75,
		metric: func(s PlayerStats, _ int) int { return s.DemonsSlain },
	},
	{
		id: "scope-creep-slayer", title: "Scope Creep Slayer",
		description: "Defeat a Succubus of Scope Creep without adding blockchain.",
		icon:        "⚔️", rarity: "silver", game: "dungeon-crawler", target: 1, bonusPoints: 120,
		metric: func(s PlayerStats, _ int) int { return s.ScopeCreepSlain },
	},
	{
		id: "sugar-shockwave", title: "Sugar Shockwave",
		description: "Unleash the Cake Burst AoE special ability in Sugar Crypt.",
		icon:        "💥", rarity: "bronze", game: "dungeon-crawler", target: 1, bonusPoints: 75,
		metric: func(s PlayerStats, _ int) int { return s.CakeBurstsUsed },
	},
	{
		id: "camus-reader", title: "Camus Reader",
		description: "Read 2 Lore Tablets or MUD chronicles of the Sisyphean Uprising.",
		icon:        "📜", rarity: "silver", game: "arcade", target: 2, bonusPoints: 100,
		metric: func(s PlayerStats, _ int) int { return s.LoreRead },
	},
	{
		id: "crypt-architect", title: "Crypt Architect",
		description: "Spend wallet cake slices on a permanent Sugar Crypt expansion.",
		icon:        "🏗️", rarity: "silver", game: "dungeon-crawler", target: 1, bonusPoints: 150,
		metric: func(s PlayerStats, _ int) int { return s.ExpansionsBought },
	},
	{
		id: "deep-delver", title: "Deep Delver",
		description: "Descend to Floor 3 of Sugar Crypt.",
		icon:        "🪜", rarity: "silver", game: "dungeon-crawler", target: 3, bonusPoints: 150,
		metric: func(s PlayerStats, _ int) int { return s.DeepestFloor },
	},
	{
		id: "sourdough-savior", title: "Sourdough Savior",
		description: "Reach Floor 5 and rescue The Sourdough Remnant.",
		icon:        "🍞", rarity: "mythic", game: "dungeon-crawler", target: 5, bonusPoints: 500,
		metric: func(s PlayerStats, _ int) int { return s.DeepestFloor },
	},
	{
		id: "arch-confectioner-bane", title: "Arch-Confectioner Bane",
		description: "Slay a cake-born Floor Boss.",
		icon:        "👑", rarity: "gold", game: "dungeon-crawler", target: 1, bonusPoints: 250,
		metric: func(s PlayerStats, _ int) int { return s.BossesSlain },
	},
	{
		id: "bbs-1989", title: "1989 BBS Regular",
		description: "Dial into Crumb Zero, the hidden Sweets Zombie MUD.",
		icon:        "📟", rarity: "bronze", game: "hidden-mud", target: 1, bonusPoints: 75,
		metric: func(s PlayerStats, _ int) int { return s.MudSessions },
	},
	{
		id: "safehouse-warden", title: "Safehouse Warden",
		description: "Clear and claim a town building as a fortified safehouse in Crumb Zero.",
		icon:        "🏰", rarity: "silver", game: "hidden-mud", target: 1, bonusPoints: 150,
		metric: func(s PlayerStats, _ int) int { return s.BuildingsClaimed },
	},
	{
		id: "antidote-alchemist", title: "Antidote Alchemist",
		description: "Cure a Sweets Zombie infection before turning.",
		icon:        "🧪", rarity: "silver", game: "hidden-mud", target: 1, bonusPoints: 150,
		metric: func(s PlayerStats, _ int) int { return s.InfectionsCured },
	},
	{
		id: "humanity-unbitten", title: "Humanity Unbitten",
		description: "Complete a Crumb Zero survival victory path and save humanity.",
		icon:        "🌍", rarity: "mythic", game: "hidden-mud", target: 1, bonusPoints: 500,
		metric: func(s PlayerStats, _ int) int { return s.HumanitySaved },
	},
	{
		id: "high-roller", title: "High Roller",
		description: "Score 500+ points in a single arcade run.",
		icon:        "🏆", rarity: "gold", game: "arcade", target: 500, bonusPoints: 250,
		metric: func(s PlayerStats, _ int) int { return s.BestScore },
	},
	{
		id: "magic-finder", title: "Enchanted Taste",
		description: "Loot a Magic-rarity weapon or armor piece in Sugar Crypt or Crumb Zero.",
		icon:        "✨", rarity: "silver", game: "arcade", target: 1, bonusPoints: 150,
		metric: func(s PlayerStats, _ int) int { return s.MagicItemsFound },
	},
	{
		id: "legendary-arsenal", title: "Mythic Confectioner",
		description: "Loot and equip a Legendary-rarity weapon or armor piece!",
		icon:        "👑", rarity: "mythic", game: "arcade", target: 1, bonusPoints: 350,
		metric: func(s PlayerStats, _ int) int { return s.LegendaryItemsFound },
	},
	{
		id: "grand-heart-delver", title: "Heart of the Oven",
		description: "Reach Floor 10 of Sugar Crypt and claim the Grand Confectioner's Heart.",
		icon:        "❤️‍🔥", rarity: "mythic", game: "dungeon-crawler", target: 10, bonusPoints: 500,
		metric: func(s PlayerStats, _ int) int { return s.DeepestFloor },
	},
	{
		id: "subterranean-scout", title: "Tunnel Rat",
		description: "Explore 10+ distinct buildings and subterranean levels in Crumb Zero.",
		icon:        "🚇", rarity: "gold", game: "hidden-mud", target: 10, bonusPoints: 250,
		metric: func(s PlayerStats, _ int) int { return s.MudRoomsVisited },
	},
	{
		id: "riddle-cracker", title: "Rune Cracker",
		description: "Solve your first interactive puzzle in Sugar Crypt or Crumb Zero.",
		icon:        "🧩", rarity: "silver", game: "arcade", target: 1, bonusPoints: 150,
		metric: func(s PlayerStats, _ int) int { return s.PuzzlesSolved },
	},
	{
		id: "puzzle-savant", title: "Master of Ciphers",
		description: "Solve 4 distinct interactive puzzles across both cartridges.",
		icon:        "🔮", rarity: "gold", game: "arcade", target: 4, bonusPoints: 300,
		metric: func(s PlayerStats, _ int) int { return s.PuzzlesSolved },
	},
	{
		id: "true-storyteller", title: "Keeper of the True Batch",
		description: "Unlock an alternate story branch or truth ending via puzzle-solving.",
		icon:        "📖", rarity: "mythic", game: "arcade", target: 1, bonusPoints: 400,
		metric: func(s PlayerStats, _ int) int { return s.StoryBranchesUnlocked },
	},
	{
		id: "vault-patron", title: "Arcane Patron",
		description: "Purchase 4 permanent cake-funded expansions across both games.",
		icon:        "🏛️", rarity: "gold", game: "arcade", target: 4, bonusPoints: 275,
		metric: func(s PlayerStats, _ int) int { return s.ExpansionsBought },
	},
	{
		id: "sweet-completionist", title: "Arcade Legend",
		description: "Unlock 16 or more persistent Arcade trophies.",
		icon:        "🎖️", rarity: "mythic", game: "arcade", target: 16, bonusPoints: 600,
		metric: func(_ PlayerStats, unlocked int) int { return unlocked },
	},
	{
		id: "daily-crown", title: "Daily Crown",
		description: "Complete an official ranked Daily Seeded Challenge run in Sugar Crypt or Crumb Zero.",
		icon:        "📅", rarity: "gold", game: "arcade", target: 1, bonusPoints: 250,
		metric: func(s PlayerStats, _ int) int { return s.DailyRunsCompleted },
	},
	{
		id: "iddqd-survivor", title: "IDDQD Survivor",
		description: "Reach Floor 3 in Burnt Batch Hardcore mode (unlocked via iddqd/idkfa).",
		icon:        "🔥", rarity: "mythic", game: "dungeon-crawler", target: 3, bonusPoints: 500,
		metric: func(s PlayerStats, _ int) int { return s.HardcoreDeepestFloor },
	},
	{
		id: "burnt-batch-master", title: "Master of the Burnt Batch",
		description: "Slay a Floor Boss or reach Floor 5 in Burnt Batch Hardcore permadeath mode.",
		icon:        "💀", rarity: "mythic", game: "dungeon-crawler", target: 1, bonusPoints: 750,
		metric: func(s PlayerStats, _ int) int {
			if s.HardcoreBossesSlain >= 1 || s.HardcoreDeepestFloor >= 5 {
				return 1
			}
			return 0
		},
	},
	{
		id: "completionist", title: "Grand Confectioner",
		description: "Unlock 8 or more Arcade trophies across both cartridges.",
		icon:        "🌟", rarity: "mythic", game: "arcade", target: 8, bonusPoints: 400,
		metric: func(_ PlayerStats, unlockedCount int) int { return unlockedCount },
	},
}

// BuildAwardViews computes the current Trophy Case list from persisted stats and unlock records.
func BuildAwardViews(stats PlayerStats, records map[string]AwardRecord) []AwardView {
	unlockedCount := 0
	for id := range records {
		if id != "completionist" {
			unlockedCount++
		}
	}
	out := make([]AwardView, 0, len(awardCatalog))
	for _, def := range awardCatalog {
		cur := def.metric(stats, unlockedCount)
		rec, unlocked := records[def.id]
		if cur > def.target {
			cur = def.target
		}
		out = append(out, AwardView{
			ID:             def.id,
			Title:          def.title,
			Description:    def.description,
			Icon:           def.icon,
			Rarity:         def.rarity,
			Game:           def.game,
			Target:         def.target,
			Current:        cur,
			Unlocked:       unlocked,
			UnlockedAtMs:   rec.UnlockedAtUnixMs,
			AttributedCake: rec.AttributedCake,
			BonusPoints:    def.bonusPoints,
		})
	}
	return out
}

// EvaluateAndUnlock checks all award criteria against stats, records newly unlocked
// trophies into records, and returns the slice of newly unlocked AwardViews.
func EvaluateAndUnlock(stats PlayerStats, records map[string]AwardRecord, attributedCake string) []AwardView {
	now := time.Now().UnixMilli()
	newly := []AwardView{}

	// First pass: evaluate all non-meta awards
	for _, def := range awardCatalog {
		if def.id == "completionist" {
			continue
		}
		if _, already := records[def.id]; already {
			continue
		}
		if def.metric(stats, len(records)) >= def.target {
			records[def.id] = AwardRecord{
				UnlockedAtUnixMs: now,
				AttributedCake:   attributedCake,
			}
			newly = append(newly, AwardView{
				ID:             def.id,
				Title:          def.title,
				Description:    def.description,
				Icon:           def.icon,
				Rarity:         def.rarity,
				Game:           def.game,
				Target:         def.target,
				Current:        def.target,
				Unlocked:       true,
				UnlockedAtMs:   now,
				AttributedCake: attributedCake,
				BonusPoints:    def.bonusPoints,
			})
		}
	}

	// Second pass: evaluate completionist meta-award
	for _, def := range awardCatalog {
		if def.id != "completionist" {
			continue
		}
		if _, already := records[def.id]; already {
			continue
		}
		if len(records) >= def.target {
			records[def.id] = AwardRecord{
				UnlockedAtUnixMs: now,
				AttributedCake:   attributedCake,
			}
			newly = append(newly, AwardView{
				ID:             def.id,
				Title:          def.title,
				Description:    def.description,
				Icon:           def.icon,
				Rarity:         def.rarity,
				Game:           def.game,
				Target:         def.target,
				Current:        def.target,
				Unlocked:       true,
				UnlockedAtMs:   now,
				AttributedCake: attributedCake,
				BonusPoints:    def.bonusPoints,
			})
		}
	}
	return newly
}
