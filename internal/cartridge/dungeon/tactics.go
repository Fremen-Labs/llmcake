package dungeon

import (
	"fmt"
	"strconv"
	"strings"

	"llmcake/internal/cartridge"
)

// StatusEffect tracks a timed buff or debuff on the player or an enemy.
type StatusEffect struct {
	Kind  string `json:"kind"` // "burn" | "chill" | "poison" | "shield" | "sugar_rush" | "torch_oil"
	Turns int    `json:"turns"`
	Power int    `json:"power,omitempty"`
}

// TilePos is an (x,y) tile coordinate used for telegraphs and revealed secrets.
type TilePos struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// Telegraph is a 1-turn visual warning lane/zone for a charger or boss heavy attack.
type Telegraph struct {
	EnemyID   string    `json:"enemy_id"`
	EnemyName string    `json:"enemy_name"`
	Kind      string    `json:"kind"` // "charge" | "boss_slam"
	Tiles     []TilePos `json:"tiles"`
	Damage    int       `json:"damage"`
}

// MerchantOffer is one purchasable slot in the Goblin Baker's floor shop.
type MerchantOffer struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Kind        string     `json:"kind"` // "item" | "gear" | "key"
	Cost        int        `json:"cost"`
	Description string     `json:"description"`
	Gear        *GearPiece `json:"gear,omitempty"`
	Item        *Item      `json:"item,omitempty"`
	Sold        bool       `json:"sold,omitempty"`
}

func tileBlocksSight(ch byte) bool {
	return ch == '#' || ch == 'X' || ch == 'D'
}

// effectiveTorchRadius returns the player's current line-of-sight vision radius.
func effectiveTorchRadius(st *State) int {
	r := 5 + st.Player.EquippedWeapon.TorchBonus + st.Player.EquippedArmor.TorchBonus
	if hasStatus(st.Player.Statuses, "torch_oil") {
		r += 3
	}
	if st.Difficulty == DifficultyCasual {
		r++
	}
	if r < 4 {
		r = 4
	}
	if r > 10 {
		r = 10
	}
	return r
}

// hasLineOfSight runs an integer Bresenham raycast from (x0,y0) to (x1,y1).
// Intermediate wall/secret/locked-door tiles block vision; the destination tile itself is visible.
func hasLineOfSight(grid []string, x0, y0, x1, y1 int) bool {
	if len(grid) == 0 {
		return false
	}
	h := len(grid)
	w := len(grid[0])
	if x0 < 0 || x0 >= w || y0 < 0 || y0 >= h || x1 < 0 || x1 >= w || y1 < 0 || y1 >= h {
		return false
	}
	dx := abs(x1 - x0)
	dy := abs(y1 - y0)
	sx := sign(x1 - x0)
	sy := sign(y1 - y0)
	err := dx - dy
	cx, cy := x0, y0
	for {
		if cx == x1 && cy == y1 {
			return true
		}
		if !(cx == x0 && cy == y0) && tileBlocksSight(grid[cy][cx]) {
			return false
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			cx += sx
		}
		if e2 < dx {
			err += dx
			cy += sy
		}
	}
}

// computeVisibility computes true line-of-sight FOV and updates explored memory.
func computeVisibility(st *State) {
	if st.Height <= 0 || st.Width <= 0 || len(st.Grid) != st.Height {
		return
	}
	if len(st.Explored) != st.Height {
		st.Explored = make([]string, st.Height)
		zero := strings.Repeat("0", st.Width)
		for y := 0; y < st.Height; y++ {
			st.Explored[y] = zero
		}
	}
	r := effectiveTorchRadius(st)
	st.TorchRadius = r
	r2 := r * r
	vis := make([]string, st.Height)
	for y := 0; y < st.Height; y++ {
		vRow := make([]byte, st.Width)
		eRow := []byte(st.Explored[y])
		if len(eRow) != st.Width {
			eRow = []byte(strings.Repeat("0", st.Width))
		}
		for x := 0; x < st.Width; x++ {
			dx := x - st.Player.X
			dy := y - st.Player.Y
			if dx*dx+dy*dy <= r2 && hasLineOfSight(st.Grid, st.Player.X, st.Player.Y, x, y) {
				vRow[x] = '1'
				eRow[x] = '1'
			} else {
				vRow[x] = '0'
			}
		}
		vis[y] = string(vRow)
		st.Explored[y] = string(eRow)
	}
	st.Visible = vis
}

func isTileVisible(st *State, x, y int) bool {
	if y < 0 || y >= len(st.Visible) || x < 0 || x >= len(st.Visible[y]) {
		return true
	}
	return st.Visible[y][x] == '1'
}

// addStatus adds or refreshes a status effect on a list.
func addStatus(list *[]StatusEffect, kind string, turns, power int) {
	for i := range *list {
		if (*list)[i].Kind == kind {
			if turns > (*list)[i].Turns {
				(*list)[i].Turns = turns
			}
			if power > (*list)[i].Power {
				(*list)[i].Power = power
			}
			return
		}
	}
	*list = append(*list, StatusEffect{Kind: kind, Turns: turns, Power: power})
}

func hasStatus(list []StatusEffect, kind string) bool {
	for _, s := range list {
		if s.Kind == kind && s.Turns > 0 {
			return true
		}
	}
	return false
}

func removeStatus(list *[]StatusEffect, kind string) {
	out := (*list)[:0]
	for _, s := range *list {
		if s.Kind != kind {
			out = append(out, s)
		}
	}
	*list = out
}

