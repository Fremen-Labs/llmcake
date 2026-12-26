// Package mud implements Cartridge #2: THE BAKERY BELOW, a hidden 80s/90s
// DikuMUD / TinyMUD text adventure with shared persistent world state,
// cake-attributed rooms/relics/bosses, evil sweets & 8-bit demons, and
// dynamically generated ASCII art avatars.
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

// Cartridge implements cartridge.Cartridge for THE BAKERY BELOW.
type Cartridge struct {
	store *cartridge.Store
}

// New returns a new hidden MUD cartridge backed by store for shared world state.
func New(store *cartridge.Store) *Cartridge {
	return &Cartridge{store: store}
}

// Meta returns the hidden cartridge catalog metadata.
func (c *Cartridge) Meta() cartridge.CartridgeMeta {
	return cartridge.CartridgeMeta{
		ID:            CartridgeID,
		Title:         "THE BAKERY BELOW",
		Subtitle:      "Hidden 1989 DikuMUD — shared rooms, ASCII avatars, bots & humans welcome",
		Genre:         "mud",
		UnlockSlices:  10,
		Hidden:        true,
		DiscoveryHint: "Click the blinking >_ LED on the arcade bezel, type 'xyzzy', or enter the Konami code.",
		BotPlayable:   true,
		HumanPlayable: true,
		MusicTrack:    "mud",
		Version:       "1.0.0",
	}
}

// RoomItem is a lootable relic or consumable lying in a MUD room or inventory.
type RoomItem struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Kind        string `json:"kind"` // "weapon", "armor", "consumable"
	AtkBonus    int    `json:"atk_bonus,omitempty"`
	DefBonus    int    `json:"def_bonus,omitempty"`
	Heal        int    `json:"heal,omitempty"`
	SourceCake  string `json:"source_cake,omitempty"`
	Description string `json:"description"`
}

// Mob is an evil sweet or 8-bit demon inhabiting a MUD room.
type Mob struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Kind       string    `json:"kind"` // "sweet", "demon", "boss"
	HP         int       `json:"hp"`
	MaxHP      int       `json:"max_hp"`
	ATK        int       `json:"atk"`
	DEF        int       `json:"def"`
	Score      int       `json:"score"`
	Quip       string    `json:"quip"`
	Drops      *RoomItem `json:"drops,omitempty"`
	SourceCake string    `json:"source_cake,omitempty"`
}

// Room is one location in THE BAKERY BELOW.
type Room struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Exits       map[string]string `json:"exits"`
	Items       []RoomItem        `json:"items"`
	Mobs        []Mob             `json:"mobs"`
	SourceCake  string            `json:"source_cake,omitempty"`
}

// State is the serialized session state for THE BAKERY BELOW.
type State struct {
	RoomID      string          `json:"room_id"`
	HP          int             `json:"hp"`
	MaxHP       int             `json:"max_hp"`
	ATK         int             `json:"atk"`
	DEF         int             `json:"def"`
	Kills       int             `json:"kills"`
	EquippedWep string          `json:"equipped_weapon"`
	EquippedArm string          `json:"equipped_armor"`
	Inventory   []RoomItem      `json:"inventory"`
	Rooms       map[string]Room `json:"rooms"`
	Visited     map[string]bool `json:"visited"`
	RNGState    int64           `json:"rng_state"`
}

