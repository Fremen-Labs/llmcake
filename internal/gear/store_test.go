package gear

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
)

func TestBakerRankProgression(t *testing.T) {
	cases := []struct {
		slices    int
		wantRank  int
		wantTitle string
		wantNext  int
	}{
		{0, 1, "Crumb Rookie", 5},
		{4, 1, "Crumb Rookie", 5},
		{5, 2, "Sous Whisk", 14},
		{6, 2, "Sous Whisk", 14},
		{14, 3, "Pastry Pro", 28},
		{28, 4, "Tier Architect", 56},
		{56, 5, "Grand Patissier", 0},
		{120, 5, "Grand Patissier", 0},
	}
	for _, tc := range cases {
		r, title, next := BakerRankFor(tc.slices)
		if r != tc.wantRank || title != tc.wantTitle || next != tc.wantNext {
			t.Errorf("slices=%d: got (%d,%q,%d) want (%d,%q,%d)", tc.slices, r, title, next, tc.wantRank, tc.wantTitle, tc.wantNext)
		}
	}
}

func TestApplyPurchaseAndUnequip(t *testing.T) {
	home := t.TempDir()
	st, err := Apply(context.Background(), home, "cozy-apron", true, 2)
	if err != nil {
		t.Fatal(err)
	}
	if st.Spent != 2 || !st.Owned["cozy-apron"] || !st.Equipped["cozy-apron"] {
		t.Fatalf("%+v", st)
	}
	st, err = Apply(context.Background(), home, "cozy-apron", false, 2)
	if err != nil {
		t.Fatal(err)
	}
	if st.Spent != 2 || !st.Owned["cozy-apron"] || st.Equipped["cozy-apron"] {
		t.Fatalf("unequip %+v", st)
	}
}

func TestApplyRankLocked(t *testing.T) {
	home := t.TempDir()
	// cargo-pants requires Rank 2 (5 slices); with 4 slices it is rank-locked.
	_, err := Apply(context.Background(), home, "cargo-pants", true, 4)
	var rl *RankLockedError
	if !errors.As(err, &rl) || !errors.Is(err, ErrRankLocked) {
		t.Fatalf("got %v want RankLockedError", err)
	}
	if rl.RequiredRank != 2 || rl.CurrentRank != 1 {
		t.Fatalf("unexpected rank error %+v", rl)
	}
	// With 5 slices (Rank 2), purchase succeeds.
	st, err := Apply(context.Background(), home, "cargo-pants", true, 5)
	if err != nil {
		t.Fatalf("rank 2 purchase failed: %v", err)
	}
	if !st.Owned["cargo-pants"] || !st.Equipped["cargo-pants"] {
		t.Fatalf("unexpected state %+v", st)
	}
}

func TestEquipOnePerCategoryMultiSlot(t *testing.T) {
	home := t.TempDir()
	// 20 slices = Rank 3. Buy items across 3 different categories.
	if _, err := Apply(context.Background(), home, "sparkle-tattoo", true, 20); err != nil {
		t.Fatal(err)
	}
	if _, err := Apply(context.Background(), home, "cozy-apron", true, 20); err != nil {
		t.Fatal(err)
	}
	if _, err := Apply(context.Background(), home, "cargo-pants", true, 20); err != nil {
		t.Fatal(err)
	}
	// Buy a second item in pants_skirts (pleated-skirt): should auto-unequip cargo-pants,
	// while keeping sparkle-tattoo (tattoos) and cozy-apron (outfits_hats) equipped!
	st, err := Apply(context.Background(), home, "pleated-skirt", true, 20)
	if err != nil {
		t.Fatal(err)
	}
	if !st.Equipped["sparkle-tattoo"] || !st.Equipped["cozy-apron"] {
		t.Fatalf("other categories unequipped: %+v", st.Equipped)
	}
	if !st.Equipped["pleated-skirt"] || st.Equipped["cargo-pants"] {
		t.Fatalf("same category did not swap: %+v", st.Equipped)
	}
}

