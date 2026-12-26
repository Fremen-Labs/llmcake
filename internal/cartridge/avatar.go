package cartridge

import (
	"fmt"
	"strconv"
	"strings"
)

// AvatarProvider supplies available 8-bit avatars to the Cartridge Arcade.
// Future avatar dress-up systems implement this interface to plug directly into
// every registered cartridge with zero engine changes.
type AvatarProvider interface {
	DefaultAvatar() AvatarSpec
	Presets() []AvatarSpec
	GetAvatar(id string) (AvatarSpec, bool)
}

// BuiltinAvatarProvider provides the starter 12x12 8-bit pixel avatars.
type BuiltinAvatarProvider struct {
	presets []AvatarSpec
}

// NewBuiltinAvatarProvider returns the default starter avatar presets.
func NewBuiltinAvatarProvider() *BuiltinAvatarProvider {
	return &BuiltinAvatarProvider{
		presets: []AvatarSpec{
			{
				Version:   1,
				ID:        "baker-knight",
				Name:      "Sir Crumbalot",
				Title:     "Baker-Knight of the 8-Bit Oven",
				Headgear:  "Steel Whisk Helm",
				Accessory: "Frosted Broadspatula",
				Palette: map[string]string{
					"H": "#ffd24d",
					"W": "#ffffff",
					"S": "#ffdbb4",
					"E": "#2a1b2e",
					"A": "#57d2ff",
					"P": "#ff4d8d",
					"B": "#6b4a2e",
				},
				Grid: []string{
					"....HHHH....",
					"...WWWWWW...",
					"..WWEEEEWW..",
					"..WSSESSEW..",
					"..WSSSSSSW..",
					"...EEWWEE...",
					"..PAAAAAAP..",
					".PPAAHHAAWW.",
					".P.AAAAAA.W.",
					"...AA..AA...",
					"..BB....BB..",
					"..BB....BB..",
				},
			},
			{
				Version:   1,
				ID:        "frosting-mage",
				Name:      "Glaze Gandalf",
				Title:     "Archmage of Buttercream",
				Headgear:  "Pointed Piping Hat",
				Accessory: "Sprinkle Staff",
				Palette: map[string]string{
					"H": "#ff4d8d",
					"G": "#ffc82c",
					"S": "#ffe0bd",
					"E": "#2a1b2e",
					"R": "#7c3aed",
					"C": "#2ec4ff",
					"W": "#ffffff",
				},
				Grid: []string{
					".....HH.....",
					"....HGGH....",
					"...HHHHHH...",
					"..HHHHHHHH..",
					"...SESESS...",
					"...WWWWWW...",
					"..RRRRRRR.C.",
					".RRRGRRRRRW.",
					".RR.RRRR..W.",
					"...RRRRRR...",
					"..EE....EE..",
					"..EE....EE..",
				},
			},
			{
				Version:   1,
				ID:        "sprinkle-rogue",
				Name:      "Nibble Shadow",
				Title:     "Midnight Crumb Thief",
				Headgear:  "Espresso Hood",
				Accessory: "Dual Cake Forks",
				Palette: map[string]string{
					"K": "#2a1b2e",
					"M": "#4f3757",
					"S": "#f4c9a0",
					"E": "#57d2ff",
					"G": "#ffc82c",
					"R": "#ff4d8d",
					"W": "#e2e8f0",
				},
				Grid: []string{
					"...KKKKKK...",
					"..KMMMMMMK..",
					"..KMESSEMK..",
					"..KMSSSSMK..",
					"...RRRRRR...",
					"..WMMMMMMW..",
					".W.MMGGMM.W.",
					"...MMMMMM...",
					"...MM..MM...",
					"..KK....KK..",
					"..KK....KK..",
					"............",
				},
			},
			{
				Version:   1,
				ID:        "cyber-pastry",
				Name:      "BYTE-CAKE 9000",
				Title:     "Sentient 1994 Mainframe Tart",
				Headgear:  "CRT Antenna",
				Accessory: "Floppy Disk Shield",
				Palette: map[string]string{
					"A": "#2ec4ff",
					"C": "#94a3b8",
					"D": "#334155",
					"G": "#4ade80",
					"P": "#ff4d8d",
					"Y": "#ffc82c",
				},
				Grid: []string{
					".....AA.....",
					"....A..A....",
					"..CCCCCCCC..",
					".CDGGGGGGDC.",
					".CDGAGGAGDC.",
					".CDGGGGGGDC.",
					"..CCCCCCCC..",
					".CCCPPPPYCC.",
					".C.CCCCCC.C.",
					"...CC..CC...",
					"..DD....DD..",
					"..DD....DD..",
				},
			},
		},
	}
}