func tickPlayerStatuses(st *State) ([]string, []string) {
	if len(st.Player.Statuses) == 0 {
		return nil, nil
	}
	events := []string{}
	sfx := []string{}
	remaining := make([]StatusEffect, 0, len(st.Player.Statuses))
	for _, s := range st.Player.Statuses {
		switch s.Kind {
		case "burn":
			dmg := max(1, s.Power-st.Player.EquippedArmor.BurnResist/2)
			st.Player.HP -= dmg
			st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: fmt.Sprintf("BURN -%d", dmg), Color: "#fb923c"})
			events = append(events, fmt.Sprintf("🔥 Caramel flames singe you for %d dmg!", dmg))
			sfx = append(sfx, "burn")
		case "poison":
			dmg := max(1, s.Power)
			st.Player.HP -= dmg
			st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: fmt.Sprintf("POISON -%d", dmg), Color: "#a3e635"})
			events = append(events, fmt.Sprintf("☠️ Spoiled frosting poison deals %d dmg!", dmg))
			sfx = append(sfx, "poison")
		}
		s.Turns--
		if s.Turns > 0 {
			remaining = append(remaining, s)
		} else {
			switch s.Kind {
			case "shield":
				events = append(events, "Your Sugar Shield shimmers and fades.")
			case "sugar_rush":
				events = append(events, "Your Sugar Rush wears off.")
			case "torch_oil":
				events = append(events, "Your Torch Oil burns down to normal torchlight.")
			}
		}
	}
	st.Player.Statuses = remaining
	return events, sfx
}

// starterItems gives new runs an immediate tactical belt (Cake Tonic + Frosting Bolt Scroll).
func starterItems(attributed []cartridge.AttributedCake) []Item {
	potion := cartridge.FindAttribution(attributed, "consumable")
	return []Item{
		{
			ID: "tonic-1", Name: potion.Title, Kind: "consumable", SubKind: "heal",
			Heal: 18, SourceCake: potion.CakeName, Description: potion.Description,
		},
		{
			ID: "bolt-1", Name: "Frosting Bolt Scroll", Kind: "consumable", SubKind: "frost_bolt",
			Power: 12, SourceCake: potion.CakeName, Description: "Fires a piercing frosting bolt at the nearest visible foe and chills them.",
		},
	}
}

// rollTacticalItem creates a varied tactical consumable scaled to floor depth.
func rollTacticalItem(st *State, attributed []cartridge.AttributedCake, rng *cartridge.RNG) Item {
	potion := cartridge.FindAttribution(attributed, "consumable")
	idSuffix := fmt.Sprintf("%d-%d", st.Floor, rng.Intn(9999))
	switch rng.Intn(6) {
	case 0:
		return Item{
			ID: "tonic-" + idSuffix, Name: potion.Title, Kind: "consumable", SubKind: "heal",
			Heal: 18 + st.Floor*2 + st.Expansions.GildedPantry*2, SourceCake: potion.CakeName,
			Description: "Restores HP and cures poison.",
		}
	case 1:
		return Item{
			ID: "bolt-" + idSuffix, Name: "Frosting Bolt Scroll", Kind: "consumable", SubKind: "frost_bolt",
			Power: 10 + st.Floor*2, SourceCake: potion.CakeName,
			Description: "Piercing ranged bolt at nearest visible enemy + Chills for 2 turns.",
		}
	case 2:
		return Item{
			ID: "blink-" + idSuffix, Name: "Phase Roll Pastry", Kind: "consumable", SubKind: "blink",
			SourceCake:  potion.CakeName,
			Description: "Blinks safely to a nearby visible open tile out of danger.",
		}
	case 3:
		return Item{
			ID: "shield-" + idSuffix, Name: "Sugar Shield Glaze", Kind: "consumable", SubKind: "shield",
			Power: 4, SourceCake: potion.CakeName,
			Description: "Hardens frosting armor: halves incoming damage for 4 turns.",
		}
	case 4:
		return Item{
			ID: "bomb-" + idSuffix, Name: "Crumb Bomb", Kind: "consumable", SubKind: "bomb",
			Power: 12 + st.Floor*3, SourceCake: potion.CakeName,
			Description: "Explodes in a 2-tile blast, damaging foes and cracking nearby secret walls!",
		}
	default:
		return Item{
			ID: "oil-" + idSuffix, Name: "Vanilla Torch Oil", Kind: "consumable", SubKind: "torch_oil",
			Power: 15, SourceCake: potion.CakeName,
			Description: "Expands torchlight +3 for 15 turns and reveals nearby secret walls.",
		}
	}
}

