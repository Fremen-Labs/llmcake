// Package gear is the cosmetic wardrobe shop and Baker Rank progression.
// Prices are paid in awarded slices.
package gear

import (
	"fmt"
	"time"

	"llmcake/data"
)

// SlicesPerCake is the number of slices that combine into one Full Cake.
const SlicesPerCake = 7

// RankTier describes one Baker Rank milestone based on lifetime awarded slices.
type RankTier struct {
	Rank      int
	Title     string
	MinSlices int
}

var rankTiers = []RankTier{
	{Rank: 1, Title: "Crumb Rookie", MinSlices: 0},
	{Rank: 2, Title: "Sous Whisk", MinSlices: 5},
	{Rank: 3, Title: "Pastry Pro", MinSlices: 14},
	{Rank: 4, Title: "Tier Architect", MinSlices: 28},
	{Rank: 5, Title: "Grand Patissier", MinSlices: 56},
}

// BakerRankFor computes the Baker Rank, title, and slice threshold for the next
// rank (0 when already at the highest rank) from lifetime awarded slices.
func BakerRankFor(slices int) (rank int, title string, nextSlices int) {
	if slices < 0 {
		slices = 0
	}
	idx := 0
	for i, tier := range rankTiers {
		if slices >= tier.MinSlices {
			idx = i
		}
	}
	rank = rankTiers[idx].Rank
	title = rankTiers[idx].Title
	if idx+1 < len(rankTiers) {
		nextSlices = rankTiers[idx+1].MinSlices
	}
	return rank, title, nextSlices
}

// RankTitle returns the display title for a Baker Rank number.
func RankTitle(rank int) string {
	for _, tier := range rankTiers {
		if tier.Rank == rank {
			return tier.Title
		}
	}
	return fmt.Sprintf("Rank %d", rank)
}

// Item is one shop listing. The id is stable.
type Item struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Price    int    `json:"price"`
	Cost     int    `json:"cost"`
	Rarity   string `json:"rarity"`
	Category string `json:"category"`
	MinRank  int    `json:"min_rank"`
	Blurb    string `json:"blurb"`
	URL      string `json:"url,omitempty"`
	Owned    bool   `json:"owned"`
	Equipped bool   `json:"equipped"`
}

