// Command bake-stages flattens Bitglow interior tiles into empty room plates
// and cropped furniture sprites. The raw sheets stay outside the repo.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
)

const (
	cell       = 256
	plateScale = 2
	furnScale  = 3
)

type sprite struct {
	id     string
	sheet  string
	sx, sy int
	w, h   int
}

type room struct {
	id    string
	wall  color.NRGBA
	floor color.NRGBA
}

func main() {
	src := flag.String("src", "", "unzipped pixelinterior_LRK directory")
	br := flag.String("br", "", "unzipped pixelinterior_BR directory")
	ba := flag.String("ba", "", "unzipped pixelinterior_BA directory")
	kitchenOnly := flag.Bool("kitchen-only", false, "bake only the kitchen plate and furniture")
	out := flag.String("out", "data/stages", "plate output directory")
	flag.Parse()
	if *src == "" {
		fmt.Fprintln(os.Stderr, "bake-stages: -src is required")
		os.Exit(2)
	}
	if *kitchenOnly {
		if err := bakeKitchen(*src, *out); err != nil {
			fmt.Fprintf(os.Stderr, "bake-stages: %v\n", err)
			os.Exit(1)
		}
		return
	}
	if err := bake(*src, *out); err != nil {
		fmt.Fprintf(os.Stderr, "bake-stages: %v\n", err)
		os.Exit(1)
	}
	if *br != "" {
		if err := bakeBedroom(*src, *br, *out); err != nil {
			fmt.Fprintf(os.Stderr, "bake-stages: %v\n", err)
			os.Exit(1)
		}
	}
	if *ba != "" {
		if err := bakeBathroom(*src, *ba, *out); err != nil {
			fmt.Fprintf(os.Stderr, "bake-stages: %v\n", err)
			os.Exit(1)
		}
	}
}

func bake(src, out string) error {
	names := []string{
		"floorswalls_LRK.png",
		"livingroom_LRK.png",
		"kitchen_LRK.png",
		"cabinets_LRK.png",
		"doorswindowsstairs_LRK.png",
		"decorations_LRK.png",
	}
	sheets := map[string]*image.NRGBA{}
	for _, name := range names {
		img, err := readPNG(filepath.Join(src, name))
		if err != nil {
			return err
		}
		sheets[name] = img
	}
	floors := sheets["floorswalls_LRK.png"]
	rooms := []room{
		{id: "living_room", wall: nrgba(0xf2, 0xe5, 0xaf, 255), floor: nrgba(0xb8, 0x88, 0x4b, 255)},
		{id: "kitchen", wall: nrgba(0xac, 0xb8, 0x9e, 255), floor: nrgba(0xde, 0xdb, 0xd6, 255)},
		{id: "hallway", wall: nrgba(0xd9, 0xd7, 0xd7, 255), floor: nrgba(0xd6, 0xcd, 0xca, 255)},
	}
	furniture := []sprite{
		{"window", "doorswindowsstairs_LRK.png", 208, 17, 48, 30},
		{"pizza-oven", "livingroom_LRK.png", 432, 16, 32, 48},
		{"houseplant", "decorations_LRK.png", 80, 80, 16, 31},
		{"sofa", "livingroom_LRK.png", 16, 96, 48, 32},
		{"coffee-table", "livingroom_LRK.png", 568, 182, 32, 16},
		{"bookshelf", "cabinets_LRK.png", 16, 16, 48, 48},
		{"kitchen-cabinet", "kitchen_LRK.png", 144, 80, 32, 42},
		{"fridge", "kitchen_LRK.png", 356, 24, 24, 56},
		{"potted-tree", "decorations_LRK.png", 16, 81, 15, 30},
		{"doorway", "doorswindowsstairs_LRK.png", 17, 16, 30, 48},
		{"wooden-door", "doorswindowsstairs_LRK.png", 161, 16, 30, 51},
		{"stairs", "doorswindowsstairs_LRK.png", 432, 7, 58, 73},
		{"floor-lamp", "decorations_LRK.png", 48, 15, 16, 47},
		{"rug", "livingroom_LRK.png", 144, 256, 64, 32},
	}
	if err := os.MkdirAll(filepath.Join(out, "furniture"), 0o755); err != nil {
		return err
	}
	for _, rm := range rooms {
		if rm.id == "kitchen" {
			continue
		}
		srcPlate := composeRoom(rm)
		if rm.id == "living_room" {
			srcPlate = composeLivingRoom(floors)
		}
		plate := nearest(darkenOpaque(srcPlate, 75), plateScale)
		if err := writePNG(filepath.Join(out, rm.id+".png"), plate); err != nil {
			return err
		}
	}
	for _, sp := range furniture {
		srcImg := sheets[sp.sheet]
		if srcImg == nil {
			return fmt.Errorf("missing sheet %s", sp.sheet)
		}
		cut, err := crop(srcImg, sp)
		if err != nil {
			return err
		}
		path := filepath.Join(out, "furniture", sp.id+".png")
		spriteImg := nearest(darkenAlpha(cut, 75), furnScale)
		if sp.id == "sofa" {
			spriteImg = warmSofa(spriteImg)
		}
		if sp.id == "doorway" {
			spriteImg = softenDoorway(spriteImg)
		}
		if err := writePNG(path, spriteImg); err != nil {
			return err
		}
	}
	return bakeLivingRoomFurniture(sheets, out)
}