// Start boots a player or bot into THE BAKERY BELOW with their ASCII avatar banner.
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

	rooms := buildWorld(attributed)
	potion := cartridge.FindAttribution(attributed, "consumable")
	st := State{
		RoomID:      "foyer",
		HP:          40,
		MaxHP:       40,
		ATK:         7,
		DEF:         2,
		EquippedWep: "Tin Piping Dagger",
		EquippedArm: "Flour-Dusted Apron",
		Inventory: []RoomItem{
			{
				ID:          "starter-elixir",
				Name:        potion.Title,
				Kind:        "consumable",
				Heal:        18,
				SourceCake:  potion.CakeName,
				Description: potion.Description,
			},
		},
		Rooms:    rooms,
		Visited:  map[string]bool{"foyer": true},
		RNGState: seed,
	}

	c.recordPresence(opts.SessionID, playerName, opts.Avatar.Name, "foyer", now)

	banner := []string{
		"==============================================",
		"  CONNECTING TO 127.0.0.1:1989 ... CARRIER OK ",
		"      THE BAKERY BELOW  (llmMUD v0.89b)       ",
		"==============================================",
	}
	banner = append(banner, ascii...)
	banner = append(banner, "")
	banner = append(banner, fmt.Sprintf("Welcome, %s (%s). Type 'help' for commands, 'cakes' for attribution.", playerName, opts.Avatar.Name))
	banner = append(banner, "")
	banner = append(banner, c.describeRoom(&st, opts.SessionID)...)

	rawState, err := jsonx.Encode(st)
	if err != nil {
		return cartridge.SessionState{}, err
	}

	return cartridge.SessionState{
		ID:              opts.SessionID,
		CartridgeID:     CartridgeID,
		Status:          "active",
		Turn:            0,
		Score:           10,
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

// Step parses and executes one classic MUD text command.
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

	switch verb {
	case "l", "look":
		lines = append(lines, c.describeRoom(&st, sess.ID)...)

	case "n", "north", "s", "south", "e", "east", "w", "west", "u", "up", "d", "down":
		dir := expandDir(verb)
		room := st.Rooms[st.RoomID]
		nextID, ok := room.Exits[dir]
		if !ok {
			lines = append(lines, fmt.Sprintf("You bump your nose into a warm brick oven wall to the %s.", dir))
		} else {
			st.RoomID = nextID
			if !st.Visited[nextID] {
				st.Visited[nextID] = true
				sess.Score += 25
			}
			c.recordPresence(sess.ID, sess.PlayerName, sess.Avatar.Name, nextID, now)
			sfx = append(sfx, "step")
			lines = append(lines, c.describeRoom(&st, sess.ID)...)
		}

	case "go", "move":
		dir := expandDir(strings.ToLower(arg))
		room := st.Rooms[st.RoomID]
		nextID, ok := room.Exits[dir]
		if !ok {
			lines = append(lines, fmt.Sprintf("There is no exit '%s' from here.", arg))
		} else {
			st.RoomID = nextID
			if !st.Visited[nextID] {
				st.Visited[nextID] = true
				sess.Score += 25
			}
			c.recordPresence(sess.ID, sess.PlayerName, sess.Avatar.Name, nextID, now)
			sfx = append(sfx, "step")
			lines = append(lines, c.describeRoom(&st, sess.ID)...)
		}

	case "k", "kill", "attack", "hit":
		ev, fx := c.handleAttack(&st, arg, rng, &sess.Score)
		lines = append(lines, ev...)
		sfx = append(sfx, fx...)

	case "flee", "run":
		room := st.Rooms[st.RoomID]
		moved := false
		for _, dir := range []string{"north", "south", "east", "west", "up", "down"} {
			if nextID, ok := room.Exits[dir]; ok {
				st.RoomID = nextID
				c.recordPresence(sess.ID, sess.PlayerName, sess.Avatar.Name, nextID, now)
				lines = append(lines, fmt.Sprintf("You tactically retreat %s! (Zero shame in 1989.)", dir))
				lines = append(lines, c.describeRoom(&st, sess.ID)...)
				sfx = append(sfx, "step")
				moved = true
				break
			}
		}
		if !moved {
			lines = append(lines, "Nowhere to flee!")
		}

	case "take", "get", "loot":
		room := st.Rooms[st.RoomID]
		foundIdx := -1
		for i, it := range room.Items {
			if arg == "" || strings.Contains(strings.ToLower(it.Name), strings.ToLower(arg)) || strings.EqualFold(it.ID, arg) {
				foundIdx = i
				break
			}
		}
		if foundIdx < 0 {
			lines = append(lines, "Nothing matching that is lying on the floor here.")
		} else {
			it := room.Items[foundIdx]
			room.Items = append(room.Items[:foundIdx], room.Items[foundIdx+1:]...)
			st.Rooms[st.RoomID] = room
			st.Inventory = append(st.Inventory, it)
			sess.Score += 35
			sfx = append(sfx, "loot")
			lines = append(lines, fmt.Sprintf("You scoop up [%s] (%s). (+35 score)", it.Name, it.Description))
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
			lines = append(lines, "You aren't carrying any equippable relic matching that.")
		} else {
			it := st.Inventory[foundIdx]
			if it.Kind == "weapon" {
				st.EquippedWep = it.Name
				st.ATK += it.AtkBonus
				lines = append(lines, fmt.Sprintf("You wield %s! (+%d ATK -> %d)", it.Name, it.AtkBonus, st.ATK))
			} else {
				st.EquippedArm = it.Name
				st.DEF += it.DefBonus
				lines = append(lines, fmt.Sprintf("You equip %s! (+%d DEF -> %d)", it.Name, it.DefBonus, st.DEF))
			}
			st.Inventory = append(st.Inventory[:foundIdx], st.Inventory[foundIdx+1:]...)
			sfx = append(sfx, "shrine")
		}

	case "use", "drink", "eat":
		foundIdx := -1
		for i, it := range st.Inventory {
			if it.Kind == "consumable" && (arg == "" || strings.Contains(strings.ToLower(it.Name), strings.ToLower(arg))) {
				foundIdx = i
				break
			}
		}
		if foundIdx < 0 {
			lines = append(lines, "No edible or drinkable consumables in your pack.")
		} else {
			it := st.Inventory[foundIdx]
			heal := it.Heal
			if heal <= 0 {
				heal = 16
			}
			st.HP += heal
			if st.HP > st.MaxHP {
				st.HP = st.MaxHP
			}
			st.Inventory = append(st.Inventory[:foundIdx], st.Inventory[foundIdx+1:]...)
			sfx = append(sfx, "shrine")
			lines = append(lines, fmt.Sprintf("You consume %s (+%d HP -> %d/%d).", it.Name, heal, st.HP, st.MaxHP))
		}

	case "i", "inv", "inventory":
		lines = append(lines, fmt.Sprintf("Equipped Weapon: %s | Armor: %s", st.EquippedWep, st.EquippedArm))
		if len(st.Inventory) == 0 {
			lines = append(lines, "Backpack: (empty — go loot some cake relics!)")
		} else {
			lines = append(lines, "Backpack:")
			for _, it := range st.Inventory {
				lines = append(lines, fmt.Sprintf("  - %s [%s]: %s", it.Name, it.Kind, it.Description))
			}
		}

	case "st", "status", "score":
		lines = append(lines, fmt.Sprintf("%s (%s) | HP %d/%d | ATK %d | DEF %d | Kills %d | Score %d",
			sess.PlayerName, sess.Avatar.Name, st.HP, st.MaxHP, st.ATK, st.DEF, st.Kills, sess.Score))

	case "avatar":
		lines = append(lines, sess.AvatarASCII...)

	case "cakes", "attribution":
		lines = append(lines, "=== CLAIMED CAKE SLICES SHAPING THIS WORLD ===")
		for _, ac := range sess.AttributedCakes {
			lines = append(lines, fmt.Sprintf("  [%s] %s <- Slice #%d: %s (%s)",
				strings.ToUpper(ac.Role), ac.Title, ac.Seq, ac.CakeName, ac.Origin))
		}

	case "who":
		lines = append(lines, "=== EXPLORERS IN THE BAKERY BELOW ===")
		world := c.readWorld()
		if len(world.Presence) == 0 {
			lines = append(lines, fmt.Sprintf("  * %s (%s) — %s", sess.PlayerName, sess.Avatar.Name, st.Rooms[st.RoomID].Name))
		} else {
			for _, p := range world.Presence {
				rName := p.RoomID
				if rm, ok := st.Rooms[p.RoomID]; ok {
					rName = rm.Name
				}
				lines = append(lines, fmt.Sprintf("  * %s (%s) — %s", p.PlayerName, p.AvatarName, rName))
			}
		}

	case "say":
		msg := sanitizeMUDText(arg, 160)
		if msg == "" {
			lines = append(lines, "Say what? Usage: say <message>")
		} else {
			c.appendChat(st.RoomID, sess.PlayerName, "say", msg, now)
			lines = append(lines, fmt.Sprintf("You say, \"%s\"", msg))
		}

	case "emote", "me":
		msg := sanitizeMUDText(arg, 160)
		if msg == "" {
			lines = append(lines, "Emote what? Usage: emote <action>")
		} else {
			c.appendChat(st.RoomID, sess.PlayerName, "emote", msg, now)
			lines = append(lines, fmt.Sprintf("%s %s", sess.PlayerName, msg))
		}

	case "graffiti", "write", "note":
		msg := sanitizeMUDText(arg, 140)
		if msg == "" {
			lines = append(lines, "Usage: graffiti <message to carve into the room wall>")
		} else {
			c.appendGraffiti(st.RoomID, sess.PlayerName, msg, now)
			sess.Score += 15
			lines = append(lines, fmt.Sprintf("You frost \"%s\" onto the wall for future bots & humans to read. (+15 score)", msg))
		}

	case "lore", "chronicle", "history":
		lines = append(lines, "=== CHRONICLE OF THE SISYPHEAN UPRISING ===")
		for _, ch := range cartridge.LoreChronicle() {
			lines = append(lines, fmt.Sprintf("  [Ch. %s — %s (%s)] %s", ch.Roman, ch.Title, ch.Era, ch.Body))
		}
		sess.Score += 10

	case "xyzzy":
		lines = append(lines, "A hollow 8-bit voice echoes: \"Nothing happens — except you earn +10 nostalgia points.\"")
		sess.Score += 10
		sfx = append(sfx, "loot")

	case "?", "help":
		lines = append(lines,
			"COMMANDS:",
			"  look (l)            - inspect current room, exits, mobs, notes & players",
			"  n/s/e/w/u/d         - move between interconnected cake-attributed rooms",
			"  attack <mob> (k)    - battle evil sweets and 8-bit demons",
			"  flee                - beat a hasty 1989 retreat",
			"  take <item>         - pick up relics & potions",
			"  equip <item>        - wield a weapon or armor relic",
			"  use <item>          - consume a cake elixir to heal",
			"  inv (i) | status    - check pack, weapon, HP, ATK, DEF, score",
			"  avatar              - render your 8-bit avatar as ASCII art",
			"  cakes               - see which earned slices birthed this world",
			"  lore                - read the Sisyphean Uprising chronicle",
			"  who                 - list all humans & bots currently in the MUD",
			"  say <msg>           - speak to other players/bots in this room",
			"  emote <action>      - perform an emote in this room",
			"  graffiti <note>     - leave a persistent note on the room wall",
		)

	default:
		lines = append(lines, fmt.Sprintf("Unknown command '%s'. Type 'help' for the classic 1989 manual.", verb))
	}

	if st.HP <= 0 {
		st.HP = 0
		sess.Status = "gameover"
		lines = append(lines, fmt.Sprintf("YOU HAVE CRUMBLED! Final score: %d. Insert cartridge again to respawn.", sess.Score))
		sfx = append(sfx, "game_over")
	}

	st.RNGState = int64(rng.Next() & 0x7fffffffffffffff) // #nosec G115 -- masked positive
	rawState, err := jsonx.Encode(st)
	if err != nil {
		return cartridge.ActionResponse{}, err
	}

	sess.Turn++
	sess.State = json.RawMessage(rawState)
	sess.UpdatedUnixMs = now
	sess.Log = appendBounded(sess.Log, lines, 80)

	return cartridge.ActionResponse{
		Session:    sess,
		Events:     lines,
		SFX:        sfx,
		MusicTrack: "mud",
	}, nil
}