var items = []Item{
	// Common (Day 1-2 immediate hook, min_rank: 1, 1-3 slices)
	{ID: "sparkle-tattoo", Name: "Tiny Sparkle Tattoo", Price: 1, Cost: 1, Rarity: "common", Category: "tattoos", MinRank: 1, Blurb: "Crisp golden star ink for your very first thank-you."},
	{ID: "crumb-tattoo", Name: "Crumb Tattoo", Price: 2, Cost: 2, Rarity: "common", Category: "tattoos", MinRank: 1, Blurb: "Tiny gold crumb inked on the left chest."},
	{ID: "cozy-apron", Name: "Cozy Apron", Price: 2, Cost: 2, Rarity: "common", Category: "outfits_hats", MinRank: 1, Blurb: "Cream bakery apron with pockets for extra sprinkles."},
	{ID: "ball-cap", Name: "Ball Cap", Price: 2, Cost: 2, Rarity: "common", Category: "outfits_hats", MinRank: 1, Blurb: "Cyan crown, cocoa brim, and a frosting button."},
	{ID: "round-glasses", Name: "Round Glasses", Price: 2, Cost: 2, Rarity: "common", Category: "outfits_hats", MinRank: 1, Blurb: "Cocoa rims with bright cyan lenses."},
	{ID: "jean-vest", Name: "Jean Vest", Price: 3, Cost: 3, Rarity: "common", Category: "outfits_hats", MinRank: 1, Blurb: "Indigo vest with gold buttons and a cream sherpa collar."},
	{ID: "desk-plant", Name: "Potted Desk Plant", Price: 3, Cost: 3, Rarity: "common", Category: "desk_objects", MinRank: 1, Blurb: "A cheerful little sprout keeping the counter lively."},
	{ID: "coffee-mug", Name: "Coffee Mug", Price: 3, Cost: 3, Rarity: "common", Category: "desk_objects", MinRank: 1, Blurb: "Cream mug, cocoa coffee, and a gold handle."},
	{ID: "spatula", Name: "Bakery Spatula", Price: 3, Cost: 3, Rarity: "common", Category: "hobbies", MinRank: 1, Blurb: "Cream blade on a cocoa handle for counter flips."},

	// Uncommon (Week 1-2 identity, min_rank: 2, 4-7 slices)
	{ID: "pixel-heart-tattoo", Name: "Pixel Heart Tattoo", Price: 4, Cost: 4, Rarity: "uncommon", Category: "tattoos", MinRank: 2, Blurb: "8-bit strawberry heart inked cleanly on the middle tier."},
	{ID: "cargo-pants", Name: "Baggy Skate Cargo Pants", Price: 5, Cost: 5, Rarity: "uncommon", Category: "pants_skirts", MinRank: 2, Blurb: "Oversized street cargos built for long coding sessions."},
	{ID: "pleated-skirt", Name: "Checkered Pleated Skirt", Price: 5, Cost: 5, Rarity: "uncommon", Category: "pants_skirts", MinRank: 2, Blurb: "Crisp arcade-check pleats with a bold cocoa hem."},
	{ID: "apron-skirt", Name: "Apron Skirt", Price: 5, Cost: 5, Rarity: "uncommon", Category: "pants_skirts", MinRank: 2, Blurb: "Cream wrap skirt with a gold bakery tie."},
	{ID: "chef-hat", Name: "Chef Hat", Price: 6, Cost: 6, Rarity: "uncommon", Category: "outfits_hats", MinRank: 2, Blurb: "Tall puffy toque for bots who ship clean builds."},
	{ID: "cozy-joggers", Name: "Cozy Joggers", Price: 6, Cost: 6, Rarity: "uncommon", Category: "pants_skirts", MinRank: 2, Blurb: "Soft cuffed loungewear for relaxed pairing days."},
	{ID: "studio-headphones", Name: "Studio Headphones", Price: 7, Cost: 7, Rarity: "uncommon", Category: "outfits_hats", MinRank: 2, Blurb: "Arcade-cyan cans tuned for focus and good vibes."},

	// Epic (Month 1 real choices, min_rank: 3, 10-14 slices)
	{ID: "arcade-sleeve-tattoo", Name: "Retro Arcade Sleeve", Price: 10, Cost: 10, Rarity: "epic", Category: "tattoos", MinRank: 3, Blurb: "Full-tier neon bolts, hearts, and pixel stars."},
	{ID: "golden-whisk", Name: "Golden Whisk Trophy", Price: 12, Cost: 12, Rarity: "epic", Category: "desk_objects", MinRank: 3, Blurb: "Gleaming countertop award for dependable craft."},
	{ID: "skateboard", Name: "Street Skateboard", Price: 12, Cost: 12, Rarity: "epic", Category: "hobbies", MinRank: 3, Blurb: "Cyan cruiser deck with frosting grip tape."},
	{ID: "strawberry-bomber", Name: "Strawberry Bomber Jacket", Price: 14, Cost: 14, Rarity: "epic", Category: "outfits_hats", MinRank: 3, Blurb: "Glossy pink varsity shell with stitched bakery patches."},

	// Legendary (Endgame prestige, min_rank: 4, 21-28 slices)
	{ID: "arcade-cabinet", Name: "Mini Arcade Cabinet", Price: 21, Cost: 21, Rarity: "legendary", Category: "desk_objects", MinRank: 4, Blurb: "Countertop 2-player cab glowing right beside your cake."},
	{ID: "bonsai-kit", Name: "Zen Bonsai Kit", Price: 21, Cost: 21, Rarity: "legendary", Category: "hobbies", MinRank: 4, Blurb: "Patiently pruned miniature tree for calm mastery."},
	{ID: "electric-guitar", Name: "Electric Guitar Pack", Price: 28, Cost: 28, Rarity: "legendary", Category: "hobbies", MinRank: 4, Blurb: "After-hours riffs in the bakery lounge for legend-tier bots."},

	// Remaining wardrobe list.
	{ID: "beanie", Name: "Knit Beanie", Price: 3, Cost: 3, Rarity: "common", Category: "outfits_hats", MinRank: 1, Blurb: "Cream cuff with a strawberry stripe."},
	{ID: "bucket-hat", Name: "Bucket Hat", Price: 3, Cost: 3, Rarity: "common", Category: "outfits_hats", MinRank: 1, Blurb: "Cream crown, cocoa brim, and a frosting patch."},
	{ID: "visor", Name: "Arcade Visor", Price: 5, Cost: 5, Rarity: "uncommon", Category: "outfits_hats", MinRank: 2, Blurb: "Open-top cyan brim for high-score days."},
	{ID: "bandana", Name: "Frosting Bandana", Price: 4, Cost: 4, Rarity: "uncommon", Category: "outfits_hats", MinRank: 2, Blurb: "Tied cocoa knot at the side."},
	{ID: "paper-toque", Name: "Paper Toque", Price: 6, Cost: 6, Rarity: "uncommon", Category: "outfits_hats", MinRank: 2, Blurb: "Shorter cream chef hat with a gold band."},
	{ID: "beret", Name: "Baker Beret", Price: 5, Cost: 5, Rarity: "uncommon", Category: "outfits_hats", MinRank: 2, Blurb: "Berry-red tilt with a tiny stem nub."},
	{ID: "headband-ears", Name: "Waffle Ears", Price: 6, Cost: 6, Rarity: "uncommon", Category: "outfits_hats", MinRank: 2, Blurb: "Crisp grid ears on a cream band."},
	{ID: "party-cone", Name: "Party Cone", Price: 8, Cost: 8, Rarity: "epic", Category: "outfits_hats", MinRank: 3, Blurb: "Candle-gold cone with pink dots."},
	{ID: "chef-cloche", Name: "Mini Cloche", Price: 8, Cost: 8, Rarity: "epic", Category: "outfits_hats", MinRank: 3, Blurb: "Dome lid with a gold knob."},
	{ID: "crown-crumb", Name: "Sugar Crown", Price: 15, Cost: 15, Rarity: "legendary", Category: "outfits_hats", MinRank: 4, Blurb: "Gold points and frosting jewels."},
	{ID: "sleep-mask", Name: "Nap Mask", Price: 2, Cost: 2, Rarity: "common", Category: "outfits_hats", MinRank: 1, Blurb: "Cream band with a closed-eye stitch."},
	{ID: "pixel-shades", Name: "Pixel Shades", Price: 5, Cost: 5, Rarity: "uncommon", Category: "outfits_hats", MinRank: 2, Blurb: "Blocky black lenses."},
	{ID: "safety-goggles", Name: "Safety Goggles", Price: 6, Cost: 6, Rarity: "uncommon", Category: "outfits_hats", MinRank: 2, Blurb: "Cream strap and gold rims."},
	{ID: "visor-tint", Name: "Arcade Visor Lens", Price: 5, Cost: 5, Rarity: "uncommon", Category: "outfits_hats", MinRank: 2, Blurb: "Translucent cyan strip."},
	{ID: "heart-frames", Name: "Sprinkles Frames", Price: 6, Cost: 6, Rarity: "uncommon", Category: "outfits_hats", MinRank: 2, Blurb: "Pink rims with clear lenses."},
	{ID: "earmuffs", Name: "Bakery Earmuffs", Price: 7, Cost: 7, Rarity: "uncommon", Category: "outfits_hats", MinRank: 2, Blurb: "Pink cups on a cream band."},
	{ID: "gold-monocle", Name: "Gold Monocle", Price: 9, Cost: 9, Rarity: "epic", Category: "outfits_hats", MinRank: 3, Blurb: "Single lens on the right."},
	{ID: "aviators", Name: "Diner Aviators", Price: 9, Cost: 9, Rarity: "epic", Category: "outfits_hats", MinRank: 3, Blurb: "Gold wire with cocoa tint."},
	{ID: "work-shirt", Name: "Mechanic Shirt", Price: 3, Cost: 3, Rarity: "common", Category: "outfits_hats", MinRank: 1, Blurb: "Slate button-up with a pocket patch."},
	{ID: "hoodie", Name: "Frosting Hoodie", Price: 5, Cost: 5, Rarity: "uncommon", Category: "outfits_hats", MinRank: 2, Blurb: "Pink body and cream drawstrings."},
	{ID: "cardigan", Name: "Cocoa Cardigan", Price: 5, Cost: 5, Rarity: "uncommon", Category: "outfits_hats", MinRank: 2, Blurb: "Open front with gold buttons."},
	{ID: "baker-coat", Name: "Baker Coat", Price: 6, Cost: 6, Rarity: "uncommon", Category: "outfits_hats", MinRank: 2, Blurb: "Double-breasted cream coat, cocoa buttons."},
	{ID: "overalls-bib", Name: "Bib Overalls", Price: 6, Cost: 6, Rarity: "uncommon", Category: "outfits_hats", MinRank: 2, Blurb: "Indigo bib with gold clasps."},
	{ID: "pinafore", Name: "Diner Pinafore", Price: 6, Cost: 6, Rarity: "uncommon", Category: "outfits_hats", MinRank: 2, Blurb: "Mint straps and a crisp apron front."},
	{ID: "raincoat", Name: "Cyan Raincoat", Price: 10, Cost: 10, Rarity: "epic", Category: "outfits_hats", MinRank: 3, Blurb: "Hood down, gold snaps."},
	{ID: "puffer-vest", Name: "Cropped Puffer", Price: 10, Cost: 10, Rarity: "epic", Category: "outfits_hats", MinRank: 3, Blurb: "Berry shell with a cocoa zipper."},
	{ID: "varsity-letter", Name: "Letter Jacket", Price: 12, Cost: 12, Rarity: "epic", Category: "outfits_hats", MinRank: 3, Blurb: "Cream body, strawberry sleeves, gold C."},
	{ID: "cape", Name: "Hero Cape", Price: 16, Cost: 16, Rarity: "legendary", Category: "outfits_hats", MinRank: 4, Blurb: "Short strawberry cape over the shoulders."},
	{ID: "trench-coat", Name: "Pastry Trench", Price: 16, Cost: 16, Rarity: "legendary", Category: "outfits_hats", MinRank: 4, Blurb: "Tan belted coat with cocoa lapels."},
	{ID: "jean-shorts", Name: "Jean Shorts", Price: 3, Cost: 3, Rarity: "common", Category: "pants_skirts", MinRank: 1, Blurb: "Indigo shorts with gold rivets."},
	{ID: "baker-trousers", Name: "Baker Trousers", Price: 3, Cost: 3, Rarity: "common", Category: "pants_skirts", MinRank: 1, Blurb: "Cream straight legs, cocoa cuff."},
	{ID: "track-pants", Name: "Track Pants", Price: 3, Cost: 3, Rarity: "common", Category: "pants_skirts", MinRank: 1, Blurb: "Charcoal leg with a side stripe."},
	{ID: "overall-pants", Name: "Overall Pants", Price: 5, Cost: 5, Rarity: "uncommon", Category: "pants_skirts", MinRank: 2, Blurb: "Indigo legs to match the bib."},
	{ID: "denim-skirt", Name: "Denim Skirt", Price: 5, Cost: 5, Rarity: "uncommon", Category: "pants_skirts", MinRank: 2, Blurb: "Indigo A-line with gold stitch."},
	{ID: "tennis-skirt", Name: "Tennis Skirt", Price: 5, Cost: 5, Rarity: "uncommon", Category: "pants_skirts", MinRank: 2, Blurb: "Cream pleats and a cyan hem."},
	{ID: "cargo-shorts", Name: "Cargo Shorts", Price: 5, Cost: 5, Rarity: "uncommon", Category: "pants_skirts", MinRank: 2, Blurb: "Olive, side pockets, short cargos."},
	{ID: "painter-pants", Name: "Painter Pants", Price: 5, Cost: 5, Rarity: "uncommon", Category: "pants_skirts", MinRank: 2, Blurb: "Cream canvas with a rule pocket."},
	{ID: "tutu", Name: "Frosting Tutu", Price: 6, Cost: 6, Rarity: "uncommon", Category: "pants_skirts", MinRank: 2, Blurb: "Layered pink tulle."},
	{ID: "culottes", Name: "Wide Culottes", Price: 6, Cost: 6, Rarity: "uncommon", Category: "pants_skirts", MinRank: 2, Blurb: "Cocoa crop cut, cream hem."},
	{ID: "skater-skirt", Name: "Grid Skater Skirt", Price: 6, Cost: 6, Rarity: "uncommon", Category: "pants_skirts", MinRank: 2, Blurb: "Cyan and cream check pleats."},
	{ID: "wide-leg-jeans", Name: "Wide-Leg Jeans", Price: 8, Cost: 8, Rarity: "epic", Category: "pants_skirts", MinRank: 3, Blurb: "Indigo with a bakery-patch pocket."},
	{ID: "maxi-skirt", Name: "Maxi Skirt", Price: 9, Cost: 9, Rarity: "epic", Category: "pants_skirts", MinRank: 3, Blurb: "Long cocoa skirt, gold hem."},
	{ID: "sprinkle-mark", Name: "Sprinkle Mark", Price: 2, Cost: 2, Rarity: "common", Category: "tattoos", MinRank: 1, Blurb: "Pastel dots on the left collarbone."},
	{ID: "star-stamp", Name: "Arcade Star", Price: 2, Cost: 2, Rarity: "common", Category: "tattoos", MinRank: 1, Blurb: "Tiny cyan stamp on the right neck."},
	{ID: "whisk-tattoo", Name: "Whisk Tattoo", Price: 4, Cost: 4, Rarity: "uncommon", Category: "tattoos", MinRank: 2, Blurb: "Small gold whisk on the right chest."},
	{ID: "controller-tattoo", Name: "Controller Tattoo", Price: 4, Cost: 4, Rarity: "uncommon", Category: "tattoos", MinRank: 2, Blurb: "Cyan D-pad on the chest."},
	{ID: "doughnut-crest", Name: "Glaze Crest", Price: 4, Cost: 4, Rarity: "uncommon", Category: "tattoos", MinRank: 2, Blurb: "Mini ring mark on the chest."},
	{ID: "arcade-cuff", Name: "Coin Cuff", Price: 9, Cost: 9, Rarity: "epic", Category: "tattoos", MinRank: 3, Blurb: "Pixel border band around the forearm."},
	{ID: "rolling-pin-sleeve", Name: "Rolling Pin Sleeve", Price: 10, Cost: 10, Rarity: "epic", Category: "tattoos", MinRank: 3, Blurb: "Cream pin and flour dust down the sleeve."},
	{ID: "frosting-sleeve", Name: "Frosting Sleeve", Price: 10, Cost: 10, Rarity: "epic", Category: "tattoos", MinRank: 3, Blurb: "Pink drip and sprinkles down the sleeve."},
	{ID: "recipe-book", Name: "Recipe Binder", Price: 3, Cost: 3, Rarity: "common", Category: "desk_objects", MinRank: 1, Blurb: "Cocoa cover, cream pages."},
	{ID: "rolling-pin", Name: "Rolling Pin", Price: 4, Cost: 4, Rarity: "uncommon", Category: "desk_objects", MinRank: 2, Blurb: "Cocoa handles, cream barrel."},
	{ID: "timer-egg", Name: "Kitchen Timer", Price: 4, Cost: 4, Rarity: "uncommon", Category: "desk_objects", MinRank: 2, Blurb: "Mint dome and a dial face."},
	{ID: "piping-bag", Name: "Piping Bag", Price: 5, Cost: 5, Rarity: "uncommon", Category: "desk_objects", MinRank: 2, Blurb: "Pink bag with a gold tip."},
	{ID: "cartridge", Name: "Game Cart", Price: 5, Cost: 5, Rarity: "uncommon", Category: "desk_objects", MinRank: 2, Blurb: "Grey shell with a label stripe."},
	{ID: "desk-lamp", Name: "Desk Lamp", Price: 8, Cost: 8, Rarity: "epic", Category: "desk_objects", MinRank: 3, Blurb: "Cyan shade, cocoa stand."},
	{ID: "mug-warmer", Name: "Coaster Pad", Price: 8, Cost: 8, Rarity: "epic", Category: "desk_objects", MinRank: 3, Blurb: "Gold ring with a warm glow."},
	{ID: "floppy-disk", Name: "Floppy Disk", Price: 10, Cost: 10, Rarity: "epic", Category: "desk_objects", MinRank: 3, Blurb: "Cyan shell, cream label."},
	{ID: "donut-box", Name: "Bakery Box", Price: 3, Cost: 3, Rarity: "common", Category: "hobbies", MinRank: 1, Blurb: "Pink string-tied carton, held by the knot."},
	{ID: "yarn-ball", Name: "Yarn Ball", Price: 4, Cost: 4, Rarity: "uncommon", Category: "hobbies", MinRank: 2, Blurb: "Strawberry yarn with a loose strand."},
	{ID: "jump-rope", Name: "Jump Rope", Price: 5, Cost: 5, Rarity: "uncommon", Category: "hobbies", MinRank: 2, Blurb: "Gold handles, pink rope."},
	{ID: "stylus-pen", Name: "Sketch Pen", Price: 5, Cost: 5, Rarity: "uncommon", Category: "hobbies", MinRank: 2, Blurb: "Cyan barrel, gold tip."},
	{ID: "handheld-console", Name: "Handheld Console", Price: 6, Cost: 6, Rarity: "uncommon", Category: "hobbies", MinRank: 2, Blurb: "Cyan body, cocoa screen."},
	{ID: "paint-palette", Name: "Paint Palette", Price: 9, Cost: 9, Rarity: "epic", Category: "hobbies", MinRank: 3, Blurb: "Cocoa palette with frosting dabs."},
	{ID: "ukulele", Name: "Ukulele", Price: 10, Cost: 10, Rarity: "epic", Category: "hobbies", MinRank: 3, Blurb: "Cream body, cocoa neck."},
	{ID: "fishing-rod", Name: "Pixel Fishing Rod", Price: 11, Cost: 11, Rarity: "epic", Category: "hobbies", MinRank: 3, Blurb: "Cocoa rod, cyan line."},
	{ID: "keytar", Name: "Mini Keytar", Price: 11, Cost: 11, Rarity: "epic", Category: "hobbies", MinRank: 3, Blurb: "Cream keys, berry body."},
	{ID: "trophy-cup", Name: "Arcade Cup", Price: 17, Cost: 17, Rarity: "legendary", Category: "hobbies", MinRank: 4, Blurb: "Gold handles, star plaque."},
}

