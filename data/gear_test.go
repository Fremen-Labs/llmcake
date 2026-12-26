package data

import (
	"bytes"
	"math"
	"testing"
)

func TestGearLibraryEmbedded(t *testing.T) {
	items, err := GearCatalog()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) < 92 {
		t.Fatalf("gear catalog %d", len(items))
	}
	found := false
	for _, it := range items {
		if it.SKU == "" || it.Label == "" || it.URL == "" || !OverlaySlotOK(it.Slot) {
			t.Fatalf("%+v", it)
		}
		if it.SKU == "pickaxe_diamond" {
			found = true
			if it.Slot != "hand" || it.URL != "/v1/gear/hand/pickaxe_diamond.png" || it.RotationDeg != -15 {
				t.Fatalf("pickaxe %+v", it)
			}
		}
		png := GearPNG(it.Slot, fileBase(it.URL))
		if len(png) < 8 || !bytes.Equal(png[:8], pngMagic) {
			t.Fatalf("%s is not a png", it.SKU)
		}
	}
	if !found {
		t.Fatal("missing pickaxe_diamond")
	}
	if GearPNG("hand", "missing.png") != nil {
		t.Fatal("missing png should be nil")
	}
	if _, ok := GearLookup("chef-hat"); !ok {
		t.Fatal("shop sku chef-hat")
	}
	foundPickaxe := false
	for _, row := range GearShopListings() {
		if row.SKU == "pickaxe_diamond" {
			foundPickaxe = true
			if row.Price != 3 || row.Category != "hobbies" || row.WardrobeSlot != "held_prop" {
				t.Fatalf("pickaxe shop %+v", row)
			}
		}
	}
	if !foundPickaxe {
		t.Fatal("missing pickaxe shop listing")
	}
	want := map[string]GearShop{
		"ball-cap":      {SKU: "ball-cap", Price: 2, Category: "outfits_hats", WardrobeSlot: "hair", MinRank: 1},
		"round-glasses": {SKU: "round-glasses", Price: 2, Category: "outfits_hats", WardrobeSlot: "hair", MinRank: 1},
		"jean-vest":     {SKU: "jean-vest", Price: 3, Category: "outfits_hats", WardrobeSlot: "clothing", MinRank: 1},
		"crumb-tattoo":  {SKU: "crumb-tattoo", Price: 2, Category: "tattoos", WardrobeSlot: "neck_tattoo", MinRank: 1},
		"apron-skirt":   {SKU: "apron-skirt", Price: 5, Category: "pants_skirts", WardrobeSlot: "bottoms", MinRank: 2},
		"coffee-mug":    {SKU: "coffee-mug", Price: 3, Category: "desk_objects", WardrobeSlot: "held_prop", MinRank: 1},
		"spatula":       {SKU: "spatula", Price: 3, Category: "hobbies", WardrobeSlot: "held_prop", MinRank: 1},
	}
	for _, row := range GearShopListings() {
		exp, ok := want[row.SKU]
		if !ok {
			continue
		}
		if row.Price != exp.Price || row.Category != exp.Category || row.WardrobeSlot != exp.WardrobeSlot || row.MinRank != exp.MinRank {
			t.Fatalf("%s shop %+v", row.SKU, row)
		}
		delete(want, row.SKU)
	}
	if len(want) != 0 {
		t.Fatalf("missing shop listings %v", want)
	}
	crumb, ok := GearLookup("crumb-tattoo")
	if !ok || crumb.Slot != "neck" || crumb.OffsetX != -22 || crumb.Scale != 0.85 {
		t.Fatalf("crumb overlay %+v", crumb)
	}
	need := []string{"beanie", "sleep-mask", "hoodie", "tutu", "star-stamp", "recipe-book", "trophy-cup"}
	have := map[string]bool{}
	for _, it := range items {
		have[it.SKU] = true
	}
	for _, sku := range need {
		if !have[sku] {
			t.Fatalf("missing %s", sku)
		}
	}
	star, ok := GearLookup("star-stamp")
	if !ok || star.OffsetX != 22 || star.Scale != 0.85 {
		t.Fatalf("star overlay %+v", star)
	}
}

func TestGearSlotsAndOffsetDefaults(t *testing.T) {
	if OverlaySlotOK("aura") || OverlaySlotOK("fx") || OverlaySlotOK("hair") {
		t.Fatal("non-wearable slot accepted")
	}
	for _, slot := range OverlaySlots {
		if !OverlaySlotOK(slot) {
			t.Fatalf("wearable slot %s", slot)
		}
	}
	bad := GearItem{SKU: "chef-hat", Label: "Chef Hat", Slot: "aura", File: "aura/chef-hat.png", License: "CC0-1.0", Source: "test"}
	if err := validateGearItem(bad); err == nil {
		t.Fatal("aura slot")
	}
	it := GearItem{SKU: "chef-hat", Label: "Chef Hat", Slot: "head", File: "head/chef-hat.png", License: "CC0-1.0", Source: "test"}
	if err := validateGearItem(it); err != nil {
		t.Fatal(err)
	}
	if it.OffsetX != 0 || it.OffsetY != 0 || it.RotationDeg != 0 {
		t.Fatalf("offset defaults %+v", it)
	}
	if it.Scale != 0 {
		t.Fatalf("raw scale %+v", it)
	}
}

func TestBoundsRejectInvalid(t *testing.T) {
	ok := AvatarBounds{MinX: 10, MaxX: 20, MinY: 10, MaxY: 20, WidthRatio: 0.1, HeightRatio: 0.1, CenterX: 15}
	if !BoundsOK(ok) {
		t.Fatal("valid bounds")
	}
	nan := ok
	nan.MinX = math.NaN()
	if BoundsOK(nan) {
		t.Fatal("nan")
	}
	inf := ok
	inf.MaxX = math.Inf(1)
	if BoundsOK(inf) {
		t.Fatal("inf")
	}
	neg := ok
	neg.WidthRatio = -0.1
	if BoundsOK(neg) {
		t.Fatal("negative")
	}
	zero := ok
	zero.HeightRatio = 0
	if BoundsOK(zero) {
		t.Fatal("zero")
	}
}

func TestAnchorNudgeDefaultsAndPrecedence(t *testing.T) {
	dx, dy, scale := ResolveAnchorNudge(AvatarAnchorNudge{})
	if dx != 0 || dy != 0 || scale != 1 {
		t.Fatalf("defaults %v %v %v", dx, dy, scale)
	}
	dx, dy, scale = ResolveAnchorNudge(AvatarAnchorNudge{X: 3, Y: 4})
	if dx != 3 || dy != 4 || scale != 1 {
		t.Fatalf("legacy %v %v %v", dx, dy, scale)
	}
	dx, dy, scale = ResolveAnchorNudge(AvatarAnchorNudge{DX: 1, DY: 2, Scale: 1.1, X: 9, Y: 8})
	if dx != 1 || dy != 2 || scale != 1.1 {
		t.Fatalf("precedence %v %v %v", dx, dy, scale)
	}
}

func fileBase(url string) string {
	for i := len(url) - 1; i >= 0; i-- {
		if url[i] == '/' {
			return url[i+1:]
		}
	}
	return url
}
