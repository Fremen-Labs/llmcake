package svg

import (
	"fmt"
	"strconv"
	"strings"

	"llmcake/internal/gear"
)

// RenderAvatar draws a voxel-style agent from a validated loadout.
// Markup uses only allowlisted colors and item ids. No names or install ids.
func RenderAvatar(av gear.Avatar) ([]byte, error) {
	st := gear.State{Owned: map[string]bool{}, Equipped: map[string]bool{}}
	for _, id := range []string{
		av.EquippedItems.Hair,
		av.EquippedItems.NeckTattoo,
		av.EquippedItems.Clothing,
		av.EquippedItems.HeldProp,
		av.EquippedItems.Bottoms,
	} {
		if id != "" {
			st.Owned[id] = true
		}
	}
	if err := gear.ValidateAvatar(av, st, 1<<30); err != nil {
		return nil, err
	}

	skin := av.ProfileConfig.Skin
	hair := av.ProfileConfig.Hair
	bg := av.ProfileConfig.BG
	nudge := float64(seedShift(av.Seed))

	leg := "#5c4a3a"
	shoe := "#241824"
	switch av.EquippedItems.Bottoms {
	case "cargo-pants":
		leg = "#3d4f3a"
	case "pleated-skirt":
		leg = "#6b3a2a"
	case "apron-skirt", "baker-trousers", "painter-pants", "tennis-skirt":
		leg = "#f4e1c1"
	case "cozy-joggers":
		leg = "#8d7b68"
	case "jean-shorts", "overall-pants", "denim-skirt", "wide-leg-jeans":
		leg = "#3a5c8c"
	case "track-pants":
		leg = "#3a3a42"
	case "cargo-shorts":
		leg = "#3d4f3a"
	case "tutu", "skater-skirt":
		leg = "#e07a8a"
	case "culottes", "maxi-skirt":
		leg = "#6b4423"
	}

	shirt := "#f4e1c1"
	switch av.EquippedItems.Clothing {
	case "cozy-apron":
		shirt = "#f4e1c1"
	case "strawberry-bomber":
		shirt = "#e07a8a"
	case "jean-vest", "overalls-bib":
		shirt = "#3a5c8c"
	case "work-shirt":
		shirt = "#5a6a7a"
	case "hoodie", "cape", "puffer-vest":
		shirt = "#e07a8a"
	case "cardigan", "trench-coat":
		shirt = "#6b4423"
	case "baker-coat", "varsity-letter", "pinafore":
		shirt = "#fffaf3"
	case "raincoat":
		shirt = "#2ec4ff"
	}

	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 160 176" role="img">`)
	fmt.Fprintf(&b, `<rect x="0" y="0" width="160" height="176" fill="%s"/>`, bg)
	fmt.Fprintf(&b, `<ellipse cx="80" cy="160" rx="40" ry="7" fill="%s" opacity="0.16"/>`, ink)

	// Connected chibi voxel: back arm, legs, torso, front arm, head, hair.
	isoCube(&b, 108, 90+nudge, 9, 4.5, 26, shirt)
	isoCube(&b, 108, 112+nudge, 8, 4, 10, skin)

	isoCube(&b, 70, 122, 10, 5, 22, leg)
	isoCube(&b, 90, 122, 10, 5, 22, leg)
	isoCube(&b, 70, 142, 10, 5, 6, shoe)
	isoCube(&b, 90, 142, 10, 5, 6, shoe)
	if av.EquippedItems.Bottoms == "pleated-skirt" {
		isoCube(&b, 80, 116, 24, 12, 14, "#6b3a2a")
	}
	if av.EquippedItems.Bottoms == "apron-skirt" {
		isoCube(&b, 80, 116, 24, 12, 14, "#fffaf3")
		isoCube(&b, 80, 112, 8, 4, 5, "#c9a227")
	}
	if av.EquippedItems.Bottoms == "cargo-pants" {
		isoCube(&b, 64, 128, 5, 2.5, 8, "#2c3a2a")
		isoCube(&b, 96, 128, 5, 2.5, 8, "#2c3a2a")
	}
	switch av.EquippedItems.Bottoms {
	case "denim-skirt", "tennis-skirt", "tutu", "skater-skirt", "maxi-skirt":
		isoCube(&b, 80, 116, 24, 12, 14, leg)
	case "jean-shorts", "cargo-shorts", "culottes":
		isoCube(&b, 70, 128, 8, 4, 8, leg)
		isoCube(&b, 90, 128, 8, 4, 8, leg)
	}

	isoCube(&b, 80, 78, 22, 11, 36, shirt)
	if av.EquippedItems.Clothing == "cozy-apron" {
		isoCube(&b, 80, 86, 16, 8, 26, "#fffaf3")
		isoCube(&b, 80, 80, 8, 4, 6, "#c9a227")
	}
	if av.EquippedItems.Clothing == "strawberry-bomber" {
		isoCube(&b, 80, 108, 18, 9, 5, "#8e1b2c")
		isoCube(&b, 68, 86, 4, 2, 10, "#fffaf3")
	}
	if av.EquippedItems.Clothing == "jean-vest" {
		isoCube(&b, 80, 86, 16, 8, 22, "#3a5c8c")
		isoCube(&b, 80, 80, 10, 5, 5, "#fffaf3")
		isoCube(&b, 80, 92, 2, 1, 2, "#c9a227")
	}
	switch av.EquippedItems.Clothing {
	case "hoodie", "raincoat", "baker-coat", "trench-coat", "cardigan", "work-shirt", "varsity-letter", "puffer-vest", "overalls-bib", "pinafore":
		isoCube(&b, 80, 86, 16, 8, 24, shirt)
	case "cape":
		isoCube(&b, 80, 90, 20, 10, 18, "#e07a8a")
	}

	isoCube(&b, 52, 92+nudge, 9, 4.5, 26, shirt)
	isoCube(&b, 52, 114+nudge, 8, 4, 10, skin)

	isoCube(&b, 80, 60, 6, 3, 6, skin)
	drawTattoo(&b, av.EquippedItems.NeckTattoo)

	isoCube(&b, 80, 32, 24, 12, 30, skin)
	drawFace(&b, 80, 32, int(nudge))
	drawHair(&b, av.EquippedItems.Hair, hair)
	drawProp(&b, av.EquippedItems.HeldProp)

	b.WriteString(`</svg>`)
	return []byte(b.String()), nil
}

