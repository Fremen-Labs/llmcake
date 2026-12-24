package catalog

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"llmcake/data"
)

const examples = `{
  "version": 1,
  "cakes": [
    {
      "id": "sachertorte",
      "name": "Sachertorte",
      "origin": "Austria",
      "region": "europe",
      "description": "A dense Viennese chocolate cake with apricot jam under a dark chocolate glaze.",
      "shape": "round",
      "layers": 2,
      "base": "chocolate",
      "filling": "jam",
      "frosting": "glaze",
      "topping": "none",
      "garnish": "none",
      "colors": {
        "crumb": "#3b2414",
        "frosting": "#2a1810",
        "filling": "#d0893a",
        "accent": "#f2e6d0"
      },
      "source": "https://en.wikipedia.org/wiki/Sachertorte"
    },
    {
      "id": "black-forest",
      "name": "Black Forest cake",
      "origin": "Germany",
      "region": "europe",
      "description": "A German chocolate layer cake with cherries, whipped cream, and kirsch.",
      "shape": "round",
      "layers": 3,
      "base": "chocolate",
      "filling": "cream",
      "frosting": "whipped-cream",
      "topping": "fruit",
      "garnish": "chocolate",
      "colors": {
        "crumb": "#2a140c",
        "frosting": "#f7f1ea",
        "filling": "#f7f1ea",
        "accent": "#8e1b2c"
      },
      "source": "https://en.wikipedia.org/wiki/Black_Forest_gateau"
    }
  ]
}`

func TestExamples(t *testing.T) {
	cat, err := Load([]byte(examples))
	if err != nil {
		t.Fatal(err)
	}
	if len(cat.Cakes) != 2 {
		t.Fatalf("len %d", len(cat.Cakes))
	}
	if cat.Cakes[0].ID != "black-forest" || cat.Cakes[1].ID != "sachertorte" {
		t.Fatalf("order %s %s", cat.Cakes[0].ID, cat.Cakes[1].ID)
	}
	sum := sha256.Sum256([]byte(examples))
	if cat.SHA256 != hex.EncodeToString(sum[:]) {
		t.Fatalf("sha %s", cat.SHA256)
	}
	ck, ok := cat.Get("sachertorte")
	if !ok || ck.Origin != "Austria" || ck.Name != "Sachertorte" {
		t.Fatalf("get %+v %v", ck, ok)
	}
}

func TestFileOrderDoesNotMatter(t *testing.T) {
	rev := `{
	  "version": 1,
	  "cakes": [
	    {"id":"zz","name":"ZZ Cake Name Here","origin":"Austria","region":"europe","description":"A dense Viennese chocolate cake with apricot jam under a dark chocolate glaze.","shape":"round","layers":2,"base":"chocolate","filling":"jam","frosting":"glaze","topping":"none","garnish":"none","colors":{"crumb":"#3b2414","frosting":"#2a1810","filling":"#d0893a","accent":"#f2e6d0"},"source":"https://en.wikipedia.org/wiki/Sachertorte"},
	    {"id":"aa","name":"AA Cake Name Here","origin":"Austria","region":"europe","description":"A dense Viennese chocolate cake with apricot jam under a dark chocolate glaze.","shape":"round","layers":2,"base":"chocolate","filling":"jam","frosting":"glaze","topping":"none","garnish":"none","colors":{"crumb":"#3b2414","frosting":"#2a1810","filling":"#d0893a","accent":"#f2e6d0"},"source":"https://en.wikipedia.org/wiki/Sachertorte"}
	  ]
	}`
	cat, err := Load([]byte(rev))
	if err != nil {
		t.Fatal(err)
	}
	if cat.Cakes[0].ID != "aa" || cat.Cakes[1].ID != "zz" {
		t.Fatalf("order %s %s", cat.Cakes[0].ID, cat.Cakes[1].ID)
	}
}

func TestRejects(t *testing.T) {
	if _, err := Load([]byte(`{"version":1,"cakes":[]}`)); err == nil {
		t.Fatal("empty catalog")
	}
	if _, err := Load([]byte(`{"cakes":[{"id":"ab"}]}`)); err == nil {
		t.Fatal("missing version")
	}
	badName := strings.Replace(examples, "Sachertorte", "Sacher\ntorte", 1)
	if _, err := Load([]byte(badName)); err == nil {
		t.Fatal("control name")
	}
	dup := strings.Replace(examples, "black-forest", "sachertorte", 1)
	if _, err := Load([]byte(dup)); err == nil {
		t.Fatal("duplicate")
	}
	httpSrc := strings.Replace(examples, "https://", "http://", 1)
	if _, err := Load([]byte(httpSrc)); err == nil {
		t.Fatal("http source")
	}
	short := strings.Replace(examples, "A dense Viennese chocolate cake with apricot jam under a dark chocolate glaze.", "Too short.", 1)
	if _, err := Load([]byte(short)); err == nil {
		t.Fatal("short description")
	}
	upper := strings.Replace(examples, "#3b2414", "#3B2414", 1)
	if _, err := Load([]byte(upper)); err == nil {
		t.Fatal("upper color")
	}
	withExtra := strings.Replace(examples, `"id": "sachertorte"`, `"id": "sachertorte", "extra": 1`, 1)
	if _, err := Load([]byte(withExtra)); err == nil {
		t.Fatal("extra field")
	}
}

func TestEmbeddedProductionCatalog(t *testing.T) {
	b, err := data.Cakes()
	if err != nil {
		t.Fatal(err)
	}
	cat, err := Load(b)
	if err != nil {
		t.Fatal(err)
	}
	if len(cat.Cakes) < 200 {
		t.Fatalf("production catalog has %d cakes, want at least 200", len(cat.Cakes))
	}
}