func TestLegacyGearJSONCompatibility(t *testing.T) {
	home := t.TempDir()
	legacy := `{"v":1,"equipped":"apron","buys":[{"id":"apron","price":2,"equipped":true},{"id":"cozy-apron","price":2,"equipped":true}]}`
	if err := os.WriteFile(filepath.Join(home, "gear.json"), []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := Load(home)
	if err != nil {
		t.Fatalf("legacy load failed: %v", err)
	}
	if !st.Owned["cozy-apron"] || !st.Equipped["cozy-apron"] || st.Owned["apron"] {
		t.Fatalf("unexpected legacy collapse: %+v", st)
	}
}

func TestWishlistSetAndClear(t *testing.T) {
	home := t.TempDir()
	st, err := SetWishlist(context.Background(), home, "strawberry-bomber")
	if err != nil {
		t.Fatal(err)
	}
	if st.WishlistID != "strawberry-bomber" {
		t.Fatalf("got %q want strawberry-bomber", st.WishlistID)
	}
	// Unknown item fails
	if _, err := SetWishlist(context.Background(), home, "not-real"); !errors.Is(err, ErrUnknown) {
		t.Fatalf("got %v want ErrUnknown", err)
	}
	// Empty string clears
	st, err = SetWishlist(context.Background(), home, "")
	if err != nil {
		t.Fatal(err)
	}
	if st.WishlistID != "" {
		t.Fatalf("got %q want empty", st.WishlistID)
	}
}

func TestApplyInsufficient(t *testing.T) {
	_, err := Apply(context.Background(), t.TempDir(), "cozy-apron", true, 1)
	if !errors.Is(err, ErrInsufficient) {
		t.Fatalf("%v", err)
	}
}

func TestApplyUnknown(t *testing.T) {
	_, err := Apply(context.Background(), t.TempDir(), "nope", true, 1000)
	if !errors.Is(err, ErrUnknown) {
		t.Fatalf("%v", err)
	}
}

func TestApplyConcurrentNoOverspend(t *testing.T) {
	home := t.TempDir()
	// Budget is 3 slices (Rank 1): enough for desk-plant (3) OR cozy-apron (2)+sparkle-tattoo (1),
	// never both desk-plant (3) and cozy-apron (2) (total 5).
	const budget = 3
	ids := []string{"desk-plant", "cozy-apron", "desk-plant", "cozy-apron", "sparkle-tattoo"}
	var wg sync.WaitGroup
	var succeeded atomic.Int32
	start := make(chan struct{})
	for _, id := range ids {
		wg.Add(1)
		go func(itemID string) {
			defer wg.Done()
			<-start
			_, err := ApplyWithCounter(context.Background(), home, itemID, true, func() (int, error) {
				return budget, nil
			})
			if err == nil {
				succeeded.Add(1)
			} else if !errors.Is(err, ErrInsufficient) {
				t.Errorf("unexpected error for %s: %v", itemID, err)
			}
		}(id)
	}
	close(start)
	wg.Wait()

	st, err := Load(home)
	if err != nil {
		t.Fatal(err)
	}
	if st.Spent > budget {
		t.Fatalf("overspent: spent %d > budget %d (owned=%+v)", st.Spent, budget, st.Owned)
	}
	if succeeded.Load() == 0 {
		t.Fatal("expected at least one purchase to succeed")
	}
}

func TestEquipOnePerSlotKeepsHatAndApron(t *testing.T) {
	home := t.TempDir()
	ctx := context.Background()
	// Cozy Apron (clothing slot) and Chef Hat (hair slot) share the
	// outfits_hats shop category but occupy different avatar slots.
	if _, err := Apply(ctx, home, "cozy-apron", true, 30); err != nil {
		t.Fatal(err)
	}
	st, err := Apply(ctx, home, "chef-hat", true, 30)
	if err != nil {
		t.Fatal(err)
	}
	if !st.Equipped["cozy-apron"] || !st.Equipped["chef-hat"] {
		t.Fatalf("chef-hat and cozy-apron should both stay equipped: %+v", st.Equipped)
	}
	// Two hair-slot items replace each other.
	st, err = Apply(ctx, home, "paper-toque", true, 30)
	if err != nil {
		t.Fatal(err)
	}
	if !st.Equipped["paper-toque"] || st.Equipped["chef-hat"] {
		t.Fatalf("second hair item should replace chef-hat: %+v", st.Equipped)
	}
	if !st.Equipped["cozy-apron"] {
		t.Fatalf("clothing slot should be untouched by hair swap: %+v", st.Equipped)
	}
	// Reload from disk gives the same slot-based result.
	st, err = Load(home)
	if err != nil {
		t.Fatal(err)
	}
	if !st.Equipped["paper-toque"] || st.Equipped["chef-hat"] || !st.Equipped["cozy-apron"] {
		t.Fatalf("reloaded state lost slot exclusivity: %+v", st.Equipped)
	}
	av := ResolveAvatar(home, st)
	if av.EquippedItems.Hair != "paper-toque" || av.EquippedItems.Clothing != "cozy-apron" {
		t.Fatalf("avatar slots mismatch: %+v", av.EquippedItems)
	}
}
