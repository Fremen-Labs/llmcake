package data

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMedianIdleBoundsRejectsCorruptPNG(t *testing.T) {
	if _, err := MedianIdleBounds([]byte("not a png"), 8); err == nil {
		t.Fatal("corrupt png")
	}
}

func TestMedianIdleBoundsManifestIdle(t *testing.T) {
	chars, err := AvatarCharacters()
	if err != nil {
		t.Fatal(err)
	}
	if len(chars) != 187 {
		t.Fatalf("count %d", len(chars))
	}
	for _, c := range chars {
		png := AvatarSprite(c.ID, "idle")
		if len(png) == 0 {
			t.Fatalf("%s missing idle", c.ID)
		}
		box, err := MedianIdleBounds(png, c.Animations["idle"].Frames)
		if err != nil {
			t.Fatalf("%s %v", c.ID, err)
		}
		if c.Bounds == nil || *c.Bounds != box {
			t.Fatalf("%s baked %+v live %+v", c.ID, c.Bounds, box)
		}
	}
}

func TestBakeMissingIdleFails(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), []byte(`{"characters":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	png := AvatarSprite("aesthetica", "idle")
	if _, err := MedianIdleBounds(png[:8], 8); err == nil {
		t.Fatal("truncated png")
	}
}