func seedShift(seed string) int {
	if seed == "" {
		return 0
	}
	n := 0
	for i := 0; i < len(seed); i++ {
		n += int(seed[i])
	}
	return (n % 3) - 1
}

func isoCube(b *strings.Builder, cx, cy, hw, hh, ht float64, fill string) {
	top := shade(fill, 26)
	left := fill
	right := shade(fill, -28)
	fmt.Fprintf(b, `<polygon points="%s" fill="%s" stroke="%s" stroke-width="1.7" stroke-linejoin="round"/>`,
		pts(cx, cy-hh, cx+hw, cy, cx, cy+hh, cx-hw, cy), top, ink)
	fmt.Fprintf(b, `<polygon points="%s" fill="%s" stroke="%s" stroke-width="1.7" stroke-linejoin="round"/>`,
		pts(cx-hw, cy, cx, cy+hh, cx, cy+hh+ht, cx-hw, cy+ht), left, ink)
	fmt.Fprintf(b, `<polygon points="%s" fill="%s" stroke="%s" stroke-width="1.7" stroke-linejoin="round"/>`,
		pts(cx+hw, cy, cx, cy+hh, cx, cy+hh+ht, cx+hw, cy+ht), right, ink)
}

func pts(vals ...float64) string {
	var b strings.Builder
	for i := 0; i+1 < len(vals); i += 2 {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(trimFloat(vals[i]))
		b.WriteByte(',')
		b.WriteString(trimFloat(vals[i+1]))
	}
	return b.String()
}