func useTacticalItem(st *State, selector string, rng *cartridge.RNG, score *int, deltas *stepDeltas) ([]string, []string) {
	if len(st.Player.Inventory) == 0 {
		return []string{"No usable consumables left in your bakery satchel!"}, nil
	}
	idx := -1
	sel := strings.TrimSpace(selector)
	if sel != "" {
		if slotNum, err := strconv.Atoi(sel); err == nil && slotNum >= 1 && slotNum <= len(st.Player.Inventory) {
			idx = slotNum - 1
		}
	}
	if idx < 0 && sel != "" {
		for i, item := range st.Player.Inventory {
			if item.ID == sel || strings.EqualFold(item.Name, sel) || strings.EqualFold(item.SubKind, sel) {
				idx = i
				break
			}
		}
	}
	if idx < 0 && sel == "" {
		// Default: prefer heal if hurt, otherwise slot 0.
		if st.Player.HP < st.Player.MaxHP {
			for i, item := range st.Player.Inventory {
				if item.SubKind == "" || item.SubKind == "heal" {
					idx = i
					break
				}
			}
		}
		if idx < 0 {
			idx = 0
		}
	}
	if idx < 0 {
		return []string{fmt.Sprintf("No matching item %q in your quick-slot belt.", selector)}, nil
	}

	item := st.Player.Inventory[idx]
	sub := item.SubKind
	if sub == "" {
		sub = "heal"
	}

	consume := func() {
		st.Player.Inventory = append(st.Player.Inventory[:idx], st.Player.Inventory[idx+1:]...)
	}

	switch sub {
	case "heal":
		heal := item.Heal
		if heal <= 0 {
			heal = 16
		}
		st.Player.HP = min(st.Player.MaxHP, st.Player.HP+heal)
		cured := hasStatus(st.Player.Statuses, "poison")
		removeStatus(&st.Player.Statuses, "poison")
		consume()
		st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: fmt.Sprintf("+%d HP", heal), Color: "#4ade80"})
		extra := ""
		if cured {
			extra = " & cured poison"
		}
		return []string{fmt.Sprintf("You quaff %s (+%d HP%s). Delicious.", item.Name, heal, extra)}, []string{"shrine"}

	case "frost_bolt":
		// Find nearest visible enemy within 6 tiles in LOS.
		bestIdx := -1
		bestDist := 999
		for i, e := range st.Enemies {
			if e.HP <= 0 {
				continue
			}
			d := abs(e.X-st.Player.X) + abs(e.Y-st.Player.Y)
			if d <= 6 && d < bestDist && hasLineOfSight(st.Grid, st.Player.X, st.Player.Y, e.X, e.Y) {
				bestDist = d
				bestIdx = i
			}
		}
		if bestIdx < 0 {
			return []string{"No enemy in line of sight within 6 tiles for Frosting Bolt!"}, nil
		}
		consume()
		e := &st.Enemies[bestIdx]
		dmg := max(6, item.Power+st.Player.ATK*65/100)
		e.HP -= dmg
		addStatus(&e.Statuses, "chill", 2, 1)
		st.LastEffects = append(st.LastEffects, FloatingText{X: e.X, Y: e.Y, Text: fmt.Sprintf("FROST -%d!", dmg), Color: "#38bdf8"})
		if e.HP <= 0 {
			name := e.Name
			xp := e.XP
			pts := scaleScore(e.Score, st.ScoreMultiplier)
			vol := e.EliteMod == "volatile"
			deadCopy := *e
			recordEnemyKill(st, bestIdx, score, deltas)
			ev := []string{fmt.Sprintf("❄️ FROSTING BOLT shatters %s for %d dmg! (+%d XP, +%d score)", name, dmg, xp, pts)}
			if vol {
				ev = append(ev, applyVolatileDeath(st, deadCopy)...)
			}
			return ev, []string{"bolt", "sweet_splat"}
		}
		return []string{fmt.Sprintf("❄️ FROSTING BOLT blasts %s for %d dmg and CHILLS them (%d/%d HP)!", e.Name, dmg, e.HP, e.MaxHP)}, []string{"bolt"}

	case "blink":
		bestX, bestY := -1, -1
		bestSafety := -1
		for y := max(1, st.Player.Y-5); y <= min(st.Height-2, st.Player.Y+5); y++ {
			for x := max(1, st.Player.X-5); x <= min(st.Width-2, st.Player.X+5); x++ {
				d := abs(x-st.Player.X) + abs(y-st.Player.Y)
				if d < 2 || d > 5 {
					continue
				}
				ch := st.Grid[y][x]
				if !isWalkable(st.Grid, x, y) || ch == 'V' || ch == '^' || ch == '~' || enemyAt(st.Enemies, x, y) >= 0 {
					continue
				}
				if !hasLineOfSight(st.Grid, st.Player.X, st.Player.Y, x, y) {
					continue
				}
				minEnemyDist := 99
				for _, e := range st.Enemies {
					ed := abs(e.X-x) + abs(e.Y-y)
					if ed < minEnemyDist {
						minEnemyDist = ed
					}
				}
				if minEnemyDist > bestSafety {
					bestSafety = minEnemyDist
					bestX, bestY = x, y
				}
			}
		}
		if bestX < 0 {
			return []string{"No safe visible tile to Phase Roll onto!"}, nil
		}
		consume()
		st.Player.X, st.Player.Y = bestX, bestY
		computeVisibility(st)
		st.LastEffects = append(st.LastEffects, FloatingText{X: bestX, Y: bestY, Text: "BLINK!", Color: "#c084fc"})
		return []string{fmt.Sprintf("✨ You Phase Roll across the crypt to (%d,%d)!", bestX, bestY)}, []string{"blink"}

	case "shield":
		consume()
		turns := item.Power
		if turns <= 0 {
			turns = 4
		}
		addStatus(&st.Player.Statuses, "shield", turns, 50)
		st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: "SHIELDED!", Color: "#38bdf8"})
		return []string{fmt.Sprintf("🛡️ Sugar Shield hardens around you — incoming damage halved for %d turns!", turns)}, []string{"shield"}

	case "bomb":
		consume()
		st.BurstFX = true
		events := []string{}
		sfx := []string{"cake_burst"}
		cracked := 0
		for y := max(1, st.Player.Y-2); y <= min(st.Height-2, st.Player.Y+2); y++ {
			for x := max(1, st.Player.X-2); x <= min(st.Width-2, st.Player.X+2); x++ {
				if st.Grid[y][x] == 'X' {
					setTile(st.Grid, x, y, '.')
					cracked++
					st.SecretsFound++
					st.LastEffects = append(st.LastEffects, FloatingText{X: x, Y: y, Text: "VAULT!", Color: "#facc15"})
				}
			}
		}
		if cracked > 0 {
			events = append(events, fmt.Sprintf("💥 The Crumb Bomb blows open %d hidden secret wall(s)!", cracked))
			sfx = append(sfx, "secret")
		}
		hits := 0
		for i := len(st.Enemies) - 1; i >= 0; i-- {
			e := &st.Enemies[i]
			if abs(e.X-st.Player.X)+abs(e.Y-st.Player.Y) <= 2 {
				hits++
				dmg := max(8, item.Power+st.Player.ATK/2)
				e.HP -= dmg
				st.LastEffects = append(st.LastEffects, FloatingText{X: e.X, Y: e.Y, Text: fmt.Sprintf("BOOM -%d!", dmg), Color: "#fb923c"})
				if e.HP <= 0 {
					name := e.Name
					recordEnemyKill(st, i, score, deltas)
					events = append(events, fmt.Sprintf("💣 Crumb Bomb obliterates %s for %d dmg!", name, dmg))
				} else {
					events = append(events, fmt.Sprintf("💣 Crumb Bomb blasts %s for %d dmg (%d/%d HP)!", e.Name, dmg, e.HP, e.MaxHP))
				}
			}
		}
		if hits == 0 && cracked == 0 {
			events = append(events, "💣 Crumb Bomb detonates in a cloud of cinnamon dust!")
		}
		computeVisibility(st)
		return events, sfx

	case "torch_oil":
		consume()
		turns := item.Power
		if turns <= 0 {
			turns = 15
		}
		addStatus(&st.Player.Statuses, "torch_oil", turns, 3)
		found := revealSecretsInRadius(st, 6)
		computeVisibility(st)
		st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: "BRIGHT!", Color: "#facc15"})
		extra := ""
		if found > 0 {
			extra = fmt.Sprintf(" The bright flame reveals %d cracked secret wall(s)!", found)
		}
		return []string{fmt.Sprintf("🔥 Vanilla Torch Oil flares! Vision +3 for %d turns.%s", turns, extra)}, []string{"shrine"}
	}
	return []string{"Nothing happens."}, nil
}