func bakeBedroom(lrk, br, out string) error {
	floors, err := readPNG(filepath.Join(lrk, "floorswalls_LRK.png"))
	if err != nil {
		return err
	}
	beds, err := readPNG(filepath.Join(br, "beds_BR.png"))
	if err != nil {
		return err
	}
	wards, err := readPNG(filepath.Join(br, "wardrobes_BR.png"))
	if err != nil {
		return err
	}
	deco, err := readPNG(filepath.Join(br, "decorations_BR.png"))
	if err != nil {
		return err
	}
	tile, err := crop(floors, sprite{sheet: "floorswalls_LRK.png", sx: 160, sy: 80, w: 48, h: 48})
	if err != nil {
		return err
	}
	plate := nearest(darkenOpaque(composeBedroom(tile), 75), plateScale)
	if err := writePNG(filepath.Join(out, "bedroom.png"), plate); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(out, "furniture"), 0o755); err != nil {
		return err
	}
	pieces := []struct {
		id  string
		img *image.NRGBA
		sp  sprite
	}{
		{"bed", beds, sprite{sx: 64, sy: 24, w: 48, h: 56}},
		{"wardrobe", wards, sprite{sx: 16, sy: 32, w: 48, h: 64}},
		{"nightstand-left", wards, sprite{sx: 160, sy: 20, w: 16, h: 20}},
		{"nightstand-right", wards, sprite{sx: 160, sy: 20, w: 16, h: 20}},
		{"dresser", wards, sprite{sx: 272, sy: 72, w: 48, h: 40}},
		{"lamp-left", deco, sprite{sx: 98, sy: 53, w: 12, h: 19}},
		{"lamp-right", deco, sprite{sx: 98, sy: 53, w: 12, h: 19}},
		{"string-lights", deco, sprite{sx: 96, sy: 80, w: 40, h: 23}},
		{"rug-center", deco, sprite{sx: 17, sy: 128, w: 62, h: 48}},
	}
	for _, piece := range pieces {
		cut, err := crop(piece.img, piece.sp)
		if err != nil {
			return err
		}
		path := filepath.Join(out, "furniture", piece.id+".png")
		if err := writePNG(path, nearest(darkenAlpha(cut, 75), furnScale)); err != nil {
			return err
		}
	}
	return nil
}