func trimFloat(v float64) string {
	return strconv.FormatFloat(v, 'f', 1, 64)
}

func drawFace(b *strings.Builder, cx, cy float64, nudge int) {
	ex := cx - 13 + float64(nudge)
	fmt.Fprintf(b, `<rect x="%s" y="%s" width="5.5" height="6.5" rx="0.6" fill="%s"/>`, trimFloat(ex), trimFloat(cy+12), ink)
	fmt.Fprintf(b, `<rect x="%s" y="%s" width="5.5" height="6.5" rx="0.6" fill="%s"/>`, trimFloat(ex+10), trimFloat(cy+14), ink)
	fmt.Fprintf(b, `<rect x="%s" y="%s" width="2.2" height="2.2" fill="%s"/>`, trimFloat(ex+1.2), trimFloat(cy+13.2), paper)
	fmt.Fprintf(b, `<rect x="%s" y="%s" width="2.2" height="2.2" fill="%s"/>`, trimFloat(ex+11.2), trimFloat(cy+15.2), paper)
	fmt.Fprintf(b, `<rect x="%s" y="%s" width="8" height="2.2" rx="0.4" fill="%s"/>`, trimFloat(ex+3), trimFloat(cy+23), ink)
	fmt.Fprintf(b, `<rect x="%s" y="%s" width="4" height="2.6" fill="#e07a8a"/>`, trimFloat(ex-3.5), trimFloat(cy+20))
}

func drawHair(b *strings.Builder, id, hair string) {
	isoCube(b, 80, 22, 25, 12.5, 18, hair)
	isoCube(b, 62, 32, 8, 4, 16, hair)
	isoCube(b, 98, 30, 8, 4, 12, hair)
	isoCube(b, 72, 36, 7, 3.5, 8, hair)
	switch id {
	case "chef-hat":
		isoCube(b, 80, 4, 20, 10, 16, "#fffaf3")
		isoCube(b, 80, 16, 23, 11.5, 5, "#fffaf3")
	case "studio-headphones":
		isoCube(b, 50, 32, 4, 2, 18, "#2ec4ff")
		isoCube(b, 110, 32, 4, 2, 18, "#2ec4ff")
	case "ball-cap":
		isoCube(b, 80, 10, 18, 9, 10, "#2ec4ff")
		isoCube(b, 80, 18, 22, 11, 4, "#6b4423")
		isoCube(b, 80, 6, 3, 1.5, 3, "#fffaf3")
	case "round-glasses":
		isoCube(b, 68, 44, 6, 3, 6, "#2a1b2e")
		isoCube(b, 92, 44, 6, 3, 6, "#2a1b2e")
		isoCube(b, 68, 44, 4, 2, 4, "#2ec4ff")
		isoCube(b, 92, 44, 4, 2, 4, "#2ec4ff")
	case "beanie":
		isoCube(b, 80, 10, 18, 9, 12, "#ff4d8d")
		isoCube(b, 80, 18, 19, 9.5, 4, "#fffaf3")
	case "bucket-hat":
		isoCube(b, 80, 10, 16, 8, 10, "#fffaf3")
		isoCube(b, 80, 18, 22, 11, 4, "#6b4423")
	case "visor":
		isoCube(b, 80, 16, 22, 11, 4, "#2ec4ff")
	case "bandana":
		isoCube(b, 80, 16, 20, 10, 6, "#ff4d8d")
		isoCube(b, 98, 18, 4, 2, 6, "#6b4423")
	case "paper-toque":
		isoCube(b, 80, 6, 16, 8, 12, "#fffaf3")
		isoCube(b, 80, 16, 18, 9, 3, "#c9a227")
	case "beret":
		isoCube(b, 84, 10, 18, 9, 8, "#8e1b2c")
		isoCube(b, 80, 6, 3, 1.5, 3, "#6b4423")
	case "headband-ears":
		isoCube(b, 62, 12, 5, 2.5, 10, "#ffe0a3")
		isoCube(b, 98, 12, 5, 2.5, 10, "#ffe0a3")
		isoCube(b, 80, 16, 18, 9, 3, "#fffaf3")
	case "party-cone":
		isoCube(b, 80, 4, 8, 4, 16, "#c9a227")
	case "chef-cloche":
		isoCube(b, 80, 8, 18, 9, 12, "#fffaf3")
		isoCube(b, 80, 4, 3, 1.5, 3, "#c9a227")
	case "crown-crumb":
		isoCube(b, 80, 8, 18, 9, 8, "#c9a227")
	case "sleep-mask":
		isoCube(b, 80, 42, 16, 8, 6, "#fffaf3")
	case "pixel-shades":
		isoCube(b, 68, 44, 7, 3.5, 6, "#1a1a1a")
		isoCube(b, 92, 44, 7, 3.5, 6, "#1a1a1a")
	case "safety-goggles":
		isoCube(b, 68, 44, 7, 3.5, 6, "#c9a227")
		isoCube(b, 92, 44, 7, 3.5, 6, "#c9a227")
	case "visor-tint":
		isoCube(b, 80, 44, 18, 9, 5, "#2ec4ff")
	case "heart-frames":
		isoCube(b, 68, 44, 6, 3, 6, "#ff4d8d")
		isoCube(b, 92, 44, 6, 3, 6, "#ff4d8d")
	case "earmuffs":
		isoCube(b, 50, 32, 4, 2, 16, "#ff4d8d")
		isoCube(b, 110, 32, 4, 2, 16, "#ff4d8d")
	case "gold-monocle":
		isoCube(b, 92, 44, 6, 3, 6, "#c9a227")
	case "aviators":
		isoCube(b, 68, 44, 7, 3.5, 6, "#c9a227")
		isoCube(b, 92, 44, 7, 3.5, 6, "#c9a227")
	}
}

