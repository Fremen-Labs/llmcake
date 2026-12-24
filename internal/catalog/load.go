package catalog

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"unicode/utf8"
)

// Catalog is the loaded file. Cakes is sorted by id, bytewise. SHA256 is the
// hex digest of the exact bytes passed to Load, not of the sorted form.
type Catalog struct {
	Cakes  []Cake
	SHA256 string
	byID   map[string]Cake
}

var (
	idPattern    = regexp.MustCompile(`^[a-z0-9-]{2,64}$`)
	colorPattern = regexp.MustCompile(`^#[0-9a-f]{6}$`)
	regions      = set("africa", "americas", "asia", "europe", "oceania", "multiple")
	shapes       = set("round", "square", "log", "ring", "loaf")
	bases        = set("sponge", "butter", "chocolate", "cheesecake", "fruitcake", "meringue", "yeasted", "flourless", "rice", "pastry")
	fillings     = set("none", "jam", "cream", "custard", "ganache", "fruit", "nut", "cheese", "syrup")
	frostings    = set("none", "buttercream", "whipped-cream", "ganache", "glaze", "fondant", "cream-cheese", "marzipan", "dusting", "naked")
	tops         = set("none", "fruit", "nuts", "chocolate", "sugar-dust", "meringue", "seeds", "syrup-shine")
)

type fileDoc struct {
	Version int    `json:"version"`
	Cakes   []Cake `json:"cakes"`
}

// Load parses raw. A version other than 1, an empty list, or a schema violation fails the load.
func Load(raw []byte) (*Catalog, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var doc fileDoc
	if err := dec.Decode(&doc); err != nil {
		return nil, fmt.Errorf("catalog: decode: %w", err)
	}
	if dec.More() {
		return nil, fmt.Errorf("catalog: trailing data")
	}
	if doc.Version != 1 {
		return nil, fmt.Errorf("catalog: version %d", doc.Version)
	}
	if len(doc.Cakes) == 0 {
		return nil, fmt.Errorf("catalog: empty")
	}
	byID := make(map[string]Cake, len(doc.Cakes))
	for i := range doc.Cakes {
		if err := validate(&doc.Cakes[i]); err != nil {
			return nil, err
		}
		if _, ok := byID[doc.Cakes[i].ID]; ok {
			return nil, fmt.Errorf("catalog: duplicate id %q", doc.Cakes[i].ID)
		}
		byID[doc.Cakes[i].ID] = doc.Cakes[i]
	}
	sort.Slice(doc.Cakes, func(i, j int) bool {
		return doc.Cakes[i].ID < doc.Cakes[j].ID
	})
	sum := sha256.Sum256(raw)
	return &Catalog{
		Cakes:  doc.Cakes,
		SHA256: hex.EncodeToString(sum[:]),
		byID:   byID,
	}, nil
}

// Get returns the cake with that id. The boolean is false when the id is absent.
func (c *Catalog) Get(id string) (Cake, bool) {
	if c == nil {
		return Cake{}, false
	}
	ck, ok := c.byID[id]
	return ck, ok
}

// ValidID reports whether id matches the cake id grammar.
func ValidID(id string) bool {
	return idPattern.MatchString(id)
}

func validate(c *Cake) error {
	if !idPattern.MatchString(c.ID) {
		return fmt.Errorf("catalog: id %q", c.ID)
	}
	if c.Name == "" {
		return fmt.Errorf("catalog: cake %q: empty name", c.ID)
	}
	for _, r := range c.Name {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("catalog: cake %q: name has a control character", c.ID)
		}
	}
	if c.Origin == "" {
		return fmt.Errorf("catalog: cake %q: empty origin", c.ID)
	}
	if _, ok := regions[c.Region]; !ok {
		return fmt.Errorf("catalog: cake %q: region %q", c.ID, c.Region)
	}
	n := utf8.RuneCountInString(c.Description)
	if n < 40 || n > 200 || !endsWithPeriod(c.Description) {
		return fmt.Errorf("catalog: cake %q: description length %d", c.ID, n)
	}
	if _, ok := shapes[c.Shape]; !ok {
		return fmt.Errorf("catalog: cake %q: shape %q", c.ID, c.Shape)
	}
	if c.Layers < 1 || c.Layers > 12 {
		return fmt.Errorf("catalog: cake %q: layers %d", c.ID, c.Layers)
	}
	if _, ok := bases[c.Base]; !ok {
		return fmt.Errorf("catalog: cake %q: base %q", c.ID, c.Base)
	}
	if _, ok := fillings[c.Filling]; !ok {
		return fmt.Errorf("catalog: cake %q: filling %q", c.ID, c.Filling)
	}
	if _, ok := frostings[c.Frosting]; !ok {
		return fmt.Errorf("catalog: cake %q: frosting %q", c.ID, c.Frosting)
	}
	if _, ok := tops[c.Topping]; !ok {
		return fmt.Errorf("catalog: cake %q: topping %q", c.ID, c.Topping)
	}
	if _, ok := tops[c.Garnish]; !ok {
		return fmt.Errorf("catalog: cake %q: garnish %q", c.ID, c.Garnish)
	}
	for _, pair := range []struct{ name, val string }{
		{"crumb", c.Colors.Crumb},
		{"frosting", c.Colors.Frosting},
		{"filling", c.Colors.Filling},
		{"accent", c.Colors.Accent},
	} {
		if !colorPattern.MatchString(pair.val) {
			return fmt.Errorf("catalog: cake %q: color %s %q", c.ID, pair.name, pair.val)
		}
	}
	u, err := url.Parse(c.Source)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return fmt.Errorf("catalog: cake %q: source %q", c.ID, c.Source)
	}
	return nil
}

func endsWithPeriod(s string) bool {
	return len(s) > 0 && s[len(s)-1] == '.'
}

func set(items ...string) map[string]struct{} {
	m := make(map[string]struct{}, len(items))
	for _, it := range items {
		m[it] = struct{}{}
	}
	return m
}