func bakeBathroom(lrk, ba, out string) error {
	floors, err := readPNG(filepath.Join(lrk, "floorswalls_LRK.png"))
	if err != nil {
		return err
	}
	cabinets, err := readPNG(filepath.Join(ba, "cabinets_BA.png"))
	if err != nil {
		return err
	}
	fixtures, err := readPNG(filepath.Join(ba, "fixtures_BA.png"))
	if err != nil {
		return err
	}
	textiles, err := readPNG(filepath.Join(ba, "textiles_BA.png"))
	if err != nil {
		return err
	}
	tile, err := crop(floors, sprite{sheet: "floorswalls_LRK.png", sx: 16, sy: 192, w: 48, h: 48})
	if err != nil {
		return err
	}
	plate := nearest(darkenOpaque(composeBathroom(tile), 75), plateScale)
	if err := writePNG(filepath.Join(out, "bathroom.png"), plate); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(out, "furniture"), 0o755); err != nil {
		return err
	}
	cab, err := crop(cabinets, sprite{sx: 16, sy: 12, w: 32, h: 20})
	if err != nil {
		return err
	}
	sink, err := crop(fixtures, sprite{sx: 105, sy: 13, w: 32, h: 21})
	if err != nil {
		return err
	}
	pieces := []struct {
		id  string
		img *image.NRGBA
	}{
		{"linen-cabinet", nil},
		{"toilet", nil},
		{"vanity-sink", stackVanity(cab, sink)},
		{"bathtub", nil},
		{"towel-bar-left", nil},
		{"towel-bar-right", nil},
		{"curtain-rod", nil},
		{"shower-curtain", nil},
		{"bathmat-toilet", nil},
		{"bathmat-sink", nil},
		{"bathmat-tub", nil},
	}
	crops := map[string]struct {
		img *image.NRGBA
		sp  sprite
	}{
		"linen-cabinet":   {cabinets, sprite{sx: 64, sy: 16, w: 16, h: 48}},
		"toilet":          {fixtures, sprite{sx: 165, sy: 16, w: 22, h: 44}},
		"bathtub":         {fixtures, sprite{sx: 15, sy: 16, w: 65, h: 32}},
		"towel-bar-left":  {textiles, sprite{sx: 192, sy: 120, w: 16, h: 16}},
		"towel-bar-right": {textiles, sprite{sx: 176, sy: 112, w: 16, h: 32}},
		"curtain-rod":     {textiles, sprite{sx: 22, sy: 112, w: 42, h: 2}},
		"shower-curtain":  {textiles, sprite{sx: 22, sy: 114, w: 42, h: 42}},
		"bathmat-toilet":  {textiles, sprite{sx: 64, sy: 23, w: 32, h: 21}},
		"bathmat-sink":    {textiles, sprite{sx: 16, sy: 32, w: 32, h: 16}},
		"bathmat-tub":     {textiles, sprite{sx: 16, sy: 66, w: 64, h: 28}},
	}
	for _, piece := range pieces {
		img := piece.img
		if img == nil {
			cut, err := crop(crops[piece.id].img, crops[piece.id].sp)
			if err != nil {
				return err
			}
			img = cut
		}
		path := filepath.Join(out, "furniture", piece.id+".png")
		if err := writePNG(path, nearest(darkenAlpha(img, 75), furnScale)); err != nil {
			return err
		}
	}
	return nil
}

func stackVanity(cab, sink *image.NRGBA) *image.NRGBA {
	cb, sb := cab.Bounds(), sink.Bounds()
	overlap := 8
	w := cb.Dx()
	if sb.Dx() > w {
		w = sb.Dx()
	}
	h := sb.Dy() + cb.Dy() - overlap
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	blit(dst, cab, (w-cb.Dx())/2, sb.Dy()-overlap)
	blit(dst, sink, (w-sb.Dx())/2, 0)
	return dst
}

