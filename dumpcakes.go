package main

import (
	"fmt"
	"os"
	"path/filepath"

	"llmcake/internal/catalog"
	"llmcake/internal/svg"
)

func main() {
	raw, err := os.ReadFile("data/cakes.json")
	if err != nil {
		panic(err)
	}
	cat, err := catalog.Load(raw)
	if err != nil {
		panic(err)
	}
	want := map[string]bool{
		"baked-alaska": true, "ballokume": true, "banana-cake": true, "banh-bo": true,
		"sachertorte": true, "swiss-roll": true, "angel-food": true, "wedding-cake": true,
		"black-forest": true, "blackout-cake": true,
	}
	out := "/tmp/llmcake-svg"
	if err := os.MkdirAll(out, 0o755); err != nil {
		panic(err)
	}
	for _, c := range cat.Cakes {
		if !want[c.ID] {
			continue
		}
		body, err := svg.Render(c)
		if err != nil {
			panic(err)
		}
		if err := os.WriteFile(filepath.Join(out, c.ID+".svg"), body, 0o644); err != nil {
			panic(err)
		}
		fmt.Println(c.ID, c.Shape, c.Layers, c.Frosting, c.Topping)
	}
}