// placeSecretVault carves a hidden 1-tile bonus chest alcove behind a cracked wall 'X'.
func placeSecretVault(cells [][]byte, w, h int, rooms []rect, rng *cartridge.RNG) bool {
	dirs := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for tries := 0; tries < 80; tries++ {
		rm := rooms[rng.Intn(len(rooms))]
		// Pick a wall tile bordering this room
		wx := rm.x + rng.Intn(rm.w)
		wy := rm.y + rng.Intn(rm.h)
		d := dirs[rng.Intn(len(dirs))]
		cx, cy := wx+d[0], wy+d[1]
		vx, vy := wx+d[0]*2, wy+d[1]*2
		if cx <= 0 || cx >= w-1 || cy <= 0 || cy >= h-1 || vx <= 0 || vx >= w-1 || vy <= 0 || vy >= h-1 {
			continue
		}
		if cells[wy][wx] == '.' && cells[cy][cx] == '#' && cells[vy][vx] == '#' {
			// Ensure vault tile is surrounded by walls (except toward cx,cy) so it's truly secret.
			isolated := true
			for _, od := range dirs {
				nx, ny := vx+od[0], vy+od[1]
				if nx == cx && ny == cy {
					continue
				}
				if nx < 0 || nx >= w || ny < 0 || ny >= h || cells[ny][nx] != '#' {
					isolated = false
					break
				}
			}
			if !isolated {
				continue
			}
			cells[cy][cx] = 'X'
			cells[vy][vx] = 'C'
			return true
		}
	}
	return false
}

// placeLockedVault carves a locked treasure alcove behind 'D' with a high-tier chest, and drops a key 'K' in another room.
func placeLockedVault(cells [][]byte, w, h int, rooms []rect, rng *cartridge.RNG) bool {
	if len(rooms) < 2 {
		return false
	}
	dirs := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for tries := 0; tries < 80; tries++ {
		rmIdx := 1 + rng.Intn(len(rooms)-1)
		rm := rooms[rmIdx]
		wx := rm.x + rng.Intn(rm.w)
		wy := rm.y + rng.Intn(rm.h)
		d := dirs[rng.Intn(len(dirs))]
		dx, dy := wx+d[0], wy+d[1]
		vx, vy := wx+d[0]*2, wy+d[1]*2
		if dx <= 0 || dx >= w-1 || dy <= 0 || dy >= h-1 || vx <= 0 || vx >= w-1 || vy <= 0 || vy >= h-1 {
			continue
		}
		if cells[wy][wx] == '.' && cells[dy][dx] == '#' && cells[vy][vx] == '#' {
			isolated := true
			for _, od := range dirs {
				nx, ny := vx+od[0], vy+od[1]
				if nx == dx && ny == dy {
					continue
				}
				if nx < 0 || nx >= w || ny < 0 || ny >= h || cells[ny][nx] != '#' {
					isolated = false
					break
				}
			}
			if !isolated {
				continue
			}
			// Place key in a different room
			keyRm := rooms[(rmIdx+1)%len(rooms)]
			placedKey := false
			for kt := 0; kt < 20; kt++ {
				kx := keyRm.x + rng.Intn(keyRm.w)
				ky := keyRm.y + rng.Intn(keyRm.h)
				if cells[ky][kx] == '.' {
					cells[ky][kx] = 'K'
					placedKey = true
					break
				}
			}
			if !placedKey {
				continue
			}
			cells[dy][dx] = 'D'
			cells[vy][vx] = 'C'
			return true
		}
	}
	return false
}

func revealSecretsInRadius(st *State, radius int) int {
	found := 0
	for y := max(0, st.Player.Y-radius); y <= min(st.Height-1, st.Player.Y+radius); y++ {
		for x := max(0, st.Player.X-radius); x <= min(st.Width-1, st.Player.X+radius); x++ {
			if st.Grid[y][x] != 'X' {
				continue
			}
			already := false
			for _, p := range st.RevealedSecrets {
				if p.X == x && p.Y == y {
					already = true
					break
				}
			}
			if !already {
				st.RevealedSecrets = append(st.RevealedSecrets, TilePos{X: x, Y: y})
				found++
			}
		}
	}
	return found
}

func crackSecretWall(st *State, x, y int, score *int) ([]string, []string) {
	setTile(st.Grid, x, y, '.')
	st.SecretsFound++
	pts := scaleScore(110, st.ScoreMultiplier)
	*score += pts
	st.LastEffects = append(st.LastEffects, FloatingText{X: x, Y: y, Text: "SECRET!", Color: "#facc15"})
	computeVisibility(st)
	return []string{fmt.Sprintf("🧱 CRACK! You break open a hidden Pastry Vault wall! (+%d score)", pts)}, []string{"secret"}
}

