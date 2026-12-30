// Package data embeds the lexicon and cake catalog for both native and WASM builds.
package data

import (
	_ "embed"
	"fmt"
)

//go:embed phrases.json
var phrases []byte

//go:embed cakes.json
var cakes []byte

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