// DefaultAvatar returns the primary starter avatar.
func (p *BuiltinAvatarProvider) DefaultAvatar() AvatarSpec {
	return cloneAvatar(p.presets[0])
}

// Presets returns all built-in starter avatars.
func (p *BuiltinAvatarProvider) Presets() []AvatarSpec {
	out := make([]AvatarSpec, len(p.presets))
	for i, a := range p.presets {
		out[i] = cloneAvatar(a)
	}
	return out
}

// GetAvatar looks up a built-in avatar by ID.
func (p *BuiltinAvatarProvider) GetAvatar(id string) (AvatarSpec, bool) {
	for _, a := range p.presets {
		if a.ID == id {
			return cloneAvatar(a), true
		}
	}
	return AvatarSpec{}, false
}

func cloneAvatar(a AvatarSpec) AvatarSpec {
	pal := make(map[string]string, len(a.Palette))
	for k, v := range a.Palette {
		pal[k] = v
	}
	grid := make([]string, len(a.Grid))
	copy(grid, a.Grid)
	a.Palette = pal
	a.Grid = grid
	return a
}

// NormalizeAvatar validates and sanitizes an incoming AvatarSpec, falling back
// to the provider's preset or default avatar when fields are omitted or invalid.
func NormalizeAvatar(in *AvatarSpec, provider AvatarProvider) AvatarSpec {
	if provider == nil {
		provider = NewBuiltinAvatarProvider()
	}
	base := provider.DefaultAvatar()
	if in == nil {
		return base
	}
	if in.ID != "" {
		if preset, ok := provider.GetAvatar(strings.TrimSpace(in.ID)); ok && len(in.Grid) == 0 {
			base = preset
		}
	}
	out := cloneAvatar(base)
	if in.Version > 0 {
		out.Version = in.Version
	}
	if id := cleanLabel(in.ID, 48); id != "" {
		out.ID = id
	}
	if name := cleanLabel(in.Name, 40); name != "" {
		out.Name = name
	}
	if title := cleanLabel(in.Title, 64); title != "" {
		out.Title = title
	}
	if headgear := cleanLabel(in.Headgear, 40); headgear != "" {
		out.Headgear = headgear
	}
	if acc := cleanLabel(in.Accessory, 40); acc != "" {
		out.Accessory = acc
	}
	if len(in.Grid) >= 4 && len(in.Grid) <= 16 {
		validGrid := make([]string, 0, len(in.Grid))
		width := 0
		for _, row := range in.Grid {
			if len(row) > 16 {
				row = row[:16]
			}
			if len(row) > width {
				width = len(row)
			}
			validGrid = append(validGrid, row)
		}
		if width >= 4 {
			for i, row := range validGrid {
				if len(row) < width {
					validGrid[i] = row + strings.Repeat(".", width-len(row))
				}
			}
			out.Grid = validGrid
		}
	}
	if len(in.Palette) > 0 {
		pal := make(map[string]string, len(in.Palette))
		for k, v := range in.Palette {
			if len(k) != 1 || k == "." || k == " " {
				continue
			}
			if isHexColor(v) {
				pal[k] = strings.ToLower(v)
			}
		}
		if len(pal) > 0 {
			out.Palette = pal
		}
	}
	return out
}