func searchSecrets(st *State, score *int) ([]string, []string) {
	events := []string{}
	sfx := []string{}
	cracked := 0
	for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		nx, ny := st.Player.X+d[0], st.Player.Y+d[1]
		if nx >= 0 && nx < st.Width && ny >= 0 && ny < st.Height && st.Grid[ny][nx] == 'X' {
			ev, fx := crackSecretWall(st, nx, ny, score)
			events = append(events, ev...)
			sfx = append(sfx, fx...)
			cracked++
		}
	}
	revealed := revealSecretsInRadius(st, 4)
	if revealed > 0 {
		for _, p := range st.RevealedSecrets {
			if abs(p.X-st.Player.X)+abs(p.Y-st.Player.Y) <= 4 {
				st.LastEffects = append(st.LastEffects, FloatingText{X: p.X, Y: p.Y, Text: "CRACK?", Color: "#facc15"})
			}
		}
		events = append(events, fmt.Sprintf("🔍 You tap the sugarstone walls and spot %d hollow crack(s) glowing nearby!", revealed))
		sfx = append(sfx, "secret")
	}
	if cracked == 0 && revealed == 0 {
		events = append(events, "🔍 You search the nearby walls carefully... only solid sugarstone here.")
	}
	return events, sfx
}

func unlockDoor(st *State, x, y int, score *int) ([]string, []string) {
	if st.Player.Keys <= 0 {
		return []string{"🔒 Locked Vault Door! Find a Skeleton Key ('K') or buy one from the Goblin Baker ('M')."}, []string{"hit"}
	}
	st.Player.Keys--
	setTile(st.Grid, x, y, '.')
	pts := scaleScore(90, st.ScoreMultiplier)
	*score += pts
	st.LastEffects = append(st.LastEffects, FloatingText{X: x, Y: y, Text: "UNLOCKED!", Color: "#facc15"})
	computeVisibility(st)
	return []string{fmt.Sprintf("🗝️ Click! Your Skeleton Key unlocks the Vault Door (+%d score)!", pts)}, []string{"unlock"}
}

func generateMerchantStock(st *State, attributed []cartridge.AttributedCake, rng *cartridge.RNG) []MerchantOffer {
	potion := cartridge.FindAttribution(attributed, "consumable")
	healItem := Item{
		ID: fmt.Sprintf("shop-heal-%d", st.Floor), Name: potion.Title, Kind: "consumable", SubKind: "heal",
		Heal: 20 + st.Floor*2, SourceCake: potion.CakeName, Description: "Restores HP & cures poison.",
	}
	tacItem := rollTacticalItem(st, attributed, rng)
	if tacItem.SubKind == "heal" {
		tacItem = Item{
			ID: fmt.Sprintf("shop-bolt-%d", st.Floor), Name: "Frosting Bolt Scroll", Kind: "consumable", SubKind: "frost_bolt",
			Power: 12 + st.Floor*2, SourceCake: potion.CakeName, Description: "Piercing ranged bolt + Chills foe.",
		}
	}
	gear := rollChestGearWithMinRarity(st, attributed, rng, "magic")
	gearCost := 32 + st.Floor*7
	if gear.Rarity == "rare" {
		gearCost += 12
	} else if gear.Rarity == "legendary" {
		gearCost += 25
	}
	return []MerchantOffer{
		{
			ID: "offer-heal", Name: healItem.Name, Kind: "item", Cost: 14 + st.Floor,
			Description: healItem.Description, Item: &healItem,
		},
		{
			ID: "offer-tac", Name: tacItem.Name, Kind: "item", Cost: 18 + st.Floor,
			Description: tacItem.Description, Item: &tacItem,
		},
		{
			ID: "offer-key", Name: "Skeleton Key", Kind: "key", Cost: 20 + st.Floor,
			Description: "Unlocks any Locked Vault Door ('D') on your delve.",
		},
		{
			ID: "offer-gear", Name: fmt.Sprintf("[%s] %s", strings.ToUpper(gear.Rarity), gear.Name),
			Kind: "gear", Cost: gearCost,
			Description: fmt.Sprintf("%s %d%s", strings.ToUpper(gear.Slot), max(gear.ATK, gear.DEF), formatAffix(gear.Affix)),
			Gear:        &gear,
		},
	}
}

func buyMerchantOffer(st *State, offerID string, score *int, deltas *stepDeltas) ([]string, []string) {
	if st.MerchantX <= 0 && st.MerchantY <= 0 {
		return []string{"No Goblin Baker Merchant on this floor."}, nil
	}
	if abs(st.Player.X-st.MerchantX)+abs(st.Player.Y-st.MerchantY) > 2 {
		return []string{"Step closer to the Goblin Baker ('M') to browse their oven cart!"}, nil
	}
	for i := range st.MerchantStock {
		o := &st.MerchantStock[i]
		if o.ID != offerID {
			continue
		}
		if o.Sold {
			return []string{"The Goblin Baker shrugs: 'Already sold out of that batch!'"}, nil
		}
		if st.Player.Crumbs < o.Cost {
			return []string{fmt.Sprintf("Need %d crumbs for %s (you have %d).", o.Cost, o.Name, st.Player.Crumbs)}, nil
		}
		switch o.Kind {
		case "item":
			if len(st.Player.Inventory) >= 6 {
				return []string{"Your 6-slot bakery belt is full! Use an item before buying another."}, nil
			}
			st.Player.Crumbs -= o.Cost
			o.Sold = true
			if o.Item != nil {
				st.Player.Inventory = append(st.Player.Inventory, *o.Item)
			}
			st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: "BOUGHT!", Color: "#facc15"})
			return []string{fmt.Sprintf("🛒 Goblin Baker grins: 'Stay a while and bake!' Bought %s for %d crumbs.", o.Name, o.Cost)}, []string{"merchant"}

		case "key":
			st.Player.Crumbs -= o.Cost
			o.Sold = true
			st.Player.Keys++
			st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: "+1 KEY", Color: "#facc15"})
			return []string{fmt.Sprintf("🛒 Bought a Skeleton Key for %d crumbs! (Keys: %d)", o.Cost, st.Player.Keys)}, []string{"merchant", "key"}

		case "gear":
			if o.Gear == nil {
				return []string{"That display rack is empty!"}, nil
			}
			st.Player.Crumbs -= o.Cost
			o.Sold = true
			g := *o.Gear
			if g.Rarity == "magic" || g.Rarity == "rare" {
				deltas.magicFound++
			} else if g.Rarity == "legendary" {
				deltas.legendaryFound++
			}
			pts := scaleScore(60, st.ScoreMultiplier)
			*score += pts
			st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: "EQUIPPED!", Color: "#38bdf8"})
			if g.Slot == "weapon" {
				if equipWeapon(&st.Player, g) {
					return []string{fmt.Sprintf("🛒 Bought & equipped %s for %d crumbs!", o.Name, o.Cost)}, []string{"merchant", "loot"}
				}
				return []string{fmt.Sprintf("🛒 Bought %s for %d crumbs, though your current weapon is stronger (kept as trophy).", o.Name, o.Cost)}, []string{"merchant"}
			}
			if equipArmor(&st.Player, g) {
				return []string{fmt.Sprintf("🛒 Bought & equipped %s for %d crumbs!", o.Name, o.Cost)}, []string{"merchant", "loot"}
			}
			return []string{fmt.Sprintf("🛒 Bought %s for %d crumbs, though your current armor is stronger.", o.Name, o.Cost)}, []string{"merchant"}
		}
	}
	return []string{"Unknown merchant offer."}, nil
}

