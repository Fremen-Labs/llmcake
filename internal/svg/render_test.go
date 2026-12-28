package svg

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"llmcake/internal/catalog"
)

func TestRenderRejectsUnsafeMarkup(t *testing.T) {
	c := sample()
	c.Name = `Cake <script>alert(1)</script>`
	c.Description = "A short original sentence about a cake that stays out of the picture."
	body, err := Render(c)
	if err != nil {
		t.Fatal(err)
	}
	s := string(body)
	if strings.Contains(s, "<script") || strings.Contains(s, "foreignObject") || strings.Contains(s, c.Name) {
		t.Fatalf("markup leaked user text: %s", s)
	}
	if !strings.Contains(s, `fill="#3b2414"`) || !strings.Contains(s, `fill="#241824"`) {
		t.Fatalf("missing sticker colors: %s", s)
	}
	if strings.Contains(s, "<circle") || strings.Contains(s, "<ellipse") || strings.Contains(s, "<path") {
		t.Fatalf("cake sticker is not pixel art: %s", s)
	}
	if !strings.Contains(s, `shape-rendering="crispEdges"`) {
		t.Fatalf("missing crisp pixel edges: %s", s)
	}
}

func TestRenderEveryShape(t *testing.T) {
	for _, shape := range []string{"round", "square", "log", "ring", "loaf"} {
		c := sample()
		c.Shape = shape
		if _, err := Render(c); err != nil {
			t.Fatalf("%s: %v", shape, err)
		}
	}
}

func TestRenderCatalog(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "data", "cakes.json"))
	if err != nil {
		t.Fatal(err)
	}
	cat, err := catalog.Load(raw)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cat.Cakes {
		body, err := Render(c)
		if err != nil {
			t.Fatalf("%s: %v", c.ID, err)
		}
		if !strings.Contains(string(body), `fill="#241824"`) {
			t.Fatalf("%s missing outline", c.ID)
		}
	}
}

func TestRenderRejectsBadColor(t *testing.T) {
	c := sample()
	c.Colors.Crumb = "#GGGGGG"
	if _, err := Render(c); err == nil {
		t.Fatal("expected error")
	}
}

func TestWriteLocalCatalog(t *testing.T) {
	if os.Getenv("LLMCAKE_WRITE_SVG") == "" {
		t.Skip()
	}
	raw, err := os.ReadFile(filepath.Join("..", "..", "data", "cakes.json"))
	if err != nil {
		t.Fatal(err)
	}
	cat, err := catalog.Load(raw)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join("..", "..", "data", "svg")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, c := range cat.Cakes {
		body, err := Render(c)
		if err != nil {
			t.Fatal(c.ID, err)
		}
		if err := os.WriteFile(filepath.Join(dir, c.ID+".svg"), body, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if len(cat.Cakes) < 200 {
		t.Fatalf("catalog %d", len(cat.Cakes))
	}
}

func sample() catalog.Cake {
	return catalog.Cake{
		ID: "black-forest", Name: "Black Forest", Origin: "Germany", Region: "europe",
		Description: "A layered chocolate sponge with cream and cherries under a dark glaze.",
		Shape:       "round", Layers: 3, Base: "chocolate", Filling: "cream",
		Frosting: "whipped-cream", Topping: "fruit", Garnish: "chocolate",
		Colors: catalog.Colors{Crumb: "#3b2414", Frosting: "#f4f1ea", Filling: "#f2e6d0", Accent: "#8d2f2f"},
		Source: "https://en.wikipedia.org/wiki/Black_Forest_gateau",
	}
}