func blit(dst, src *image.NRGBA, dx, dy int) {
	sb := src.Bounds()
	for y := 0; y < sb.Dy(); y++ {
		for x := 0; x < sb.Dx(); x++ {
			c := src.NRGBAAt(sb.Min.X+x, sb.Min.Y+y)
			if c.A < 16 {
				continue
			}
			dst.SetNRGBA(dx+x, dy+y, c)
		}
	}
}

func bakeKitchen(src, out string) error {
	floors, err := readPNG(filepath.Join(src, "floorswalls_LRK.png"))
	if err != nil {
		return err
	}
	kitchen, err := readPNG(filepath.Join(src, "kitchen_LRK.png"))
	if err != nil {
		return err
	}
	living, err := readPNG(filepath.Join(src, "livingroom_LRK.png"))
	if err != nil {
		return err
	}
	doors, err := readPNG(filepath.Join(src, "doorswindowsstairs_LRK.png"))
	if err != nil {
		return err
	}
	deco, err := readPNG(filepath.Join(src, "decorations_LRK.png"))
	if err != nil {
		return err
	}
	tile, err := crop(floors, sprite{sx: 160, sy: 192, w: 48, h: 48})
	if err != nil {
		return err
	}
	plate := nearest(darkenOpaque(composeKitchen(tile), 75), plateScale)
	if err := writePNG(filepath.Join(out, "kitchen.png"), plate); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(out, "furniture"), 0o755); err != nil {
		return err
	}
	crops := []struct {
		id    string
		sheet *image.NRGBA
		sp    sprite
	}{
		{"painting-city", deco, sprite{sx: 112, sy: 64, w: 32, h: 16}},
		{"window-double-left", doors, sprite{sx: 208, sy: 177, w: 48, h: 30}},
		{"window-double-right", doors, sprite{sx: 208, sy: 177, w: 48, h: 30}},
		{"stairs-left", doors, sprite{sx: 272, sy: 176, w: 31, h: 67}},
		{"plant-yellow-pot", deco, sprite{sx: 48, sy: 80, w: 16, h: 31}},
		{"plant-grey-pot", deco, sprite{sx: 80, sy: 80, w: 16, h: 31}},
		{"refrigerator", kitchen, sprite{sx: 352, sy: 179, w: 32, h: 61}},
		{"fridge-white", kitchen, sprite{sx: 356, sy: 24, w: 24, h: 56}},
		{"sink-cabinet", kitchen, sprite{sx: 49, sy: 331, w: 30, h: 47}},
		{"stove-oven", kitchen, sprite{sx: 192, sy: 336, w: 32, h: 42}},
		{"counter-drawers", kitchen, sprite{sx: 144, sy: 336, w: 32, h: 42}},
		{"rug-kitchen", living, sprite{sx: 416, sy: 320, w: 48, h: 32}},
		{"dining-table-kitchen", living, sprite{sx: 16, sy: 208, w: 32, h: 32}},
		{"chair-top-kitchen", living, sprite{sx: 112, sy: 215, w: 16, h: 25}},
		{"chair-left", living, sprite{sx: 192, sy: 208, w: 16, h: 32}},
		{"chair-right", living, sprite{sx: 160, sy: 208, w: 16, h: 32}},
		{"chair-front", living, sprite{sx: 136, sy: 215, w: 16, h: 25}},
	}
	for _, piece := range crops {
		cut, err := crop(piece.sheet, piece.sp)
		if err != nil {
			return err
		}
		if piece.id == "counter-drawers" {
			cut = pairCabinets(cut)
		}
		path := filepath.Join(out, "furniture", piece.id+".png")
		if err := writePNG(path, nearest(darkenAlpha(cut, 75), furnScale)); err != nil {
			return err
		}
	}
	return nil
}

func pairCabinets(src *image.NRGBA) *image.NRGBA {
	b := src.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx()*2, b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			c := src.NRGBAAt(b.Min.X+x, b.Min.Y+y)
			dst.SetNRGBA(x, y, c)
			dst.SetNRGBA(x+b.Dx(), y, c)
		}
	}
	return dst
}

