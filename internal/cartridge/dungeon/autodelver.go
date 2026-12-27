package dungeon

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"llmcake/internal/cartridge"
)

// AutoDelveOptions configures a server-side deterministic Bot Auto-Delve run.
type AutoDelveOptions struct {
	Start       cartridge.StartOptions
	MaxTurns    int
	RecordStats bool
}

// SpectatorEnemy is a lightweight enemy snapshot for Spectator TV playback.
type SpectatorEnemy struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Sprite  string `json:"sprite"`
	X       int    `json:"x"`
	Y       int    `json:"y"`
	HP      int    `json:"hp"`
	MaxHP   int    `json:"max_hp"`
	IsBoss  bool   `json:"is_boss,omitempty"`
	IsElite bool   `json:"is_elite,omitempty"`
}

// SpectatorFrame captures one turn of the Auto-Delve replay.
// Grid is populated on frame 0 and whenever the dungeon tiles change.
type SpectatorFrame struct {
	Turn          int              `json:"turn"`
	Floor         int              `json:"floor"`
	Biome         string           `json:"biome"`
	Width         int              `json:"width"`
	Height        int              `json:"height"`
	Grid          []string         `json:"grid,omitempty"`
	PlayerX       int              `json:"player_x"`
	PlayerY       int              `json:"player_y"`
	HP            int              `json:"hp"`
	MaxHP         int              `json:"max_hp"`
	ATK           int              `json:"atk"`
	DEF           int              `json:"def"`
	Level         int              `json:"level"`
	Score         int              `json:"score"`
	Kills         int              `json:"kills"`
	Crumbs        int              `json:"crumbs"`
	BurstCooldown int              `json:"burst_cooldown"`
	BurstFX       bool             `json:"burst_fx,omitempty"`
	WeaponName    string           `json:"weapon_name,omitempty"`
	WeaponRarity  string           `json:"weapon_rarity,omitempty"`
	ArmorName     string           `json:"armor_name,omitempty"`
	ArmorRarity   string           `json:"armor_rarity,omitempty"`
	Enemies       []SpectatorEnemy `json:"enemies"`
	Effects       []FloatingText   `json:"effects,omitempty"`
	Action        string           `json:"action"`
	Commentary    string           `json:"commentary"`
}

// AutoDelveSummary summarizes the completed Bot Auto-Delve spectator run.
type AutoDelveSummary struct {
	TurnsPlayed         int                   `json:"turns_played"`
	FloorsReached       int                   `json:"floors_reached"`
	FinalScore          int                   `json:"final_score"`
	Kills               int                   `json:"kills"`
	ChestsOpened        int                   `json:"chests_opened"`
	ForgesUsed          int                   `json:"forges_used"`
	BurstsUsed          int                   `json:"bursts_used"`
	HealsUsed           int                   `json:"heals_used"`
	Outcome             string                `json:"outcome"`
	FinalWeapon         string                `json:"final_weapon"`
	FinalWeaponRarity   string                `json:"final_weapon_rarity"`
	FinalArmor          string                `json:"final_armor"`
	FinalArmorRarity    string                `json:"final_armor_rarity"`
	Headline            string                `json:"headline"`
	NewlyUnlockedAwards []cartridge.AwardView `json:"newly_unlocked_awards,omitempty"`
}

// AutoDelveReplay is the full Spectator TV payload returned by the auto-delve endpoint.
type AutoDelveReplay struct {
	CartridgeID string               `json:"cartridge_id"`
	BotID       string               `json:"bot_id"`
	PlayerName  string               `json:"player_name"`
	Avatar      cartridge.AvatarSpec `json:"avatar"`
	Seed        int64                `json:"seed"`
	SeedCode    string               `json:"seed_code"`
	IsDaily     bool                 `json:"is_daily"`
	DailyRanked bool                 `json:"daily_ranked"`
	Hardcore    bool                 `json:"hardcore,omitempty"`
	Difficulty  string               `json:"difficulty,omitempty"`
	Frames      []SpectatorFrame     `json:"frames"`
	Summary     AutoDelveSummary     `json:"summary"`
}

type point struct {
	x int
	y int
}