func cleanLabel(s string, maxLen int) string {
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

func isHexColor(s string) bool {
	if len(s) != 7 || s[0] != '#' {
		return false
	}
	for i := 1; i < 7; i++ {
		c := s[i]
		isDigit := c >= '0' && c <= '9'
		isLower := c >= 'a' && c <= 'f'
		isUpper := c >= 'A' && c <= 'F'
		if !isDigit && !isLower && !isUpper {
			return false
		}
	}
	return true
}

// RenderASCII turns any 8-bit AvatarSpec pixel grid into crisp 80s/90s
// terminal-ready ASCII art framed with the avatar's name, title, and gear.
func RenderASCII(avatar AvatarSpec) []string {
	avatar = NormalizeAvatar(&avatar, nil)
	const ramp = "@#%*+=-:."

	gridWidth := 0
	for _, row := range avatar.Grid {
		if len(row) > gridWidth {
			gridWidth = len(row)
		}
	}
	artWidth := gridWidth * 2
	if artWidth < 24 {
		artWidth = 24
	}
	innerWidth := artWidth + 2
	if len(avatar.Name)+4 > innerWidth {
		innerWidth = len(avatar.Name) + 4
	}
	if len(avatar.Title)+4 > innerWidth {
		innerWidth = len(avatar.Title) + 4
	}
	if innerWidth > 46 {
		innerWidth = 46
	}

	border := "+" + strings.Repeat("-", innerWidth) + "+"
	lines := make([]string, 0, len(avatar.Grid)+7)
	lines = append(lines, border)
	lines = append(lines, "|"+centerPad(strings.ToUpper(avatar.Name), innerWidth)+"|")
	if avatar.Title != "" {
		lines = append(lines, "|"+centerPad(avatar.Title, innerWidth)+"|")
	}
	lines = append(lines, border)

	for _, row := range avatar.Grid {
		var sb strings.Builder
		for i := 0; i < len(row); i++ {
			ch := row[i : i+1]
			if ch == "." || ch == " " {
				sb.WriteString("  ")
				continue
			}
			glyph := asciiGlyphForPixel(ch, avatar.Palette[ch], ramp)
			sb.WriteByte(glyph)
			sb.WriteByte(glyph)
		}
		lines = append(lines, "|"+centerPad(sb.String(), innerWidth)+"|")
	}

	lines = append(lines, border)
	if avatar.Headgear != "" {
		lines = append(lines, "|"+leftPad(fmt.Sprintf(" HELM: %s", avatar.Headgear), innerWidth)+"|")
	}
	if avatar.Accessory != "" {
		lines = append(lines, "|"+leftPad(fmt.Sprintf(" GEAR: %s", avatar.Accessory), innerWidth)+"|")
	}
	lines = append(lines, border)
	return lines
}

func asciiGlyphForPixel(key, hexColor, ramp string) byte {
	if isHexColor(hexColor) {
		r, errR := strconv.ParseInt(hexColor[1:3], 16, 64)
		g, errG := strconv.ParseInt(hexColor[3:5], 16, 64)
		b, errB := strconv.ParseInt(hexColor[5:7], 16, 64)
		if errR == nil && errG == nil && errB == nil {
			lum := (299*r + 587*g + 114*b) / 1000
			idx := int((lum * int64(len(ramp)-1)) / 255)
			if idx < 0 {
				idx = 0
			}
			if idx >= len(ramp) {
				idx = len(ramp) - 1
			}
			return ramp[idx]
		}
	}
	idx := int(key[0]) % (len(ramp) - 2)
	return ramp[idx]
}

func centerPad(s string, width int) string {
	if len(s) >= width {
		return s[:width]
	}
	pad := width - len(s)
	left := pad / 2
	right := pad - left
	return strings.Repeat(" ", left) + s + strings.Repeat(" ", right)
}

func leftPad(s string, width int) string {
	if len(s) >= width {
		return s[:width]
	}
	return s + strings.Repeat(" ", width-len(s))
}