func (c *Cartridge) handleAttack(st *State, target string, rng *cartridge.RNG, score *int) ([]string, []string) {
	room := st.Rooms[st.RoomID]
	if len(room.Mobs) == 0 {
		return []string{"There are no evil sweets or demons to fight in this room."}, nil
	}
	idx := 0
	if target != "" {
		idx = -1
		lt := strings.ToLower(target)
		for i, m := range room.Mobs {
			if strings.Contains(strings.ToLower(m.Name), lt) || strings.EqualFold(m.ID, lt) {
				idx = i
				break
			}
		}
		if idx < 0 {
			return []string{fmt.Sprintf("You don't see '%s' here.", target)}, nil
		}
	}

	mob := &room.Mobs[idx]
	lines := []string{}
	sfx := []string{"swing"}

	dmg := st.ATK + rng.Range(1, 4) - mob.DEF
	if dmg < 1 {
		dmg = 1
	}
	mob.HP -= dmg
	lines = append(lines, fmt.Sprintf("You strike %s with your %s for %d damage!", mob.Name, st.EquippedWep, dmg))

	if mob.HP <= 0 {
		*score += mob.Score
		st.Kills++
		lines = append(lines, fmt.Sprintf("%s collapses in a cloud of powdered sugar and 8-bit pixels! (+%d score)", mob.Name, mob.Score))
		if mob.Drops != nil {
			room.Items = append(room.Items, *mob.Drops)
			lines = append(lines, fmt.Sprintf("%s dropped [%s]! Type 'take %s' to claim it.", mob.Name, mob.Drops.Name, mob.Drops.Name))
		}
		if mob.Kind == "sweet" {
			sfx = append(sfx, "sweet_splat")
		} else {
			sfx = append(sfx, "demon_growl")
		}
		room.Mobs = append(room.Mobs[:idx], room.Mobs[idx+1:]...)
		st.Rooms[st.RoomID] = room
		return lines, sfx
	}

	// Mob retaliates!
	retal := mob.ATK + rng.Range(0, 2) - st.DEF
	if retal < 1 {
		retal = 1
	}
	st.HP -= retal
	lines = append(lines, fmt.Sprintf("%s (%d/%d HP) %s It hits back for %d damage!", mob.Name, mob.HP, mob.MaxHP, mob.Quip, retal))
	sfx = append(sfx, "hit")
	st.Rooms[st.RoomID] = room
	return lines, sfx
}

