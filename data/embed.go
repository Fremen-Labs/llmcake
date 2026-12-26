// Package data embeds the lexicon, cake catalog, and CC0 avatar portraits.
package data

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"sync"
)

//go:embed phrases.json
var phrases []byte

//go:embed cakes.json
var cakes []byte

//go:embed avatars/manifest.json
var avatarManifest []byte

//go:embed avatars/*.png avatars/*/*.png
var avatarPortraits embed.FS

// AvatarClip is one offline-baked sprite strip.
type AvatarClip struct {
	Frames      int  `json:"frames"`
	FrameWidth  int  `json:"frame_width"`
	FrameHeight int  `json:"frame_height"`
	DurationMS  int  `json:"duration_ms"`
	Loop        bool `json:"loop"`
}

// AvatarCharacter is one vendored CC0 portrait.
type AvatarCharacter struct {
	ID          string                `json:"id"`
	DisplayName string                `json:"display_name"`
	Source      string                `json:"source"`
	License     string                `json:"license"`
	Animations  map[string]AvatarClip `json:"animations,omitempty"`
}

type avatarManifestDoc struct {
	Characters []AvatarCharacter `json:"characters"`
}

var (
	avatarOnce sync.Once
	avatarList []AvatarCharacter
	avatarErr  error
)

// Phrases returns the embedded lexicon bytes.
func Phrases() []byte { return phrases }

// Cakes returns the embedded catalog bytes.
// An empty file is a startup error. The program does not invent cakes.
func Cakes() ([]byte, error) {
	if len(cakes) == 0 {
		return nil, fmt.Errorf("data: cakes.json is empty")
	}
	return cakes, nil
}

func loadAvatars() {
	avatarOnce.Do(func() {
		var doc avatarManifestDoc
		if err := json.Unmarshal(avatarManifest, &doc); err != nil {
			avatarErr = fmt.Errorf("data: avatar manifest: %w", err)
			return
		}
		if len(doc.Characters) == 0 {
			avatarErr = fmt.Errorf("data: avatar manifest is empty")
			return
		}
		avatarList = doc.Characters
	})
}

// AvatarCharacters returns the vendored portrait catalog.
func AvatarCharacters() ([]AvatarCharacter, error) {
	loadAvatars()
	if avatarErr != nil {
		return nil, avatarErr
	}
	out := make([]AvatarCharacter, len(avatarList))
	copy(out, avatarList)
	return out, nil
}

// AvatarPortrait returns the embedded PNG for id, or nil if it is missing.
func AvatarPortrait(id string) []byte {
	if id == "" {
		return nil
	}
	b, err := fs.ReadFile(avatarPortraits, "avatars/"+id+".png")
	if err != nil {
		return nil
	}
	return b
}

// AvatarSprite returns one embedded sprite strip, or nil if it is missing.
func AvatarSprite(id, clip string) []byte {
	if id == "" || clip == "" {
		return nil
	}
	b, err := fs.ReadFile(avatarPortraits, "avatars/"+id+"/"+clip+".png")
	if err != nil {
		return nil
	}
	return b
}
