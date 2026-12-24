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
)

// Render returns a standalone SVG document for the cake.
func Render(c catalog.Cake) ([]byte, error) {
	if err := catalog.Validate(&c); err != nil {
		return nil, err
	}
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 128 128" role="img">`)
	fmt.Fprintf(&b, `<rect x="6" y="6" width="116" height="116" rx="28" fill="%s" stroke="%s" stroke-width="6"/>`, paper, ink)
	switch c.Shape {
	case "round":
		drawRound(&b, c)
	case "square":
		drawSquare(&b, c)
	case "log":
		drawLog(&b, c)
	case "ring":
		drawRing(&b, c)
	case "loaf":
		drawLoaf(&b, c)
	default:
		return nil, fmt.Errorf("svg: shape %q", c.Shape)
	}
	b.WriteString(`</svg>`)
	return []byte(b.String()), nil
}

func drawRound(b *strings.Builder, c catalog.Cake) {
	plate(b, c.Colors.Accent)
	n := bands(c.Layers)
	top := 78 - (n-1)*10
	for i := 0; i < n; i++ {
		y := top + i*10
		fill := c.Colors.Crumb
		if i == n/2 && c.Filling != "none" {
			fill = c.Colors.Filling
		}
		fmt.Fprintf(b, `<rect x="36" y="%d" width="56" height="12" rx="4" fill="%s" stroke="%s" stroke-width="4"/>`, y, fill, ink)
	}
	cap(b, c, 64, top-2)
	topping(b, c, 64, top-6)
}

func drawSquare(b *strings.Builder, c catalog.Cake) {
	plate(b, c.Colors.Accent)
	fmt.Fprintf(b, `<rect x="34" y="48" width="60" height="40" rx="8" fill="%s" stroke="%s" stroke-width="4"/>`, c.Colors.Crumb, ink)
	if c.Filling != "none" {
		fmt.Fprintf(b, `<rect x="38" y="64" width="52" height="8" fill="%s"/>`, c.Colors.Filling)
	}
	cap(b, c, 64, 48)
	topping(b, c, 64, 42)
}

func drawLog(b *strings.Builder, c catalog.Cake) {
	plate(b, c.Colors.Accent)
	fmt.Fprintf(b, `<rect x="24" y="58" width="80" height="28" rx="14" fill="%s" stroke="%s" stroke-width="4"/>`, c.Colors.Crumb, ink)
	if c.Filling != "none" {
		fmt.Fprintf(b, `<rect x="36" y="68" width="56" height="6" rx="3" fill="%s"/>`, c.Colors.Filling)
	}
	fmt.Fprintf(b, `<circle cx="28" cy="72" r="10" fill="%s" stroke="%s" stroke-width="4"/>`, c.Colors.Filling, ink)
	cap(b, c, 64, 58)
	topping(b, c, 70, 56)
}

func drawRing(b *strings.Builder, c catalog.Cake) {
	plate(b, c.Colors.Accent)
	fmt.Fprintf(b, `<circle cx="64" cy="70" r="28" fill="%s" stroke="%s" stroke-width="4"/>`, c.Colors.Crumb, ink)
	fmt.Fprintf(b, `<circle cx="64" cy="70" r="12" fill="%s" stroke="%s" stroke-width="4"/>`, paper, ink)
	if c.Filling != "none" {
		fmt.Fprintf(b, `<circle cx="64" cy="70" r="20" fill="none" stroke="%s" stroke-width="5"/>`, c.Colors.Filling)
	}
	cap(b, c, 64, 46)
	topping(b, c, 64, 44)
}

func drawLoaf(b *strings.Builder, c catalog.Cake) {
	plate(b, c.Colors.Accent)
	fmt.Fprintf(b, `<path d="M30 90 H98 Q104 90 100 78 Q96 52 64 50 Q32 52 28 78 Q24 90 30 90 Z" fill="%s" stroke="%s" stroke-width="4" stroke-linejoin="round"/>`, c.Colors.Crumb, ink)
	if c.Filling != "none" {
		fmt.Fprintf(b, `<path d="M36 80 H92" fill="none" stroke="%s" stroke-width="5" stroke-linecap="round"/>`, c.Colors.Filling)
	}
	cap(b, c, 64, 52)
	topping(b, c, 64, 50)
}