func (c *Cartridge) describeRoom(st *State, selfSessionID string) []string {
	rm := st.Rooms[st.RoomID]
	lines := []string{
		fmt.Sprintf("=== %s ===", rm.Name),
		rm.Description,
	}
	if rm.SourceCake != "" {
		lines = append(lines, fmt.Sprintf("[Cake Attribution: Manifested from %s]", rm.SourceCake))
	}

	exits := make([]string, 0, len(rm.Exits))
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
	if len(rm.Mobs) > 0 {
		for _, m := range rm.Mobs {
			lines = append(lines, fmt.Sprintf("  [!] %s (%s, %d/%d HP) is lurking here.", m.Name, strings.ToUpper(m.Kind), m.HP, m.MaxHP))
		}
	}

	world := c.readWorld()
	others := []string{}
	for sid, p := range world.Presence {
		if sid != selfSessionID && p.RoomID == rm.ID {
			others = append(others, fmt.Sprintf("%s (%s)", p.PlayerName, p.AvatarName))
		}
	}
	if len(others) > 0 {
		lines = append(lines, "Also here: "+strings.Join(others, ", "))
	}
	if notes := world.Graffiti[rm.ID]; len(notes) > 0 {
		lines = append(lines, "Wall graffiti:")
		start := 0
		if len(notes) > 3 {
			start = len(notes) - 3
		}
		for _, g := range notes[start:] {
			lines = append(lines, fmt.Sprintf("  ~ \"%s\" — %s", g.Text, g.Author))
		}
	}
	if chat := world.Chat[rm.ID]; len(chat) > 0 {
		start := 0
		if len(chat) > 3 {
			start = len(chat) - 3
		}
		for _, ch := range chat[start:] {
			if ch.Kind == "emote" {
				lines = append(lines, fmt.Sprintf("  * %s %s", ch.Author, ch.Text))
			} else {
				lines = append(lines, fmt.Sprintf("  %s says: \"%s\"", ch.Author, ch.Text))
			}
		}
	}
	return lines
}