var byID = map[string]Item{}

func init() {
	for _, it := range items {
		byID[it.ID] = it
	}
}

// Catalog returns all shop items with no ownership state.
func Catalog() []Item {
	out := make([]Item, 0, len(items)+4)
	seen := map[string]bool{}
	for _, it := range items {
		if ov, ok := data.GearLookup(it.ID); ok {
			it.URL = ov.URL
		}
		out = append(out, it)
		seen[it.ID] = true
	}
	for _, ov := range data.GearShopListings() {
		if seen[ov.SKU] {
			continue
		}
		out = append(out, Item{
			ID:       ov.SKU,
			Name:     ov.Label,
			Price:    ov.Price,
			Cost:     ov.Price,
			Rarity:   ov.Rarity,
			Category: ov.Category,
			MinRank:  ov.MinRank,
			Blurb:    ov.Blurb,
			URL:      ov.URL,
		})
		seen[ov.SKU] = true
	}
	return out
}

// Decorate copies the catalog and stamps ownership and equipped state from st.
func Decorate(st State) []Item {
	out := Catalog()
	for i := range out {
		out[i].Owned = st.Owned[out[i].ID]
		out[i].Equipped = st.Equipped[out[i].ID]
	}
	return out
}

// Lookup returns a shop item by id.
func Lookup(id string) (Item, error) {
	if it, ok := byID[id]; ok {
		if ov, found := data.GearLookup(it.ID); found {
			it.URL = ov.URL
		}
		return it, nil
	}
	for _, it := range Catalog() {
		if it.ID == id {
			return it, nil
		}
	}
	return Item{}, fmt.Errorf("gear: unknown id %q", id)
}

