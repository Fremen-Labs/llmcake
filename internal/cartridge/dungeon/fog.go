package dungeon

// FogTile is the grid value sent for tiles the player has neither explored nor seen.
const FogTile = " "

func tileKnown(st *State, x, y int) bool {
	if y < 0 || x < 0 {
		return false
	}
	if y < len(st.Explored) && x < len(st.Explored[y]) && st.Explored[y][x] == '1' {
		return true
	}
	if y < len(st.Visible) && x < len(st.Visible[y]) && st.Visible[y][x] == '1' {
		return true
	}
	return false
}

// MaskFog returns a copy of st safe to send to a player: tiles that are neither
// explored nor currently visible become FogTile, and monsters, notes, secrets,
// telegraphs, and feature coordinates on those tiles are removed. st is not modified.
func MaskFog(st State) State {
	out := st
	out.Grid = make([]string, len(st.Grid))
	for y, row := range st.Grid {
		b := []byte(row)
		for x := range b {
			if !tileKnown(&st, x, y) {
				b[x] = ' '
			}
		}
		out.Grid[y] = string(b)
	}
	if st.Explored != nil {
		out.Explored = append([]string(nil), st.Explored...)
	}
	if st.Visible != nil {
		out.Visible = append([]string(nil), st.Visible...)
	}

	enemies := make([]Enemy, 0, len(st.Enemies))
	for _, e := range st.Enemies {
		if tileKnown(&st, e.X, e.Y) {
			enemies = append(enemies, e)
		}
	}
	out.Enemies = enemies

	if st.ActivePuzzle != nil && !tileKnown(&st, st.ActivePuzzle.X, st.ActivePuzzle.Y) {
		out.ActivePuzzle = nil
	}
	if (st.StairsX != 0 || st.StairsY != 0) && !tileKnown(&st, st.StairsX, st.StairsY) {
		out.StairsX, out.StairsY = 0, 0
	}
	if (st.MerchantX != 0 || st.MerchantY != 0) && !tileKnown(&st, st.MerchantX, st.MerchantY) {
		out.MerchantX, out.MerchantY = 0, 0
		out.MerchantStock = nil
	}
	if st.RevealedSecrets != nil {
		secrets := make([]TilePos, 0, len(st.RevealedSecrets))
		for _, p := range st.RevealedSecrets {
			if tileKnown(&st, p.X, p.Y) {
				secrets = append(secrets, p)
			}
		}
		out.RevealedSecrets = secrets
	}
	if st.FloorNotes != nil {
		notes := st.FloorNotes[:0:0]
		for _, n := range st.FloorNotes {
			if tileKnown(&st, n.X, n.Y) {
				notes = append(notes, n)
			}
		}
		out.FloorNotes = notes
	}
	if st.LastEffects != nil {
		fx := st.LastEffects[:0:0]
		for _, f := range st.LastEffects {
			if tileKnown(&st, f.X, f.Y) {
				fx = append(fx, f)
			}
		}
		out.LastEffects = fx
	}
	if st.Telegraphs != nil {
		tgs := make([]Telegraph, 0, len(st.Telegraphs))
		for _, tg := range st.Telegraphs {
			kept := tg
			tiles := make([]TilePos, 0, len(tg.Tiles))
			for _, p := range tg.Tiles {
				if tileKnown(&st, p.X, p.Y) {
					tiles = append(tiles, p)
				}
			}
			if len(tiles) == 0 {
				continue
			}
			kept.Tiles = tiles
			tgs = append(tgs, kept)
		}
		out.Telegraphs = tgs
	}
	return out
}