// RunAutoDelve executes a deterministic AI bot run through Sugar Crypt and returns
// a compact frame-by-frame Spectator Replay with 8-bit play-by-play commentary.
func (c *Cartridge) RunAutoDelve(ctx context.Context, opts AutoDelveOptions) (AutoDelveReplay, error) {
	maxTurns := opts.MaxTurns
	if maxTurns <= 0 {
		maxTurns = 96
	}
	if maxTurns < 10 {
		maxTurns = 10
	}
	if maxTurns > 140 {
		maxTurns = 140
	}

	runner := c
	if !opts.RecordStats {
		runner = New()
	}

	sess, err := runner.Start(ctx, opts.Start)
	if err != nil {
		return AutoDelveReplay{}, err
	}

	var st State
	if err := json.Unmarshal(sess.State, &st); err != nil {
		return AutoDelveReplay{}, fmt.Errorf("dungeon: auto-delve decode start: %w", err)
	}

	botName := sess.PlayerName
	if botName == "" {
		botName = sess.Avatar.Name
	}
	if botName == "" {
		botName = "Bimble"
	}

	introComment := fmt.Sprintf("📺 LIVE FROM SUGAR CRYPT: %s drops into Floor 1 (%s) wielding %s!", botName, st.Biome, st.Player.EquippedWeapon.Name)
	if st.Hardcore {
		introComment = fmt.Sprintf("🔥 BURNT BATCH HARDCORE LIVE: %s dares enter the infernal oven with permadeath ON!", botName)
	}

	frames := make([]SpectatorFrame, 0, maxTurns+1)
	frames = append(frames, buildSpectatorFrame(0, st, sess.Score, "start", introComment, true))
	prevGrid := cloneGrid(st.Grid)

	var (
		chestsOpened int
		forgesUsed   int
		burstsUsed   int
		healsUsed    int
		floorTurns   int
		recentPos    []point
		allAwards    []cartridge.AwardView
		awardSeen    = map[string]struct{}{}
	)

	for turn := 1; turn <= maxTurns && sess.Status == "active"; turn++ {
		act := chooseAutoDelveAction(st, floorTurns, recentPos)
		recentPos = append(recentPos, point{x: st.Player.X, y: st.Player.Y})
		if len(recentPos) > 4 {
			recentPos = recentPos[len(recentPos)-4:]
		}

		prevFloor := st.Floor
		prevChests := countTile(st.Grid, 'C')
		prevForges := countTile(st.Grid, 'F')

		resp, stepErr := runner.Step(ctx, sess, act)
		if stepErr != nil {
			break
		}
		sess = resp.Session
		if err := json.Unmarshal(sess.State, &st); err != nil {
			break
		}

		for _, aw := range resp.NewlyUnlockedAwards {
			if _, ok := awardSeen[aw.ID]; !ok {
				awardSeen[aw.ID] = struct{}{}
				allAwards = append(allAwards, aw)
			}
		}

		if st.Floor != prevFloor {
			floorTurns = 0
			recentPos = nil
		} else {
			floorTurns++
			if countTile(st.Grid, 'C') < prevChests {
				chestsOpened++
			}
			if countTile(st.Grid, 'F') < prevForges {
				forgesUsed++
			}
		}
		if act.Type == "cake_burst" {
			burstsUsed++
		}
		if act.Type == "use_item" {
			healsUsed++
		}

		gridChanged := !gridsEqual(prevGrid, st.Grid)
		if gridChanged {
			prevGrid = cloneGrid(st.Grid)
		}

		actionLabel := act.Type
		if act.Dir != "" {
			actionLabel = act.Type + ":" + act.Dir
		}
		commentary := buildPlayByPlay(botName, turn, act, st, resp.Events, st.Floor != prevFloor)
		frames = append(frames, buildSpectatorFrame(turn, st, sess.Score, actionLabel, commentary, gridChanged))
	}

	outcome := "survived"
	if sess.Status != "active" || st.Player.HP <= 0 {
		outcome = "defeated"
	} else if st.Floor >= 3 {
		outcome = "floor_cleared"
	}

	headline := fmt.Sprintf("%s delved to Floor %d with %d pts (%d kills, %d chests)!", botName, st.Floor, sess.Score, st.Player.Kills, chestsOpened)
	if outcome == "defeated" && st.Hardcore {
		headline = fmt.Sprintf("🔥 BURNT TO A CRISP! %s fell on Floor %d with %d pts in Burnt Batch Hardcore!", botName, st.Floor, sess.Score)
	} else if outcome == "defeated" {
		headline = fmt.Sprintf("💀 %s crumbled on Floor %d after %d kills and %d pts — valiant 8-bit effort!", botName, st.Floor, st.Player.Kills, sess.Score)
	} else if st.Floor >= 3 {
		headline = fmt.Sprintf("🏆 %s tore through %d floors of sentient sweets for %d pts!", botName, st.Floor, sess.Score)
	}

	botID := sess.BotID
	if botID == "" {
		botID = "default"
	}

	return AutoDelveReplay{
		CartridgeID: CartridgeID,
		BotID:       botID,
		PlayerName:  botName,
		Avatar:      sess.Avatar,
		Seed:        sess.Seed,
		SeedCode:    sess.SeedCode,
		IsDaily:     sess.IsDaily,
		DailyRanked: sess.DailyRanked,
		Hardcore:    st.Hardcore,
		Difficulty:  NormalizeDifficulty(st.Difficulty, st.Hardcore),
		Frames:      frames,
		Summary: AutoDelveSummary{
			TurnsPlayed:         len(frames) - 1,
			FloorsReached:       st.Floor,
			FinalScore:          sess.Score,
			Kills:               st.Player.Kills,
			ChestsOpened:        chestsOpened,
			ForgesUsed:          forgesUsed,
			BurstsUsed:          burstsUsed,
			HealsUsed:           healsUsed,
			Outcome:             outcome,
			FinalWeapon:         st.Player.EquippedWeapon.Name,
			FinalWeaponRarity:   st.Player.EquippedWeapon.Rarity,
			FinalArmor:          st.Player.EquippedArmor.Name,
			FinalArmorRarity:    st.Player.EquippedArmor.Rarity,
			Headline:            headline,
			NewlyUnlockedAwards: allAwards,
		},
	}, nil
}

