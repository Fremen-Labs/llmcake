package data

import (
	"bytes"
	"testing"
)

func TestGearLibraryEmbedded(t *testing.T) {
	items, err := GearCatalog()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) < 1 {
		t.Fatal("empty gear catalog")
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
}

func fileBase(url string) string {
	for i := len(url) - 1; i >= 0; i-- {
		if url[i] == '/' {
			return url[i+1:]
		}
	}
	return url
}