func composeKitchen(tile *image.NRGBA) *image.NRGBA {
	const (
		w = 256
		h = 145
	)
	hh := h
	floorY := int(float64(hh)*0.395 + 0.5)
	base := image.NewNRGBA(image.Rect(0, 0, w, h))
	wall := nrgba(0xda, 0xd8, 0xd8, 255)
	board := nrgba(0x8a, 0x86, 0x84, 255)
	tb := tile.Bounds()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			switch {
			case y < floorY-2:
				base.SetNRGBA(x, y, wall)
			case y < floorY:
				base.SetNRGBA(x, y, board)
			default:
				base.SetNRGBA(x, y, tile.NRGBAAt(tb.Min.X+(x%tb.Dx()), tb.Min.Y+((y-floorY)%tb.Dy())))
			}
		}
	}
	return base
}

func composeBathroom(tile *image.NRGBA) *image.NRGBA {
	const (
		w = 256
		h = 145
	)
	hh := h
	floorY := int(float64(hh)*0.425 + 0.5)
	base := image.NewNRGBA(image.Rect(0, 0, w, h))
	wall := nrgba(0xd9, 0xd7, 0xd7, 255)
	board := nrgba(0xb8, 0xb4, 0xb0, 255)
	tb := tile.Bounds()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			switch {
			case y < floorY-2:
				base.SetNRGBA(x, y, wall)
			case y < floorY:
				base.SetNRGBA(x, y, board)
			default:
				base.SetNRGBA(x, y, tile.NRGBAAt(tb.Min.X+(x%tb.Dx()), tb.Min.Y+((y-floorY)%tb.Dy())))
			}
		}
	}
	return base
}

func composeBedroom(tile *image.NRGBA) *image.NRGBA {
	const (
		w = 256
		h = 145
	)
	hh := h
	floorY := int(float64(hh)*0.34 + 0.5)
	base := image.NewNRGBA(image.Rect(0, 0, w, h))
	wall := nrgba(0x59, 0x25, 0x23, 255)
	board := nrgba(0x3a, 0x22, 0x16, 255)
	tb := tile.Bounds()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			switch {
			case y < floorY-2:
				base.SetNRGBA(x, y, wall)
			case y < floorY:
				base.SetNRGBA(x, y, board)
			default:
				base.SetNRGBA(x, y, tile.NRGBAAt(tb.Min.X+(x%tb.Dx()), tb.Min.Y+((y-floorY)%tb.Dy())))
			}
		}
	}
	return base
}

func composeLivingRoom(floors *image.NRGBA) *image.NRGBA {
	const (
		w = 256
		h = 145
	)
	hh := h
	wainscotY := int(float64(hh)*0.225 + 0.5)
	floorY := int(float64(hh)*0.435 + 0.5)
	wall := nrgba(0xf2, 0xe5, 0xaf, 255)
	base := image.NewNRGBA(image.Rect(0, 0, w, h))
	fb := floors.Bounds()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			switch {
			case y < wainscotY:
				base.SetNRGBA(x, y, wall)
			case y < floorY:
				base.SetNRGBA(x, y, floors.NRGBAAt(fb.Min.X+16+(x%48), fb.Min.Y+48+((y-wainscotY)%32)))
			default:
				base.SetNRGBA(x, y, floors.NRGBAAt(fb.Min.X+16+(x%48), fb.Min.Y+80+((y-floorY)%48)))
			}
		}
	}
	return base
}