// gambleShrine lets the player sacrifice 25% MaxHP at a Shrine for a high-stakes reward.
func gambleShrine(st *State, attributed []cartridge.AttributedCake, rng *cartridge.RNG, score *int, deltas *stepDeltas) ([]string, []string) {
	// Find shrine on or adjacent to player
	sx, sy := -1, -1
	if st.Grid[st.Player.Y][st.Player.X] == 'S' {
		sx, sy = st.Player.X, st.Player.Y
	} else {
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			nx, ny := st.Player.X+d[0], st.Player.Y+d[1]
			if nx >= 0 && nx < st.Width && ny >= 0 && ny < st.Height && st.Grid[ny][nx] == 'S' {
				sx, sy = nx, ny
				break
			}
		}
	}
	if sx < 0 {
		return []string{"Stand on or beside a Shrine ('S') to make a Blood Sugar Gamble!"}, nil
	}
	cost := max(4, st.Player.MaxHP/4)
	if st.Player.HP <= cost {
		return []string{fmt.Sprintf("Too weak to gamble! You need more than %d HP for the Blood Sugar Altar.", cost)}, nil
	}
	setTile(st.Grid, sx, sy, '.')
	st.Player.HP -= cost
	pts := scaleScore(140, st.ScoreMultiplier)
	*score += pts
	switch rng.Intn(3) {
	case 0:
		gear := rollChestGearWithMinRarity(st, attributed, rng, "rare")
		if gear.Rarity == "legendary" {
			deltas.legendaryFound++
		} else {
			deltas.magicFound++
		}
		equipped := false
		if gear.Slot == "weapon" {
			equipped = equipWeapon(&st.Player, gear)
		} else {
			equipped = equipArmor(&st.Player, gear)
		}
		st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: "RELIC!", Color: "#facc15"})
		if equipped {
			return []string{fmt.Sprintf("🩸 BLOOD SUGAR GAMBLE (-%d HP): The altar materializes & equips [%s] %s%s! (+%d score)", cost, strings.ToUpper(gear.Rarity), gear.Name, formatAffix(gear.Affix), pts)}, []string{"level_up"}
		}
		st.Player.Crumbs += 28
		return []string{fmt.Sprintf("🩸 BLOOD SUGAR GAMBLE (-%d HP): Found [%s] %s — salvaged for +28 crumbs! (+%d score)", cost, strings.ToUpper(gear.Rarity), gear.Name, pts)}, []string{"loot"}
	case 1:
		addStatus(&st.Player.Statuses, "sugar_rush", 6, 30)
		if len(st.Player.Inventory) < 6 {
			st.Player.Inventory = append(st.Player.Inventory, rollTacticalItem(st, attributed, rng))
		}
		st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: "SUGAR RUSH!", Color: "#ff4d8d"})
		return []string{fmt.Sprintf("🩸 BLOOD SUGAR GAMBLE (-%d HP): SUGAR RUSH (+30%% ATK for 6 turns) + bonus tactical item! (+%d score)", cost, pts)}, []string{"shrine"}
	default:
		st.Player.MaxHP += 4
		st.Player.Crumbs += 20
		extra := ""
		if addTemper(&st.Player) {
			extra = " & +1 ATK"
		}
		st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: "+4 MAX HP!", Color: "#4ade80"})
		return []string{fmt.Sprintf("🩸 BLOOD SUGAR GAMBLE (-%d HP): The altar blesses your metabolism (+4 MaxHP%s, +20 crumbs, +%d score)!", cost, extra, pts)}, []string{"level_up"}
	}
}

func behaviorForTemplate(tmpl enemyTemplate) string {
	switch tmpl.name {
	case "Glaze Slinger", "Brimstone Imp", "Frosting Necromancer", "Tiramisu Wraith":
		return "ranged"
	case "Fondant Golem", "8-Bit Oven Balrog", "8-Bit Oven Drake", "Sisyphus Souffle":
		return "charger"
	case "Sprinkle Swarm", "Cannoli Mimic", "Microtransaction Mimic":
		return "thief"
	default:
		return "melee"
	}
}

func rollEliteMod(rng *cartridge.RNG) (string, string) {
	switch rng.Intn(5) {
	case 0:
		return "caramelized", "Caramelized"
	case 1:
		return "flambe", "Flambé"
	case 2:
		return "vampiric", "Vampiric"
	case 3:
		return "volatile", "Volatile"
	default:
		return "swift", "Swift"
	}
}