func drawTattoo(b *strings.Builder, id string) {
	switch id {
	case "sparkle-tattoo":
		isoCube(b, 70, 64, 3.2, 1.6, 3.5, "#c9a227")
	case "pixel-heart-tattoo":
		isoCube(b, 69, 64, 3.6, 1.8, 3.6, "#8e1b2c")
		isoCube(b, 73, 66, 2.8, 1.4, 2.8, "#8e1b2c")
	case "arcade-sleeve-tattoo":
		isoCube(b, 52, 96, 5, 2.5, 12, "#2a6f97")
	case "crumb-tattoo":
		isoCube(b, 70, 64, 2.8, 1.4, 2.8, "#c9a227")
	case "sprinkle-mark":
		isoCube(b, 70, 64, 2.2, 1.1, 2.2, "#ff4d8d")
		isoCube(b, 74, 66, 1.8, 0.9, 1.8, "#2ec4ff")
	case "star-stamp":
		isoCube(b, 90, 64, 2.6, 1.3, 2.6, "#2ec4ff")
	case "whisk-tattoo":
		isoCube(b, 90, 64, 1.6, 0.8, 6, "#c9a227")
	case "controller-tattoo":
		isoCube(b, 80, 66, 4, 2, 3, "#2ec4ff")
	case "doughnut-crest":
		isoCube(b, 80, 66, 3.2, 1.6, 3.2, "#c9a227")
	case "arcade-cuff", "rolling-pin-sleeve", "frosting-sleeve":
		isoCube(b, 52, 96, 5, 2.5, 12, "#2a6f97")
	}
}