func bakeLivingRoomFurniture(sheets map[string]*image.NRGBA, out string) error {
	living := sheets["livingroom_LRK.png"]
	cabinets := sheets["cabinets_LRK.png"]
	doors := sheets["doorswindowsstairs_LRK.png"]
	deco := sheets["decorations_LRK.png"]
	if living == nil || cabinets == nil || doors == nil || deco == nil {
		return fmt.Errorf("missing living room sheet")
	}
	pipe, err := crop(living, sprite{sx: 588, sy: 16, w: 8, h: 16})
	if err != nil {
		return err
	}
	hearth, err := crop(living, sprite{sx: 576, sy: 32, w: 32, h: 32})
	if err != nil {
		return err
	}
	chairSide, err := crop(living, sprite{sx: 152, sy: 144, w: 16, h: 32})
	if err != nil {
		return err
	}
	pieces := []struct {
		id  string
		img *image.NRGBA
	}{
		{"stove-pipe", pipe},
		{"fireplace", hearth},
		{"chairs-left", stackPair(chairSide)},
		{"chairs-right", stackPair(flipH(chairSide))},
	}
	crops := []struct {
		id    string
		sheet *image.NRGBA
		sp    sprite
	}{
		{"painting-landscape", deco, sprite{sx: 112, sy: 96, w: 32, h: 16}},
		{"window-double", doors, sprite{sx: 208, sy: 17, w: 48, h: 30}},
		{"floor-mirror", deco, sprite{sx: 160, sy: 64, w: 16, h: 46}},
		{"tall-cabinet-left", cabinets, sprite{sx: 144, sy: 16, w: 16, h: 48}},
		{"plant-hearth", deco, sprite{sx: 80, sy: 80, w: 16, h: 31}},
		{"console-table", cabinets, sprite{sx: 528, sy: 32, w: 48, h: 25}},
		{"rug-lounge-large", living, sprite{sx: 416, sy: 256, w: 48, h: 32}},
		{"rug-lounge-small", living, sprite{sx: 464, sy: 290, w: 32, h: 26}},
		{"couch-side", living, sprite{sx: 145, sy: 16, w: 31, h: 48}},
		{"couch-front", living, sprite{sx: 80, sy: 32, w: 48, h: 32}},
		{"plant-corner-bl", deco, sprite{sx: 16, sy: 81, w: 15, h: 30}},
		{"rug-dining", living, sprite{sx: 96, sy: 339, w: 32, h: 58}},
		{"dining-table", living, sprite{sx: 82, sy: 144, w: 28, h: 48}},
		{"chair-top", living, sprite{sx: 224, sy: 144, w: 16, h: 32}},
		{"chair-bottom", living, sprite{sx: 128, sy: 144, w: 16, h: 32}},
	}
	for _, piece := range crops {
		cut, err := crop(piece.sheet, piece.sp)
		if err != nil {
			return err
		}
		pieces = append(pieces, struct {
			id  string
			img *image.NRGBA
		}{piece.id, cut})
	}
	for _, piece := range pieces {
		path := filepath.Join(out, "furniture", piece.id+".png")
		if err := writePNG(path, nearest(darkenAlpha(piece.img, 75), furnScale)); err != nil {
			return err
		}
	}
	return nil
}

func stackPair(src *image.NRGBA) *image.NRGBA {
	b := src.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()*2))
	blit(dst, src, 0, 0)
	blit(dst, src, 0, b.Dy())
	return dst
}