func buildSpectatorFrame(turn int, st State, score int, action, commentary string, includeGrid bool) SpectatorFrame {
	enemies := make([]SpectatorEnemy, 0, len(st.Enemies))
	for _, e := range st.Enemies {
		if e.HP <= 0 {
			continue
		}
		enemies = append(enemies, SpectatorEnemy{
			ID:      e.ID,
			Name:    e.Name,
			Sprite:  e.Sprite,
			X:       e.X,
			Y:       e.Y,
			HP:      e.HP,
			MaxHP:   e.MaxHP,
			IsBoss:  e.IsBoss,
			IsElite: e.IsElite,
		})
	}
	var gridCopy []string
	if includeGrid {
		gridCopy = cloneGrid(st.Grid)
	}
	effects := make([]FloatingText, len(st.LastEffects))
	copy(effects, st.LastEffects)

	return SpectatorFrame{
		Turn:          turn,
		Floor:         st.Floor,
		Biome:         st.Biome,
		Width:         st.Width,
		Height:        st.Height,
		Grid:          gridCopy,
		PlayerX:       st.Player.X,
		PlayerY:       st.Player.Y,
		HP:            st.Player.HP,
		MaxHP:         st.Player.MaxHP,
		ATK:           st.Player.ATK,
		DEF:           st.Player.DEF,
		Level:         st.Player.Level,
		Score:         score,
		Kills:         st.Player.Kills,
		Crumbs:        st.Player.Crumbs,
		BurstCooldown: st.Player.BurstCooldown,
		BurstFX:       st.BurstFX,
		WeaponName:    st.Player.EquippedWeapon.Name,
		WeaponRarity:  st.Player.EquippedWeapon.Rarity,
		ArmorName:     st.Player.EquippedArmor.Name,
		ArmorRarity:   st.Player.EquippedArmor.Rarity,
		Enemies:       enemies,
		Effects:       effects,
		Action:        action,
		Commentary:    commentary,
	}
}

