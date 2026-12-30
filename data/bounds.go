//go:build !(js && wasm)

package data

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"math"
	"sort"
)

const avatarFrame = 256

// BoundsOK reports whether bounds are finite and describe a positive box.
func BoundsOK(b AvatarBounds) bool {
	vals := []float64{b.MinX, b.MaxX, b.MinY, b.MaxY, b.WidthRatio, b.HeightRatio, b.CenterX}
	for _, n := range vals {
		if math.IsNaN(n) || math.IsInf(n, 0) {
			return false
		}
	}
	if b.MaxX < b.MinX || b.MaxY < b.MinY {
		return false
	}
	if b.WidthRatio <= 0 || b.HeightRatio <= 0 {
		return false
	}
	return true
}

// ResolveAnchorNudge returns dx/dy/scale. dx/dy win over legacy x/y.
func ResolveAnchorNudge(n AvatarAnchorNudge) (dx, dy, scale float64) {
	if n.DX != 0 || n.DY != 0 || n.Scale != 0 {
		scale = n.Scale
		if scale == 0 {
			scale = 1
		}
		return n.DX, n.DY, scale
	}
	return n.X, n.Y, 1
}

type frameBox struct {
	minX, maxX, minY, maxY int
}

func alphaBox(img image.Image, x0, y0, w, h int) (frameBox, error) {
	minX, minY := w, h
	maxX, maxY := -1, -1
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			_, _, _, a := img.At(x0+x, y0+y).RGBA()
			if a>>8 > 16 {
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if maxX < 0 {
		return frameBox{}, fmt.Errorf("empty silhouette")
	}
	return frameBox{minX: minX, maxX: maxX, minY: minY, maxY: maxY}, nil
}

func medianInt(vals []int) float64 {
	sort.Ints(vals)
	n := len(vals)
	if n == 0 {
		return 0
	}
	if n%2 == 1 {
		return float64(vals[n/2])
	}
	return float64(vals[n/2-1]+vals[n/2]) / 2
}

// MedianIdleBounds measures alpha boxes on every idle frame and returns the median.
func MedianIdleBounds(pngBytes []byte, frames int) (AvatarBounds, error) {
	if frames < 1 {
		return AvatarBounds{}, fmt.Errorf("idle frames")
	}
	img, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		return AvatarBounds{}, err
	}
	b := img.Bounds()
	fw := b.Dx() / frames
	fh := b.Dy()
	if fw < 1 || fh < 1 {
		return AvatarBounds{}, fmt.Errorf("idle size %dx%d", b.Dx(), b.Dy())
	}
	minsX := make([]int, 0, frames)
	maxsX := make([]int, 0, frames)
	minsY := make([]int, 0, frames)
	maxsY := make([]int, 0, frames)
	for i := 0; i < frames; i++ {
		box, err := alphaBox(img, b.Min.X+i*fw, b.Min.Y, fw, fh)
		if err != nil {
			return AvatarBounds{}, err
		}
		minsX = append(minsX, box.minX)
		maxsX = append(maxsX, box.maxX)
		minsY = append(minsY, box.minY)
		maxsY = append(maxsY, box.maxY)
	}
	minX := medianInt(minsX)
	maxX := medianInt(maxsX)
	minY := medianInt(minsY)
	maxY := medianInt(maxsY)
	width := maxX - minX + 1
	height := maxY - minY + 1
	out := AvatarBounds{
		MinX:        minX,
		MaxX:        maxX,
		MinY:        minY,
		MaxY:        maxY,
		WidthRatio:  width / avatarFrame,
		HeightRatio: height / avatarFrame,
		CenterX:     (minX + maxX + 1) / 2,
	}
	if !BoundsOK(out) {
		return AvatarBounds{}, fmt.Errorf("non-finite bounds")
	}
	return out, nil
}
