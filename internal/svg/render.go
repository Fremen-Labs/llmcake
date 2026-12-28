// Package svg draws one local cake sticker from catalog fields.
// The drawing uses enum values and validated hex colors. Names and descriptions are not written into the markup.
package svg

import (
	"fmt"
	"strings"

	"llmcake/internal/catalog"
)

const (
	ink   = "#241824"
	paper = "#fffaf3"
	grid  = 16
	scale = 8
)

type board struct {
	cell [grid][grid]string
}

type ramp struct {
	base, light, dark string
}

// Render returns a standalone SVG document for the cake.
func Render(c catalog.Cake) ([]byte, error) {
	if err := catalog.Validate(&c); err != nil {
		return nil, err
	}
	var pic board
	stamp(&pic, sprite(c), palette(c))
	details(&pic, c)
	pic.outline()
	return pic.svg(), nil
}

func sprite(c catalog.Cake) []string {
	switch c.Shape {
	case "square":
		return squareSprite
	case "log":
		return logSprite
	case "ring":
		return ringSprite
	case "loaf":
		return loafSprite
	default:
		if c.Topping == "meringue" {
			return alaskaSprite
		}
		switch bands(c.Layers) {
		case 1:
			return round1Sprite
		case 2:
			return round2Sprite
		default:
			return round3Sprite
		}
	}
}

func palette(c catalog.Cake) map[byte]string {
	crumb := rampOf(c.Colors.Crumb)
	frost := rampOf(c.Colors.Frosting)
	fill := rampOf(c.Colors.Filling)
	if (c.Frosting == "none" || c.Frosting == "naked" || c.Frosting == "dusting") && c.Topping != "meringue" {
		frost = crumb
	}
	fillKey := fill.base
	if c.Filling == "none" {
		fillKey = crumb.dark
	}
	return map[byte]string{
		'o': ink,
		'c': crumb.base,
		'C': crumb.light,
		'd': crumb.dark,
		'f': frost.base,
		'F': frost.light,
		'g': frost.dark,
		'i': fillKey,
		'a': c.Colors.Accent,
		'w': tone(frost.light, 24),
	}
}

func stamp(p *board, rows []string, pal map[byte]string) {
	for y, row := range rows {
		for x := 0; x < len(row) && x < grid; x++ {
			ch := row[x]
			if ch == '.' || ch == ' ' {
				continue
			}
			if color, ok := pal[ch]; ok {
				p.set(x, y, color)
			}
		}
	}
}

func details(p *board, c catalog.Cake) {
	crumb := rampOf(c.Colors.Crumb)
	frost := rampOf(c.Colors.Frosting)
	accent := rampOf(c.Colors.Accent)
	if c.Frosting == "dusting" {
		p.speckle(4, 4, 11, 7, c.Colors.Accent)
	}
	if c.Frosting == "ganache" {
		p.set(5, 8, frost.dark)
		p.set(5, 9, frost.dark)
		p.set(8, 8, frost.dark)
		p.set(8, 9, frost.dark)
		p.set(11, 8, frost.dark)
	}
	if c.Frosting == "whipped-cream" && c.Topping != "meringue" {
		p.set(6, 2, frost.light)
		p.set(7, 1, frost.light)
		p.set(8, 1, frost.base)
		p.set(9, 2, frost.base)
	}
	if c.Base == "rice" || c.Base == "fruitcake" {
		mark := crumb.dark
		if c.Base == "fruitcake" {
			mark = c.Colors.Accent
		}
		p.set(5, 9, mark)
		p.set(8, 10, mark)
		p.set(10, 9, mark)
	}
	switch c.Topping {
	case "fruit":
		p.blob(4, 3, accent)
		p.blob(7, 2, accent)
		p.blob(10, 3, accent)
	case "nuts":
		p.chunk(4, 3, accent)
		p.chunk(7, 2, accent)
		p.chunk(10, 3, accent)
	case "chocolate":
		choc := rampOf("#3b2414")
		if luma(c.Colors.Accent) < 80 {
			choc = accent
		}
		p.chunk(4, 3, choc)
		p.chunk(7, 2, choc)
		p.chunk(10, 3, choc)
	case "meringue":
		p.set(6, 2, frost.light)
		p.set(8, 1, "#fffaf3")
		p.set(9, 2, frost.base)
	case "sugar-dust", "seeds":
		p.speckle(4, 3, 11, 6, c.Colors.Accent)
	case "syrup-shine":
		p.set(6, 4, accent.light)
		p.set(7, 4, accent.light)
	}
	if c.Garnish != "none" && c.Garnish != c.Topping {
		p.blob(12, 8, accent)
	}
	if c.Frosting == "glaze" || c.Frosting == "fondant" {
		p.set(6, 4, tone(c.Colors.Frosting, 40))
	}
}

