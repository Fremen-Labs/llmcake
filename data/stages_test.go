package data

import (
	"bytes"
	"image/png"
	"testing"
)

func TestStagesEmbedded(t *testing.T) {
	list, err := StageCatalog()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 6 {
		t.Fatalf("stage count %d", len(list))
	}
	if list[0].ID != "none" || list[0].URL != "" {
		t.Fatalf("none %+v", list[0])
	}
	want := map[string]string{
		"living_room": "/v1/stages/living_room.png",
		"kitchen":     "/v1/stages/kitchen.png",
		"hallway":     "/v1/stages/hallway.png",
		"bedroom":     "/v1/stages/bedroom.png",
		"bathroom":    "/v1/stages/bathroom.png",
	}
	for _, row := range list[1:] {
		if row.URL != want[row.ID] || row.Label == "" {
			t.Fatalf("%+v", row)
		}
		pngBytes := StagePNG(row.ID)
		if len(pngBytes) < 24 || !bytes.Equal(pngBytes[:8], pngMagic) {
			t.Fatalf("%s is not a png", row.ID)
		}
		img, err := png.Decode(bytes.NewReader(pngBytes))
		if err != nil {
			t.Fatal(err)
		}
		b := img.Bounds()
		wantW, wantH := 512, 512
		if row.ID == "bedroom" || row.ID == "bathroom" || row.ID == "living_room" {
			wantH = 464
		}
		if b.Dx() != wantW || b.Dy() != wantH {
			t.Fatalf("%s size %dx%d", row.ID, b.Dx(), b.Dy())
		}
		if row.ID == "bedroom" || row.ID == "bathroom" {
			continue
		}
		seen := map[[3]uint32]struct{}{}
		for y := 0; y < b.Dy(); y++ {
			for x := 128; x < 384; x++ {
				r, g, bl, _ := img.At(x, y).RGBA()
				seen[[3]uint32{r, g, bl}] = struct{}{}
			}
		}
		if len(seen) > 8 {
			t.Fatalf("%s center colors %d", row.ID, len(seen))
		}
	}
	if StagePNG("none") != nil || StagePNG("missing") != nil {
		t.Fatal("plain or missing stage should have no png")
	}
	if !StageOK("none") || !StageOK("kitchen") || !StageOK("bedroom") || !StageOK("bathroom") || StageOK("attic") {
		t.Fatal("stage allowlist")
	}
	furn, err := FurnitureCatalog()
	if err != nil {
		t.Fatal(err)
	}
	if len(furn) < 13 {
		t.Fatalf("furniture count %d", len(furn))
	}
	sofa := FurniturePNG("sofa")
	if len(sofa) < 24 || !bytes.Equal(sofa[:8], pngMagic) {
		t.Fatal("sofa png")
	}
	img, err := png.Decode(bytes.NewReader(sofa))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 144 || img.Bounds().Dy() != 96 {
		t.Fatalf("sofa size %v", img.Bounds())
	}
	if FurniturePNG("missing") != nil || FurnitureOK("LRK") {
		t.Fatal("unknown furniture")
	}
	slots := map[string]string{}
	for _, row := range furn {
		if len(row.Rooms) == 0 || row.X < 0 || row.Y < 0 {
			t.Fatalf("slot %+v", row)
		}
		if row.ID == "sofa" {
			slot, ok := row.Slots["living_room"]
			if !ok || slot.Anchor != "bottom" || slot.BottomY <= 0 {
				t.Fatalf("living room sofa slot %+v", row.Slots)
			}
		}
		if row.ID == "bed" {
			slot, ok := row.Slots["bedroom"]
			if !ok || slot.Anchor != "bottom" || slot.BottomY != 61 || slot.Left != 38 {
				t.Fatalf("bedroom bed slot %+v", row.Slots)
			}
		}
		if row.ID == "bathtub" {
			slot, ok := row.Slots["bathroom"]
			if !ok || slot.Anchor != "bottom" || slot.BottomY != 50.5 || slot.Left != 64.5 || slot.Width != 30 {
				t.Fatalf("bathroom bathtub slot %+v", row.Slots)
			}
		}
		for _, room := range row.Rooms {
			key := room + ":" + row.ID
			if prev, ok := slots[key]; ok {
				t.Fatalf("duplicate slot %s %s", key, prev)
			}
			slots[key] = row.ID
		}
	}
}