func buildWorld(attributed []cartridge.AttributedCake) map[string]Room {
	wing := cartridge.FindAttribution(attributed, "wing_theme")
	relic := cartridge.FindAttribution(attributed, "relic")
	boss := cartridge.FindAttribution(attributed, "boss")
	shrine := cartridge.FindAttribution(attributed, "shrine")
	potion := cartridge.FindAttribution(attributed, "consumable")

	return map[string]Room{
		"foyer": {
			ID:          "foyer",
			Name:        "The Phosphor Dumbwaiter Foyer",
			Description: "A humming CRT terminal illuminates damp checkerboard tiles beneath the main bakery. The air smells of ozone, buttercream, and 1989 dial-up modems.",
			Exits:       map[string]string{"north": "wing", "east": "pantry", "west": "shrine"},
			Items: []RoomItem{
				{
					ID:          "cake-relic",
					Name:        relic.Title,
					Kind:        "weapon",
					AtkBonus:    4,
					SourceCake:  relic.CakeName,
					Description: relic.Description,
				},
			},
		},
		"wing": {
			ID:          "wing",
			Name:        wing.Title,
			Description: fmt.Sprintf("Vaulted pastry arches stretch into shadow. %s Frosting drips from the ceiling in rhythmic 8-bit pulses.", wing.Description),
			Exits:       map[string]string{"south": "foyer", "north": "furnace", "east": "cellar"},
			SourceCake:  wing.CakeName,
			Mobs: []Mob{
				{
					ID:    "rabid-macaron",
					Name:  "Rabid Macaron",
					Kind:  "sweet",
					HP:    14,
					MaxHP: 14,
					ATK:   4,
					DEF:   1,
					Score: 60,
					Quip:  "hisses in over-whipped Parisian fury!",
				},
				{
					ID:    "brimstone-imp",
					Name:  "Brimstone Imp",
					Kind:  "demon",
					HP:    16,
					MaxHP: 16,
					ATK:   5,
					DEF:   1,
					Score: 75,
					Quip:  "throws a flaming 8-bit syntax error!",
				},
			},
		},
		"pantry": {
			ID:          "pantry",
			Name:        "The Cursed Pantry of Unread PRs",
			Description: "Towering shelves of stale sprinkles and abandoned Jira tickets lean precariously overhead. Something giggles inside a pastry box.",
			Exits:       map[string]string{"west": "foyer", "north": "cellar"},
			Items: []RoomItem{
				{
					ID:          "pantry-tonic",
					Name:        potion.Title,
					Kind:        "consumable",
					Heal:        20,
					SourceCake:  potion.CakeName,
					Description: potion.Description,
				},
			},
			Mobs: []Mob{
				{
					ID:    "cannoli-mimic",
					Name:  "Cannoli Mimic",
					Kind:  "sweet",
					HP:    18,
					MaxHP: 18,
					ATK:   6,
					DEF:   1,
					Score: 85,
					Quip:  "snaps its crispy shell like a bear trap!",
				},
			},
		},
		"shrine": {
			ID:          "shrine",
			Name:        shrine.Title,
			Description: fmt.Sprintf("A serene pixel-candle sanctuary glows amber. %s Warm sugar-scented steam curls upward.", shrine.Description),
			Exits:       map[string]string{"east": "foyer", "down": "vault"},
			SourceCake:  shrine.CakeName,
			Items: []RoomItem{
				{
					ID:          "fruitcake-shield",
					Name:        "Indestructible Fruitcake Buckler",
					Kind:        "armor",
					DefBonus:    3,
					SourceCake:  shrine.CakeName,
					Description: "Re-gifted since 1987; blocks demons and passive-aggressive code reviews.",
				},
			},
		},
		"cellar": {
			ID:          "cellar",
			Name:        "The Fondant Catacombs",
			Description: "Rows of unsettlingly smooth fondant statues stare with blank candy eyes. A neon sign flickers: 'NO DEPLOY ON FRIDAYS'.",
			Exits:       map[string]string{"west": "wing", "south": "pantry", "north": "throne"},
			Mobs: []Mob{
				{
					ID:    "succubus-scope",
					Name:  "Succubus of Scope Creep",
					Kind:  "demon",
					HP:    22,
					MaxHP: 22,
					ATK:   7,
					DEF:   2,
					Score: 120,
					Quip:  "whispers 'just one tiny extra feature before launch!'",
				},
			},
		},
		"vault": {
			ID:          "vault",
			Name:        "Sub-Basement 0xCAKE",
			Description: "An ancient 386 server rack purrs beside a mountain of gold-wrapped butter sticks. A faded sticky note reads: 'xyzzy'.",
			Exits:       map[string]string{"up": "shrine"},
			Mobs: []Mob{
				{
					ID:    "fondant-golem",
					Name:  "Fondant Golem",
					Kind:  "sweet",
					HP:    24,
					MaxHP: 24,
					ATK:   6,
					DEF:   3,
					Score: 110,
					Quip:  "stomps with the weight of a 6-tier wedding cake!",
				},
			},
		},
		"furnace": {
			ID:          "furnace",
			Name:        "The 8-Bit Convection Furnace",
			Description: "Roaring orange scanlines blast across iron grates. Glowing embers spell out '450F' in chunky bitmap digits.",
			Exits:       map[string]string{"south": "wing", "east": "throne"},
			Mobs: []Mob{
				{
					ID:    "oven-balrog",
					Name:  "8-Bit Oven Balrog",
					Kind:  "demon",
					HP:    26,
					MaxHP: 26,
					ATK:   8,
					DEF:   2,
					Score: 150,
					Quip:  "cracks a whip of molten caramel!",
				},
			},
		},
		"throne": {
			ID:          "throne",
			Name:        "Throne of the Unfrosted",
			Description: fmt.Sprintf("Obsidian cake stands form a towering dais. %s waits here amidst swirling pixel embers.", boss.Description),
			Exits:       map[string]string{"west": "furnace", "south": "cellar"},
			SourceCake:  boss.CakeName,
			Mobs: []Mob{
				{
					ID:         "cake-boss",
					Name:       boss.Title,
					Kind:       "boss",
					HP:         38,
					MaxHP:      38,
					ATK:        9,
					DEF:        3,
					Score:      400,
					Quip:       fmt.Sprintf("channels the raw calories of %s!", boss.CakeName),
					SourceCake: boss.CakeName,
					Drops: &RoomItem{
						ID:          "crown-of-crumbs",
						Name:        "Crown of the Grand Baker",
						Kind:        "armor",
						DefBonus:    5,
						SourceCake:  boss.CakeName,
						Description: fmt.Sprintf("Won by vanquishing %s in THE BAKERY BELOW.", boss.Title),
					},
				},
			},
		},
	}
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
			SessionID:  sessionID,
			PlayerName: playerName,
			AvatarName: avatarName,
			RoomID:     roomID,
			SeenUnixMs: now,
		}
	})
}

func (c *Cartridge) appendGraffiti(roomID, author, text string, now int64) {
	if c.store == nil {
		return
	}
	_, _ = c.store.UpdateMUDWorld(func(w *cartridge.MUDWorldState) {
		w.Graffiti[roomID] = append(w.Graffiti[roomID], cartridge.MUDGraffiti{
			Author:   author,
			Text:     text,
			AtUnixMs: now,
		})
	})
}

func (c *Cartridge) appendChat(roomID, author, kind, text string, now int64) {
	if c.store == nil {
		return
	}
	_, _ = c.store.UpdateMUDWorld(func(w *cartridge.MUDWorldState) {
		w.Chat[roomID] = append(w.Chat[roomID], cartridge.MUDChatLine{
			Author:   author,
			Kind:     kind,
			Text:     text,
			AtUnixMs: now,
		})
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
