package data

import (
	"bytes"
	"io/fs"
	"regexp"
	"testing"
)

var avatarID = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

func TestAvatarPortraitsEmbedded(t *testing.T) {
	chars, err := AvatarCharacters()
	if err != nil {
		t.Fatal(err)
	}
	if len(chars) != 185 {
		t.Fatalf("character count %d", len(chars))
	}
	seen := map[string]bool{}
	for _, c := range chars {
		if c.License != "CC0-1.0" || c.ID == "" || c.DisplayName == "" || c.Source == "" {
			t.Fatalf("%+v", c)
		}
		if !avatarID.MatchString(c.ID) {
			t.Fatalf("id %q", c.ID)
		}
		if seen[c.ID] {
			t.Fatalf("duplicate id %q", c.ID)
		}
		seen[c.ID] = true
		png := AvatarPortrait(c.ID)
		if len(png) < 8 || !bytes.Equal(png[:8], []byte("\x89PNG\r\n\x1a\n")) {
			t.Fatalf("%s is not a png", c.ID)
		}
		if c.Animations == nil {
			t.Fatalf("%s missing animations", c.ID)
		}
		if c.Bounds == nil || !BoundsOK(*c.Bounds) || c.BoundsSource != "idle-median" {
			t.Fatalf("%s bounds %+v %q", c.ID, c.Bounds, c.BoundsSource)
		}
		for _, clip := range []string{"idle", "wave", "celebrate", "floss", "shuffle", "victory"} {
			meta, ok := c.Animations[clip]
			if !ok || meta.Frames < 8 || meta.FrameWidth != 256 || meta.FrameHeight != 256 || meta.DurationMS <= 0 {
				t.Fatalf("%s %s %+v", c.ID, clip, meta)
			}
			sheet := AvatarSprite(c.ID, clip)
			if len(sheet) < 24 || !bytes.Equal(sheet[:8], []byte("\x89PNG\r\n\x1a\n")) {
				t.Fatalf("%s %s is not a png", c.ID, clip)
			}
			w, h := pngSize(sheet)
			if w != meta.Frames*meta.FrameWidth || h != meta.FrameHeight {
				t.Fatalf("%s %s size %dx%d", c.ID, clip, w, h)
			}
		}
	}
	entries, err := fs.ReadDir(avatarPortraits, "avatars")
	if err != nil {
		t.Fatal(err)
	}
	pngs := 0
	dirs := 0
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() {
			if !seen[name] {
				t.Fatalf("sprite dir %s missing from manifest", name)
			}
			clips, err := fs.ReadDir(avatarPortraits, "avatars/"+name)
			if err != nil {
				t.Fatal(err)
			}
			if len(clips) != 6 {
				t.Fatalf("%s sprite files %d", name, len(clips))
			}
			dirs++
			continue
		}
		if len(name) < 5 || name[len(name)-4:] != ".png" {
			t.Fatalf("unexpected embed %s", name)
		}
		id := name[:len(name)-4]
		if !seen[id] {
			t.Fatalf("png %s missing from manifest", name)
		}
		pngs++
	}
	if pngs != len(chars) {
		t.Fatalf("png count %d manifest %d", pngs, len(chars))
	}
	if dirs != len(chars) {
		t.Fatalf("sprite dir count %d manifest %d", dirs, len(chars))
	}
	if AvatarPortrait("missing") != nil {
		t.Fatal("missing portrait should be nil")
	}
	if AvatarSprite("missing", "idle") != nil {
		t.Fatal("missing sprite should be nil")
	}
}

func TestAvatarAliasesResolveLegacyVoxelIDs(t *testing.T) {
	aliases, err := AvatarAliases()
	if err != nil {
		t.Fatal(err)
	}
	if len(aliases) != 31 {
		t.Fatalf("alias count %d", len(aliases))
	}
	chars, err := AvatarCharacters()
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	for _, c := range chars {
		known[c.ID] = true
		if len(c.ID) >= 6 && c.ID[len(c.ID)-6:] == "-voxel" {
			t.Fatalf("manifest still uses legacy id %q", c.ID)
		}
	}
	for old, next := range aliases {
		if CanonicalAvatarID(old) != next {
			t.Fatalf("%s -> %s, got %s", old, next, CanonicalAvatarID(old))
		}
		if !known[next] {
			t.Fatalf("alias %s points at missing id %s", old, next)
		}
		if known[old] {
			t.Fatalf("legacy id %s is still a manifest id", old)
		}
		if len(AvatarPortrait(old)) < 8 {
			t.Fatalf("legacy portrait %s missing", old)
		}
		if len(AvatarSprite(old, "idle")) < 8 {
			t.Fatalf("legacy sprite %s missing", old)
		}
	}
	if CanonicalAvatarID("witch") != "witch" {
		t.Fatal("canonical id should stay put")
	}
}

func pngSize(b []byte) (int, int) {
	w := int(b[16])<<24 | int(b[17])<<16 | int(b[18])<<8 | int(b[19])
	h := int(b[20])<<24 | int(b[21])<<16 | int(b[22])<<8 | int(b[23])
	return w, h
}