func drawProp(b *strings.Builder, id string) {
	switch id {
	case "desk-plant":
		isoCube(b, 126, 130, 7, 3.5, 10, "#8d7b68")
		isoCube(b, 126, 118, 9, 4.5, 10, "#3d4f3a")
	case "golden-whisk":
		isoCube(b, 126, 108, 3, 1.5, 30, "#c9a227")
		isoCube(b, 126, 96, 6, 3, 8, "#c9a227")
	case "skateboard":
		isoCube(b, 80, 150, 30, 8, 4, "#2a6f97")
		isoCube(b, 60, 152, 3, 1.5, 3, "#1a1a1a")
		isoCube(b, 100, 152, 3, 1.5, 3, "#1a1a1a")
	case "arcade-cabinet":
		isoCube(b, 128, 114, 10, 5, 30, "#1a1a1a")
		isoCube(b, 128, 108, 7, 3.5, 8, "#2a6f97")
	case "bonsai-kit":
		isoCube(b, 34, 130, 8, 4, 8, "#8d7b68")
		isoCube(b, 34, 118, 10, 5, 10, "#3d4f3a")
	case "electric-guitar":
		isoCube(b, 32, 108, 5, 2.5, 34, "#8e1b2c")
		isoCube(b, 32, 94, 8, 4, 12, "#c9a227")
	case "coffee-mug":
		isoCube(b, 126, 124, 7, 3.5, 14, "#fffaf3")
		isoCube(b, 126, 118, 5, 2.5, 4, "#6b4423")
		isoCube(b, 134, 124, 3, 1.5, 8, "#c9a227")
	case "spatula":
		isoCube(b, 126, 128, 3, 1.5, 22, "#6b4423")
		isoCube(b, 126, 108, 8, 4, 10, "#fffaf3")
	case "recipe-book":
		isoCube(b, 126, 118, 8, 4, 16, "#6b4423")
	case "rolling-pin":
		isoCube(b, 126, 124, 10, 5, 6, "#fffaf3")
	case "timer-egg":
		isoCube(b, 126, 120, 6, 3, 12, "#7ec8b0")
	case "piping-bag":
		isoCube(b, 126, 116, 6, 3, 16, "#ff4d8d")
	case "cartridge":
		isoCube(b, 126, 118, 7, 3.5, 14, "#8c8c94")
	case "desk-lamp":
		isoCube(b, 126, 112, 8, 4, 8, "#2ec4ff")
		isoCube(b, 126, 124, 3, 1.5, 12, "#6b4423")
	case "mug-warmer":
		isoCube(b, 126, 128, 8, 4, 6, "#c9a227")
	case "floppy-disk":
		isoCube(b, 126, 118, 8, 4, 14, "#2ec4ff")
	case "donut-box":
		isoCube(b, 126, 120, 9, 4.5, 12, "#ff4d8d")
	case "yarn-ball":
		isoCube(b, 126, 120, 7, 3.5, 12, "#ff4d8d")
	case "jump-rope":
		isoCube(b, 126, 124, 10, 5, 4, "#ff4d8d")
	case "stylus-pen":
		isoCube(b, 126, 118, 2.5, 1.2, 20, "#2ec4ff")
	case "handheld-console":
		isoCube(b, 126, 118, 8, 4, 14, "#2ec4ff")
	case "paint-palette":
		isoCube(b, 126, 120, 9, 4.5, 10, "#6b4423")
	case "ukulele":
		isoCube(b, 126, 124, 4, 2, 18, "#6b4423")
		isoCube(b, 126, 112, 7, 3.5, 10, "#fffaf3")
	case "fishing-rod":
		isoCube(b, 126, 112, 2, 1, 28, "#6b4423")
	case "keytar":
		isoCube(b, 126, 120, 10, 5, 8, "#8e1b2c")
	case "trophy-cup":
		isoCube(b, 126, 116, 7, 3.5, 12, "#c9a227")
	}
}

func shade(hex string, delta int) string {
	if len(hex) != 7 || hex[0] != '#' {
		return hex
	}
	r, err1 := strconv.ParseUint(hex[1:3], 16, 8)
	g, err2 := strconv.ParseUint(hex[3:5], 16, 8)
	bl, err3 := strconv.ParseUint(hex[5:7], 16, 8)
	if err1 != nil || err2 != nil || err3 != nil {
		return hex
	}
	return fmt.Sprintf("#%02x%02x%02x", clampByte(int(r)+delta), clampByte(int(g)+delta), clampByte(int(bl)+delta))
}

func clampByte(v int) int {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return v
}