func chooseAutoDelveAction(st State, floorTurns int, recentPos []point) cartridge.ActionRequest {
	p := st.Player

	// 1. Emergency heal when HP <= 42% and tonic is available.
	if p.HP*100 <= p.MaxHP*42 && len(p.Inventory) > 0 {
		return cartridge.ActionRequest{Type: "use_item"}
	}

	// 2. Count nearby enemies for Cake Burst AoE decision.
	nearby2 := 0
	adjBossOrElite := false
	for _, e := range st.Enemies {
		if e.HP <= 0 {
			continue
		}
		d := abs(e.X-p.X) + abs(e.Y-p.Y)
		if d <= 2 {
			nearby2++
		}
		if d == 1 && (e.IsBoss || e.IsElite) {
			adjBossOrElite = true
		}
	}
	if p.BurstCooldown == 0 && (nearby2 >= 2 || adjBossOrElite) {
		return cartridge.ActionRequest{Type: "cake_burst"}
	}

	// 3. Descend if standing on stairs and ready.
	if p.X == st.StairsX && p.Y == st.StairsY {
		if !st.BossAlive || countTile(st.Grid, 'C') == 0 || floorTurns >= 18 {
			return cartridge.ActionRequest{Type: "descend"}
		}
	}

	// 4. Melee attack any adjacent enemy.
	if adjacentEnemy(st.Enemies, p.X, p.Y) >= 0 {
		return cartridge.ActionRequest{Type: "attack"}
	}

	// 5. BFS toward prioritized objectives (avoiding Oven Vents & Frosting Mires when possible).
	if p.HP*100 <= p.MaxHP*72 {
		if dir, ok := bfsTowardTile(st, 'S', true); ok {
			return cartridge.ActionRequest{Type: "move", Dir: dir}
		}
	}
	if dir, ok := bfsTowardTile(st, 'C', true); ok {
		return cartridge.ActionRequest{Type: "move", Dir: dir}
	}
	if p.Crumbs >= 15 {
		if dir, ok := bfsTowardTile(st, 'F', true); ok {
			return cartridge.ActionRequest{Type: "move", Dir: dir}
		}
	}
	if floorTurns < 28 {
		if dir, ok := bfsTowardNearestEnemy(st, 10, true); ok {
			return cartridge.ActionRequest{Type: "move", Dir: dir}
		}
	}
	if dir, ok := bfsTowardPoint(st, st.StairsX, st.StairsY, true); ok {
		return cartridge.ActionRequest{Type: "move", Dir: dir}
	}
	if dir, ok := bfsTowardPoint(st, st.StairsX, st.StairsY, false); ok {
		return cartridge.ActionRequest{Type: "move", Dir: dir}
	}

	dirs := []struct {
		name   string
		dx, dy int
	}{{"n", 0, -1}, {"e", 1, 0}, {"s", 0, 1}, {"w", -1, 0}}
	for _, d := range dirs {
		nx, ny := p.X+d.dx, p.Y+d.dy
		if isWalkable(st.Grid, nx, ny) && !isRecent(recentPos, nx, ny) {
			return cartridge.ActionRequest{Type: "move", Dir: d.name}
		}
	}
	return cartridge.ActionRequest{Type: "wait"}
}

func isHazard(ch byte) bool {
	return ch == 'V' || ch == '~' || ch == '^'
}

func bfsTowardTile(st State, target byte, avoidHazards bool) (string, bool) {
	return bfsFirstStep(st, avoidHazards, func(x, y int) bool {
		return st.Grid[y][x] == target
	})
}

func bfsTowardPoint(st State, tx, ty int, avoidHazards bool) (string, bool) {
	return bfsFirstStep(st, avoidHazards, func(x, y int) bool {
		return x == tx && y == ty
	})
}

func bfsTowardNearestEnemy(st State, maxDist int, avoidHazards bool) (string, bool) {
	bestIdx := -1
	bestD := maxDist + 1
	for i, e := range st.Enemies {
		if e.HP <= 0 {
			continue
		}
		d := abs(e.X-st.Player.X) + abs(e.Y-st.Player.Y)
		if d < bestD {
			bestD = d
			bestIdx = i
		}
	}
	if bestIdx < 0 {
		return "", false
	}
	tx, ty := st.Enemies[bestIdx].X, st.Enemies[bestIdx].Y
	return bfsFirstStep(st, avoidHazards, func(x, y int) bool {
		return abs(x-tx)+abs(y-ty) <= 1
	})
}