func plate(b *strings.Builder, accent string) {
	fmt.Fprintf(b, `<ellipse cx="64" cy="102" rx="40" ry="8" fill="%s" stroke="%s" stroke-width="4"/>`, accent, ink)
}

func cap(b *strings.Builder, c catalog.Cake, cx, y int) {
	if c.Frosting == "none" || c.Frosting == "naked" {
		return
	}
	switch c.Frosting {
	case "ganache":
		fmt.Fprintf(b, `<rect x="%d" y="%d" width="44" height="10" rx="5" fill="%s" stroke="%s" stroke-width="4"/>`, cx-22, y-8, c.Colors.Frosting, ink)
		fmt.Fprintf(b, `<rect x="%d" y="%d" width="6" height="14" rx="3" fill="%s" stroke="%s" stroke-width="3"/>`, cx-16, y, c.Colors.Frosting, ink)
		fmt.Fprintf(b, `<rect x="%d" y="%d" width="6" height="18" rx="3" fill="%s" stroke="%s" stroke-width="3"/>`, cx-2, y, c.Colors.Frosting, ink)
		fmt.Fprintf(b, `<rect x="%d" y="%d" width="6" height="12" rx="3" fill="%s" stroke="%s" stroke-width="3"/>`, cx+12, y, c.Colors.Frosting, ink)
	case "whipped-cream":
		fmt.Fprintf(b, `<circle cx="%d" cy="%d" r="12" fill="%s" stroke="%s" stroke-width="4"/>`, cx-10, y, c.Colors.Frosting, ink)
		fmt.Fprintf(b, `<circle cx="%d" cy="%d" r="12" fill="%s" stroke="%s" stroke-width="4"/>`, cx+10, y, c.Colors.Frosting, ink)
	default:
		fmt.Fprintf(b, `<ellipse cx="%d" cy="%d" rx="26" ry="12" fill="%s" stroke="%s" stroke-width="4"/>`, cx, y, c.Colors.Frosting, ink)
	}
}

func topping(b *strings.Builder, c catalog.Cake, cx, y int) {
	color := c.Colors.Accent
	switch c.Topping {
	case "none":
	case "fruit":
		dot(b, cx-12, y, 5, color)
		dot(b, cx, y-2, 5, color)
		dot(b, cx+12, y, 5, color)
	case "nuts", "chocolate":
		fmt.Fprintf(b, `<rect x="%d" y="%d" width="8" height="8" rx="2" fill="%s" stroke="%s" stroke-width="3"/>`, cx-16, y-4, color, ink)
		fmt.Fprintf(b, `<rect x="%d" y="%d" width="8" height="8" rx="2" fill="%s" stroke="%s" stroke-width="3"/>`, cx-4, y-8, color, ink)
		fmt.Fprintf(b, `<rect x="%d" y="%d" width="8" height="8" rx="2" fill="%s" stroke="%s" stroke-width="3"/>`, cx+8, y-4, color, ink)
	case "meringue":
		dot(b, cx-8, y-2, 7, c.Colors.Frosting)
		dot(b, cx+8, y-2, 7, c.Colors.Frosting)
	default:
		for _, dx := range []int{-14, -7, 0, 7, 14} {
			dot(b, cx+dx, y, 2, color)
		}
	}
	if c.Garnish != "none" && c.Garnish != c.Topping {
		fmt.Fprintf(b, `<circle cx="%d" cy="%d" r="4" fill="%s" stroke="%s" stroke-width="3"/>`, cx+24, y+16, color, ink)
	}
}

func dot(b *strings.Builder, x, y, r int, fill string) {
	fmt.Fprintf(b, `<circle cx="%d" cy="%d" r="%d" fill="%s" stroke="%s" stroke-width="3"/>`, x, y, r, fill, ink)
}

func bands(layers int) int {
	if layers < 1 {
		return 1
	}
	if layers > 4 {
		return 4
	}
	return layers
}