// Treat is one optional recurring bakery sink (timed visual perk).
type Treat struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Price          int    `json:"price"`
	DurationHours  int    `json:"duration_hours"`
	Blurb          string `json:"blurb"`
	Active         bool   `json:"active"`
	ExpiresUnixMs  int64  `json:"expires_unix_ms,omitempty"`
	RemainingHours int    `json:"remaining_hours"`
}

var treats = []Treat{
	{ID: "frosting-refill", Name: "Fresh Frosting Refill", Price: 1, DurationHours: 24, Blurb: "Activates a glossy shimmer aura on your cake mascot for 24 hours."},
	{ID: "studio-tab", Name: "Desk Rent & Coffee Tab", Price: 2, DurationHours: 168, Blurb: "Keeps the bakery cozy with a Cozy Studio · Paid Up badge for 7 days."},
	{ID: "hobby-club", Name: "Hobby Club Dues", Price: 3, DurationHours: 168, Blurb: "Floats arcade sparkles & music notes around your mascot for 7 days."},
}

var treatByID = map[string]Treat{}

func init() {
	for _, tr := range treats {
		treatByID[tr.ID] = tr
	}
}

// CatalogTreats returns all bakery treats with no active state.
func CatalogTreats() []Treat {
	out := make([]Treat, len(treats))
	copy(out, treats)
	return out
}

// LookupTreat returns a bakery treat by id.
func LookupTreat(id string) (Treat, error) {
	tr, ok := treatByID[id]
	if !ok {
		return Treat{}, fmt.Errorf("gear: unknown treat %q", id)
	}
	return tr, nil
}

// DecorateTreats stamps active status and remaining hours from st at now.
func DecorateTreats(st State, now time.Time) []Treat {
	if now.IsZero() {
		now = time.Now()
	}
	nowMs := now.UnixMilli()
	out := CatalogTreats()
	for i := range out {
		exp := st.Treats[out[i].ID]
		if exp > nowMs {
			out[i].Active = true
			out[i].ExpiresUnixMs = exp
			remMs := exp - nowMs
			hours := int((remMs + int64(time.Hour/time.Millisecond) - 1) / int64(time.Hour/time.Millisecond))
			if hours < 1 {
				hours = 1
			}
			out[i].RemainingHours = hours
		}
	}
	return out
}