func flipH(src *image.NRGBA) *image.NRGBA {
	b := src.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			dst.SetNRGBA(b.Dx()-1-x, y, src.NRGBAAt(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}

func composeRoom(rm room) *image.NRGBA {
	const h = 145
	hh := h
	base := image.NewNRGBA(image.Rect(0, 0, cell, h))
	wallRows := int(float64(hh)*0.4375 + 0.5)
	for y := 0; y < h; y++ {
		c := rm.floor
		if y < wallRows {
			c = rm.wall
		}
		if y >= wallRows-2 && y < wallRows {
			c = shade(c, 70)
		}
		for x := 0; x < cell; x++ {
			base.SetNRGBA(x, y, c)
		}
	}
	return base
}

func crop(src *image.NRGBA, sp sprite) (*image.NRGBA, error) {
	sb := src.Bounds()
	if sp.sx < 0 || sp.sy < 0 || sp.sx+sp.w > sb.Dx() || sp.sy+sp.h > sb.Dy() {
		return nil, fmt.Errorf("sprite out of sheet %s", sp.sheet)
	}
	dst := image.NewNRGBA(image.Rect(0, 0, sp.w, sp.h))
	for y := 0; y < sp.h; y++ {
		for x := 0; x < sp.w; x++ {
			dst.SetNRGBA(x, y, src.NRGBAAt(sb.Min.X+sp.sx+x, sb.Min.Y+sp.sy+y))
		}
	}
	return dst, nil
}

func darkenOpaque(src *image.NRGBA, pct int) *image.NRGBA {
	b := src.Bounds()
	dst := image.NewNRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := src.NRGBAAt(x, y)
			dst.SetNRGBA(x, y, color.NRGBA{
				R: uint8(int(c.R) * pct / 100),
				G: uint8(int(c.G) * pct / 100),
				B: uint8(int(c.B) * pct / 100),
				A: 255,
			})
		}
	}
	return dst
}

func darkenAlpha(src *image.NRGBA, pct int) *image.NRGBA {
	b := src.Bounds()
	dst := image.NewNRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := src.NRGBAAt(x, y)
			if c.A < 16 {
				continue
			}
			dst.SetNRGBA(x, y, color.NRGBA{
				R: uint8(int(c.R) * pct / 100),
				G: uint8(int(c.G) * pct / 100),
				B: uint8(int(c.B) * pct / 100),
				A: c.A,
			})
		}
	}
	return dst
}

func nearest(src *image.NRGBA, n int) *image.NRGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, w*n, h*n))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := src.NRGBAAt(b.Min.X+x, b.Min.Y+y)
			for dy := 0; dy < n; dy++ {
				for dx := 0; dx < n; dx++ {
					dst.SetNRGBA(x*n+dx, y*n+dy, c)
				}
			}
		}
	}
	return dst
}

func warmSofa(src *image.NRGBA) *image.NRGBA {
	b := src.Bounds()
	dst := image.NewNRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := src.NRGBAAt(x, y)
			if c.A < 16 {
				continue
			}
			if abs8(c.R, c.G) < 22 && abs8(c.G, c.B) < 22 && c.R > 70 {
				c.R = clamp8(int(c.R) + 34)
				c.G = clamp8(int(c.G) + 16)
				c.B = clamp8(int(c.B) - 14)
			}
			dst.SetNRGBA(x, y, c)
		}
	}
	return dst
}

func softenDoorway(src *image.NRGBA) *image.NRGBA {
	b := src.Bounds()
	dst := image.NewNRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := src.NRGBAAt(x, y)
			if c.A < 16 {
				continue
			}
			if c.R < 28 && c.G < 28 && c.B < 28 {
				c = color.NRGBA{R: 62, G: 42, B: 34, A: c.A}
				if y > b.Max.Y-10 {
					c = color.NRGBA{R: 118, G: 82, B: 52, A: c.A}
				}
			}
			dst.SetNRGBA(x, y, c)
		}
	}
	return dst
}

func abs8(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

func clamp8(v int) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}

func shade(c color.NRGBA, pct int) color.NRGBA {
	return color.NRGBA{
		R: uint8(int(c.R) * pct / 100),
		G: uint8(int(c.G) * pct / 100),
		B: uint8(int(c.B) * pct / 100),
		A: c.A,
	}
}

func nrgba(r, g, b, a uint8) color.NRGBA {
	return color.NRGBA{R: r, G: g, B: b, A: a}
}

func readPNG(path string) (*image.NRGBA, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	out := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			out.Set(x-b.Min.X, y-b.Min.Y, img.At(x, y))
		}
	}
	return out, nil
}

func writePNG(path string, img *image.NRGBA) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