func applyVolatileDeath(st *State, e Enemy) []string {
	if abs(e.X-st.Player.X)+abs(e.Y-st.Player.Y) <= 1 {
		dmg := max(3, st.Player.MaxHP/10)
		if hasStatus(st.Player.Statuses, "shield") {
			dmg = max(1, dmg/2)
		}
		dmg = easeStandardDamage(st, dmg, standardEnemyDamagePercent)
		st.Player.HP -= dmg
		st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: fmt.Sprintf("POP -%d!", dmg), Color: "#fb923c"})
		return []string{fmt.Sprintf("💥 Volatile %s explodes on death for %d blast dmg!", e.Name, dmg)}
	}
	return []string{fmt.Sprintf("💥 Volatile %s explodes in a harmless puff of caramelized sparks!", e.Name)}
}

func stepEnemiesTactical(st *State, rng *cartridge.RNG, score *int, deltas *stepDeltas) ([]string, []string) {
	events := []string{}
	sfx := []string{}

	// 1. Resolve previous turn's telegraphed slams!
	if len(st.Telegraphs) > 0 {
		for _, tg := range st.Telegraphs {
			// Verify enemy is still alive
			alive := false
			for _, e := range st.Enemies {
				if e.ID == tg.EnemyID && e.HP > 0 {
					alive = true
					break
				}
			}
			if !alive {
				continue
			}
			hitPlayer := false
			for _, t := range tg.Tiles {
				if t.X == st.Player.X && t.Y == st.Player.Y {
					hitPlayer = true
					break
				}
			}
			if hitPlayer {
				dmg := tg.Damage
				if hasStatus(st.Player.Statuses, "shield") {
					dmg = max(1, dmg/2)
				}
				dmg = easeStandardDamage(st, dmg, standardEnemyDamagePercent)
				st.Player.HP -= dmg
				st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: fmt.Sprintf("SLAM -%d!", dmg), Color: "#ef4444"})
				events = append(events, fmt.Sprintf("💢 %s's telegraphed slam crushes you for %d dmg!", tg.EnemyName, dmg))
				sfx = append(sfx, "hit")
			} else {
				st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: "DODGED!", Color: "#38bdf8"})
				events = append(events, fmt.Sprintf("💨 You sidestep %s's telegraphed slam!", tg.EnemyName))
			}
		}
		st.Telegraphs = nil
	}

	nextTelegraphs := []Telegraph{}
	for i := len(st.Enemies) - 1; i >= 0; i-- {
		if i >= len(st.Enemies) {
			continue
		}
		e := &st.Enemies[i]
		if e.HP <= 0 {
			continue
		}

		// Tick enemy statuses
		chilled := false
		if len(e.Statuses) > 0 {
			rem := make([]StatusEffect, 0, len(e.Statuses))
			for _, s := range e.Statuses {
				if s.Kind == "chill" {
					chilled = true
				}
				s.Turns--
				if s.Turns > 0 {
					rem = append(rem, s)
				}
			}
			e.Statuses = rem
		}
		if chilled {
			st.LastEffects = append(st.LastEffects, FloatingText{X: e.X, Y: e.Y, Text: "CHILLED", Color: "#38bdf8"})
			continue
		}

		dist := abs(e.X-st.Player.X) + abs(e.Y-st.Player.Y)
		behavior := e.Behavior
		if behavior == "" {
			if e.IsBoss {
				behavior = "boss"
			} else {
				behavior = "melee"
			}
		}

		// Adjacent melee attack
		if dist == 1 {
			dodge := st.Player.EquippedArmor.Dodge + st.Player.EquippedWeapon.Dodge
			if dodge > 0 && rng.Intn(100) < min(25, dodge) {
				st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: "DODGE!", Color: "#38bdf8"})
				events = append(events, fmt.Sprintf("💨 You deftly dodge %s's strike!", e.Name))
				continue
			}
			pierce := st.Floor >= 10 && (e.IsElite || e.IsBoss || e.Kind == "demon")
			dmg := incomingDamage(e.ATK, st.Player.DEF, st.Floor, pierce, rng.Range(0, 2))
			if hasStatus(st.Player.Statuses, "shield") {
				dmg = max(1, dmg/2)
			}
			dmg = easeStandardDamage(st, dmg, standardEnemyDamagePercent)
			st.Player.HP -= dmg
			st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: fmt.Sprintf("-%d", dmg), Color: "#ff4d8d"})
			events = append(events, fmt.Sprintf("%s strikes you for %d dmg!", e.Name, dmg))
			sfx = append(sfx, "hit")

			if e.EliteMod == "flambe" && rng.Intn(2) == 0 {
				addStatus(&st.Player.Statuses, "burn", 2, max(2, st.Floor/3+1))
				events = append(events, fmt.Sprintf("🔥 %s's Flambé aura sets you ablaze!", e.Name))
			}
			if e.EliteMod == "vampiric" && e.HP < e.MaxHP {
				heal := max(2, dmg/2)
				e.HP = min(e.MaxHP, e.HP+heal)
				st.LastEffects = append(st.LastEffects, FloatingText{X: e.X, Y: e.Y, Text: fmt.Sprintf("+%d", heal), Color: "#f43f5e"})
			}
			if behavior == "thief" && st.Player.Crumbs > 0 {
				steal := min(st.Player.Crumbs, 3+st.Floor)
				st.Player.Crumbs -= steal
				e.StolenCrumbs += steal
				events = append(events, fmt.Sprintf("💰 %s pilfers %d crumbs from your pouch!", e.Name, steal))
			}
			if thorns := st.Player.EquippedArmor.Thorns; thorns > 0 {
				e.HP -= thorns
				st.LastEffects = append(st.LastEffects, FloatingText{X: e.X, Y: e.Y, Text: fmt.Sprintf("THORN -%d", thorns), Color: "#a3e635"})
				if e.HP <= 0 {
					name := e.Name
					recordEnemyKill(st, i, score, deltas)
					events = append(events, fmt.Sprintf("🌵 Your Thorns armor finishes off %s!", name))
					continue
				}
			}
			continue
		}

		// Boss / Charger telegraph check (range 2-3, cardinal or near)
		if (behavior == "charger" || behavior == "boss") && dist >= 2 && dist <= 3 && rng.Intn(3) == 0 && hasLineOfSight(st.Grid, e.X, e.Y, st.Player.X, st.Player.Y) {
			tiles := []TilePos{{X: st.Player.X, Y: st.Player.Y}}
			if behavior == "boss" {
				for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					tx, ty := st.Player.X+d[0], st.Player.Y+d[1]
					if isWalkable(st.Grid, tx, ty) {
						tiles = append(tiles, TilePos{X: tx, Y: ty})
					}
				}
			}
			slamDmg := incomingDamage(e.ATK*135/100, st.Player.DEF, st.Floor, true, 1)
			nextTelegraphs = append(nextTelegraphs, Telegraph{
				EnemyID: e.ID, EnemyName: e.Name, Kind: behavior, Tiles: tiles, Damage: slamDmg,
			})
			st.LastEffects = append(st.LastEffects, FloatingText{X: e.X, Y: e.Y, Text: "CHARGE!", Color: "#ef4444"})
			events = append(events, fmt.Sprintf("⚠️ %s winds up a heavy slam! Move off the red warning tiles!", e.Name))
			if behavior == "boss" {
				sfx = append(sfx, "boss_roar")
			}
			continue
		}

		// Ranged enemies fire bolts in LOS (range 2-4)
		if behavior == "ranged" && dist >= 2 && dist <= 4 && (e.X == st.Player.X || e.Y == st.Player.Y) && hasLineOfSight(st.Grid, e.X, e.Y, st.Player.X, st.Player.Y) {
			dodge := st.Player.EquippedArmor.Dodge + st.Player.EquippedWeapon.Dodge
			if dodge > 0 && rng.Intn(100) < min(25, dodge) {
				st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: "DODGE!", Color: "#38bdf8"})
				events = append(events, fmt.Sprintf("💨 You duck under %s's ranged bolt!", e.Name))
				continue
			}
			// On Standard, Tiramisu Wraiths occasionally hold their position and fire less often.
			if isStandardRun(st) && strings.HasSuffix(e.Name, "Tiramisu Wraith") && rng.Intn(100) >= standardWraithFirePercent {
				continue
			}
			dmg := max(1, incomingDamage(e.ATK, st.Player.DEF, st.Floor, false, rng.Range(0, 1))*75/100)
			if hasStatus(st.Player.Statuses, "shield") {
				dmg = max(1, dmg/2)
			}
			dmg = easeStandardDamage(st, dmg, standardEnemyDamagePercent)
			st.Player.HP -= dmg
			st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: fmt.Sprintf("BOLT -%d", dmg), Color: "#f472b6"})
			events = append(events, fmt.Sprintf("☄️ %s hurls a ranged glaze bolt for %d dmg!", e.Name, dmg))
			sfx = append(sfx, "bolt")
			continue
		}

		// Movement step (Swift elites get 2 steps when chasing from afar)
		if dist <= 7 {
			steps := 1
			if e.EliteMod == "swift" && dist > 2 {
				steps = 2
			}
			for s := 0; s < steps; s++ {
				dx := sign(st.Player.X - e.X)
				dy := sign(st.Player.Y - e.Y)
				if behavior == "thief" && e.StolenCrumbs > 0 && dist <= 3 {
					dx, dy = -dx, -dy // Skitter away with stolen loot!
				}
				candidates := [][2]int{{e.X + dx, e.Y}, {e.X, e.Y + dy}}
				if abs(st.Player.Y-e.Y) > abs(st.Player.X-e.X) {
					candidates[0], candidates[1] = candidates[1], candidates[0]
				}
				moved := false
				for _, c := range candidates {
					if c[0] == e.X && c[1] == e.Y {
						continue
					}
					if isWalkable(st.Grid, c[0], c[1]) && enemyAt(st.Enemies, c[0], c[1]) < 0 && !(c[0] == st.Player.X && c[1] == st.Player.Y) {
						e.X = c[0]
						e.Y = c[1]
						moved = true
						if st.Grid[e.Y][e.X] == 'V' {
							e.HP -= 6
							st.LastEffects = append(st.LastEffects, FloatingText{X: e.X, Y: e.Y, Text: "SCORCH -6", Color: "#fb923c"})
							events = append(events, fmt.Sprintf("An Oven Vent scorches %s for 6 dmg!", e.Name))
						}
						break
					}
				}
				if !moved || abs(e.X-st.Player.X)+abs(e.Y-st.Player.Y) <= 1 {
					break
				}
			}
		}
	}
	st.Telegraphs = nextTelegraphs
	return events, sfx
}