func bfsFirstStep(st State, avoidHazards bool, goal func(x, y int) bool) (string, bool) {
	sx, sy := st.Player.X, st.Player.Y
	type node struct {
		x, y     int
		firstDir string
	}
	visited := make([]bool, st.Width*st.Height)
	visited[sy*st.Width+sx] = true
	queue := make([]node, 0, 64)
	dirs := []struct {
		name   string
		dx, dy int
	}{{"n", 0, -1}, {"e", 1, 0}, {"s", 0, 1}, {"w", -1, 0}}

	for _, d := range dirs {
		nx, ny := sx+d.dx, sy+d.dy
		if !isWalkable(st.Grid, nx, ny) {
			continue
		}
		if avoidHazards && isHazard(st.Grid[ny][nx]) && !goal(nx, ny) {
			continue
		}
		if goal(nx, ny) {
			return d.name, true
		}
		visited[ny*st.Width+nx] = true
		queue = append(queue, node{x: nx, y: ny, firstDir: d.name})
	}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, d := range dirs {
			nx, ny := cur.x+d.dx, cur.y+d.dy
			if !isWalkable(st.Grid, nx, ny) {
				continue
			}
			idx := ny*st.Width + nx
			if visited[idx] {
				continue
			}
			if avoidHazards && isHazard(st.Grid[ny][nx]) && !goal(nx, ny) {
				continue
			}
			if goal(nx, ny) {
				return cur.firstDir, true
			}
			visited[idx] = true
			queue = append(queue, node{x: nx, y: ny, firstDir: cur.firstDir})
		}
	}
	return "", false
}

func isRecent(recent []point, x, y int) bool {
	for _, pt := range recent {
		if pt.x == x && pt.y == y {
			return true
		}
	}
	return false
}

func countTile(grid []string, ch byte) int {
	n := 0
	for _, row := range grid {
		for i := 0; i < len(row); i++ {
			if row[i] == ch {
				n++
			}
		}
	}
	return n
}

func cloneGrid(grid []string) []string {
	out := make([]string, len(grid))
	copy(out, grid)
	return out
}

func gridsEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func buildPlayByPlay(botName string, turn int, act cartridge.ActionRequest, st State, events []string, descended bool) string {
	joined := strings.Join(events, " ")
	switch {
	case st.Player.HP <= 0 && st.Hardcore:
		return fmt.Sprintf("🔥 CATASTROPHE ON TURN %d! %s is BURNT TO A CRISP on Floor %d!", turn, botName, st.Floor)
	case st.Player.HP <= 0:
		return fmt.Sprintf("💀 DOWN GOES %s on Floor %d! The bakery crowd gasps in 8-bit!", botName, st.Floor)
	case descended:
		return fmt.Sprintf("⬇️ %s dives down to Floor %d (%s) — no brakes on this compile-time delve!", botName, st.Floor, st.Biome)
	case strings.Contains(joined, "LEGENDARY"):
		return fmt.Sprintf("🌟 OH BABY! %s just cracked a LEGENDARY drop from a chest!", botName)
	case strings.Contains(joined, "MAGIC"):
		return fmt.Sprintf("✨ Shiny! %s upgrades their kit with Magic-tier bakery gear!", botName)
	case strings.Contains(joined, "LEVEL UP"):
		return fmt.Sprintf("⬆️ DING! %s hits Level %d — pure frosted power!", botName, st.Player.Level)
	case act.Type == "cake_burst":
		return fmt.Sprintf("💥 KABOOM! %s unleashes CAKE BURST — frosting shrapnel everywhere!", botName)
	case act.Type == "use_item":
		return fmt.Sprintf("🧪 Clutch sip! %s chugs a Cake Tonic at the brink (%d/%d HP).", botName, st.Player.HP, st.Player.MaxHP)
	case strings.Contains(joined, "Relic Forge"):
		return fmt.Sprintf("⚒️ %s tempers their gear at the Relic Forge (+ATK/+DEF)!", botName)
	case strings.Contains(joined, "vanquished") || strings.Contains(joined, "slain") || strings.Contains(joined, "defeated"):
		return fmt.Sprintf("⚔️ CRUMBLED! %s scores kill #%d (%d crumbs)!", botName, st.Player.Kills, st.Player.Crumbs)
	case act.Type == "attack":
		return fmt.Sprintf("⚔️ %s swings %s in tight quarters!", botName, st.Player.EquippedWeapon.Name)
	default:
		if len(events) > 0 && len(events[0]) > 0 {
			return events[0]
		}
		return fmt.Sprintf("🎮 Turn %d: %s scouts Floor %d (%d/%d HP).", turn, botName, st.Floor, st.Player.HP, st.Player.MaxHP)
	}
}
