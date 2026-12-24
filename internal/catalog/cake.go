// Package catalog parses and validates the cake file.
package catalog

// Cake is the only cake struct. Later packages import this type.
type Cake struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Origin      string `json:"origin"`
	Region      string `json:"region"`
	Description string `json:"description"`
	Shape       string `json:"shape"`
	Layers      int    `json:"layers"`
	Base        string `json:"base"`
	Filling     string `json:"filling"`
	Frosting    string `json:"frosting"`
	Topping     string `json:"topping"`
	Garnish     string `json:"garnish"`
	Colors      Colors `json:"colors"`
	Source      string `json:"source"`
}

// Colors are four lowercase hex colors used by the page and, later, the renderer.
type Colors struct {
	Crumb    string `json:"crumb"`
	Frosting string `json:"frosting"`
	Filling  string `json:"filling"`
	Accent   string `json:"accent"`
}