func ascendVictory(st *State, sess *cartridge.SessionState) ([]string, []string) {
	if !st.GoldenCakeClaimed {
		return []string{"Defeat the Grand Confectioner on Floor 10 to claim the Golden Cake before ascending!"}, nil
	}
	st.Victory = true
	st.VictoryReady = false
	sess.Status = "victory"
	bonus := scaleScore(2500, st.ScoreMultiplier)
	sess.Score += bonus
	st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: "VICTORY!", Color: "#facc15"})
	return []string{fmt.Sprintf("🏆 SWEET VICTORY! %s ascends from the Sugar Crypt bearing the GOLDEN CAKE! (+%d score — Final: %d)", sess.Avatar.Name, bonus, sess.Score)}, []string{"victory", "award"}
}

func continueEndless(st *State) ([]string, []string) {
	if !st.GoldenCakeClaimed {
		return []string{"You are already delving the Sugar Crypt."}, nil
	}
	st.EndlessMode = true
	st.VictoryReady = false
	st.LastEffects = append(st.LastEffects, FloatingText{X: st.Player.X, Y: st.Player.Y, Text: "ENDLESS!", Color: "#c084fc"})
	return []string{"⚔️ ENDLESS DESCENT CHOSEN! Take the stairs ('>') to delve Floor 11+ with the Golden Cake's glory!"}, []string{"level_up"}
}
