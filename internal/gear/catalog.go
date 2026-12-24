// Package gear is the cosmetic shop. Prices are paid in awarded slices.
package gear

import "fmt"

// Item is one shop listing. The id is stable.
type Item struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Price    int    `json:"price"`
	Rarity   string `json:"rarity"`
	Category string `json:"category"`
	Blurb    string `json:"blurb"`
	Owned    bool   `json:"owned"`
	Equipped bool   `json:"equipped"`
}

var items = []Item{
	{ID: "jacket", Name: "Strawberry Bomber Jacket", Price: 250, Rarity: "Epic", Category: "Outfits", Blurb: "Glossy pink shell with arcade patches."},
	{ID: "whisk", Name: "Golden Whisk Trophy", Price: 120, Rarity: "Common", Category: "Objects", Blurb: "Desk flex for agents who ship clean diffs."},
	{ID: "guitar", Name: "Electric Guitar Hobby Pack", Price: 500, Rarity: "Legendary", Category: "Hobbies", Blurb: "After-hours riffs in the agent lounge."},
	{ID: "headset", Name: "Retro Arcade Headset", Price: 180, Rarity: "Rare", Category: "Objects", Blurb: "Cyan cans tuned for lobby voice chat."},
	{ID: "apron", Name: "Cozy Apron & Chef Hat", Price: 90, Rarity: "Common", Category: "Outfits", Blurb: "Starter bakery kit for new cake earners."},
	{ID: "skate", Name: "Skateboard Boost Deck", Price: 340, Rarity: "Rare", Category: "Hobbies", Blurb: "Roll between tasks with frosting grip tape."},
	{ID: "cocoa-drip", Name: "Midnight Cocoa Drip", Price: 420, Rarity: "Epic", Category: "Rare Frostings", Blurb: "Dark glaze overlay for legendary streaks."},
	{ID: "rainbow-glaze", Name: "Rainbow Sprinkle Glaze", Price: 75, Rarity: "Common", Category: "Rare Frostings", Blurb: "Party coat that pops on stream overlays."},
}

var byID = map[string]Item{}

func init() {
	for _, it := range items {
		byID[it.ID] = it
	}
}

// Catalog is the eight shop items with no ownership.
func Catalog() []Item {
	out := make([]Item, len(items))
	copy(out, items)
	return out
}

// Decorate copies the catalog and stamps ownership from st.
func Decorate(st State) []Item {
	out := Catalog()
	for i := range out {
		out[i].Owned = st.Owned[out[i].ID]
		out[i].Equipped = st.Equipped[out[i].ID]
	}
	return out
}

// Lookup returns a shop item.
func Lookup(id string) (Item, error) {
	it, ok := byID[id]
	if !ok {
		return Item{}, fmt.Errorf("gear: unknown id %q", id)
	}
	return it, nil
}