// 16x16 cake sprites. Letters are recolored from catalog fields.
var (
	round1Sprite = []string{
		"................",
		"................",
		".....oooooo.....",
		"....oFFFFFFo....",
		"...oFFffffFFo...",
		"...offffffffo...",
		"...oCCCCCCCCo...",
		"...occcccccco...",
		"...occcccccco...",
		"...oddddddddo...",
		"....oooooooo....",
		"................",
		"................",
		"................",
		"................",
		"................",
	}
	round2Sprite = []string{
		"................",
		".....oooooo.....",
		"....oFFFFFFo....",
		"...oFFffffFFo...",
		"...offffffffo...",
		"...oCCCCCCCCo...",
		"...ociiiiiico...",
		"...occcccccco...",
		"...ociiiiiico...",
		"...occcccccco...",
		"...oddddddddo...",
		"....oooooooo....",
		"................",
		"................",
		"................",
		"................",
	}
	round3Sprite = []string{
		"................",
		".....oooooo.....",
		"....oFFFFFFo....",
		"...oFFffffFFo...",
		"...offffffffo...",
		"...oCCCCCCCCo...",
		"...ociiiiiico...",
		"...occcccccco...",
		"...ociiiiiico...",
		"...occcccccco...",
		"...ociiiiiico...",
		"...oddddddddo...",
		"....oooooooo....",
		"................",
		"................",
		"................",
	}
	alaskaSprite = []string{
		"................",
		"......oooo......",
		"....ooFFFFoo....",
		"...oFFffffFFo...",
		"..oFffffffffFo..",
		"..offffffffffo..",
		"..oFffffffffFo..",
		"...offffffffo...",
		"...oCCCCCCCCo...",
		"...occcccccco...",
		"....oddddddo....",
		".....oooooo.....",
		"................",
		"................",
		"................",
		"................",
	}
	squareSprite = []string{
		"................",
		"................",
		"...oooooooooo...",
		"..oFFFFFFFFFFo..",
		"..oFffffffffFo..",
		"..offffffffffo..",
		"..oCCCCCCCCCCo..",
		"..ociiiiiiiiCo..",
		"..occcccccccdo..",
		"..occcccccccdo..",
		"..oddddddddddo..",
		"...oooooooooo...",
		"................",
		"................",
		"................",
		"................",
	}
	loafSprite = []string{
		"................",
		"................",
		"....oooooooo....",
		"...oFFFFFFFFFo..",
		"..oFFffffffFFo..",
		".oFffffffffffFo.",
		".oCCCCCCCCCCCCo.",
		".occcccccccccdo.",
		".occcccccccccdo.",
		".occcccccccccdo.",
		".oddddddddddddo.",
		"..oooooooooooo..",
		"................",
		"................",
		"................",
		"................",
	}
	logSprite = []string{
		"................",
		"................",
		"................",
		"....oooooooooo..",
		"..ooCCCCCCCCCCo.",
		".oCCciiiiiiccdo.",
		".oCcifiiiiiccdo.",
		".oCCciiiiiiccdo.",
		"..ooCCCCCCCCCCo.",
		"....oooooooooo..",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
	}
	ringSprite = []string{
		"................",
		"................",
		".....oooooo.....",
		"...ooCCCCCCoo...",
		"..oCCccccccCCo..",
		".oCcccoooocccCo.",
		".occcco..occcco.",
		".occcco..occcco.",
		".oCcccoooocccCo.",
		"..oCCccccccCCo..",
		"...ooddddddoo...",
		".....oooooo.....",
		"................",
		"................",
		"................",
		"................",
	}
)

func (p *board) outline() {
	var mark [grid][grid]bool
	for y := 0; y < grid; y++ {
		for x := 0; x < grid; x++ {
			if p.cell[y][x] != "" {
				continue
			}
			if p.filled(x-1, y) || p.filled(x+1, y) || p.filled(x, y-1) || p.filled(x, y+1) {
				mark[y][x] = true
			}
		}
	}
	for y := 0; y < grid; y++ {
		for x := 0; x < grid; x++ {
			if mark[y][x] {
				p.cell[y][x] = ink
			}
		}
	}
}

func (p *board) filled(x, y int) bool {
	return x >= 0 && y >= 0 && x < grid && y < grid && p.cell[y][x] != ""
}

func (p *board) svg() []byte {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 128 128" role="img" shape-rendering="crispEdges">`)
	for y := 0; y < grid; y++ {
		x := 0
		for x < grid {
			color := p.cell[y][x]
			if color == "" {
				x++
				continue
			}
			run := 1
			for x+run < grid && p.cell[y][x+run] == color {
				run++
			}
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" fill="%s"/>`, x*scale, y*scale, run*scale, scale, color)
			x += run
		}
	}
	b.WriteString(`</svg>`)
	return []byte(b.String())
}

func (p *board) set(x, y int, color string) {
	if x < 0 || y < 0 || x >= grid || y >= grid || color == "" {
		return
	}
	p.cell[y][x] = color
}

func (p *board) speckle(x0, y0, x1, y1 int, color string) {
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if p.filled(x, y) && (x*3+y*5)%4 == 0 {
				p.set(x, y, color)
			}
		}
	}
}

func (p *board) blob(x, y int, c ramp) {
	p.set(x, y, c.light)
	p.set(x+1, y, c.base)
	p.set(x, y+1, c.base)
	p.set(x+1, y+1, c.dark)
}

func (p *board) chunk(x, y int, c ramp) {
	p.set(x, y, c.light)
	p.set(x+1, y, c.base)
	p.set(x, y+1, c.dark)
}

func bands(layers int) int {
	if layers < 1 {
		return 1
	}
	if layers > 3 {
		return 3
	}
	return layers
}

func rampOf(hex string) ramp {
	return ramp{base: hex, light: tone(hex, 34), dark: tone(hex, -38)}
}

func tone(hex string, delta int) string {
	r, g, b := parseHex(hex)
	return fmt.Sprintf("#%02x%02x%02x", clamp(r+delta), clamp(g+delta), clamp(b+delta))
}

func parseHex(hex string) (int, int, int) {
	if len(hex) != 7 {
		return 0, 0, 0
	}
	return hexByte(hex[1], hex[2]), hexByte(hex[3], hex[4]), hexByte(hex[5], hex[6])
}

func hexByte(a, b byte) int {
	return hexNibble(a)<<4 | hexNibble(b)
}

func hexNibble(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	default:
		return 0
	}
}

func clamp(v int) int {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return v
}

func luma(hex string) int {
	r, g, b := parseHex(hex)
	return (r*3 + g*6 + b) / 10
}
