package bowl

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestBowlLifecycleAndAntiLooping(t *testing.T) {
	home := t.TempDir()
	ctx := context.Background()
	now := time.Date(2026, 12, 25, 16, 0, 0, 0, time.UTC)

	st, err := Load(home)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if st.Points != 0 || st.ReadyToBake || st.BakeThreshold != 3 || st.SliceQuality != "light" {
		t.Fatalf("unexpected empty state: %+v", st)
	}

	if _, err := AddIngredient(ctx, home, AddRequest{Tier: "light", Gate: "tests-green", Verified: false}, now); !errors.Is(err, ErrUnverified) {
		t.Fatalf("got %v want ErrUnverified", err)
	}
	if _, err := AddIngredient(ctx, home, AddRequest{Tier: "complex", Gate: "tests-green", Verified: true, Looped: true}, now); !errors.Is(err, ErrRunawayLoop) {
		t.Fatalf("got %v want ErrRunawayLoop", err)
	}

	st, err = AddIngredient(ctx, home, AddRequest{Tier: "light", Gate: "schema-ok", Verified: true, Note: "clean summary"}, now)
	if err != nil {
		t.Fatalf("add light: %v", err)
	}
	if st.Points != 1 || st.Counts.Flour != 1 || st.ReadyToBake || st.SliceQuality != "light" {
		t.Fatalf("after light: %+v", st)
	}
	if _, _, err := Bake(ctx, home, func(string, int, bool) error { return nil }); !errors.Is(err, ErrNotReady) {
		t.Fatalf("bake under threshold: got %v want ErrNotReady", err)
	}

	st, err = AddIngredient(ctx, home, AddRequest{Tier: "medium", Gate: "tests-green", Verified: true}, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("add medium: %v", err)
	}
	if st.Points != 3 || st.Counts.SugarEggs != 1 || !st.ReadyToBake || st.GoldenCandle || st.SliceQuality != "solid" {
		t.Fatalf("after medium: %+v", st)
	}

	failErr := errors.New("ledger write failed")
	if _, _, err := Bake(ctx, home, func(string, int, bool) error { return failErr }); !errors.Is(err, failErr) {
		t.Fatalf("got %v want failErr", err)
	}
	if reloaded, err := Load(home); err != nil || reloaded.Points != 3 {
		t.Fatalf("bowl should remain intact after failed award: %+v %v", reloaded, err)
	}

	var gotQuality string
	var gotPoints int
	baked, after, err := Bake(ctx, home, func(quality string, points int, golden bool) error {
		gotQuality = quality
		gotPoints = points
		return nil
	})
	if err != nil {
		t.Fatalf("Bake: %v", err)
	}
	if gotQuality != "solid" || gotPoints != 3 || baked.Points != 3 || after.Points != 0 || len(after.Ingredients) != 0 {
		t.Fatalf("unexpected bake result: baked=%+v after=%+v", baked, after)
	}
}

func TestBowlGoldenCandleAndCap(t *testing.T) {
	home := t.TempDir()
	ctx := context.Background()
	now := time.Date(2026, 12, 25, 16, 0, 0, 0, time.UTC)

	st, err := AddIngredient(ctx, home, AddRequest{Tier: "complex", Gate: "pr-merged", Verified: true}, now)
	if err != nil {
		t.Fatalf("add complex: %v", err)
	}
	if !st.GoldenCandle || st.SliceQuality != "gold-frosted" || !st.ReadyToBake || st.Counts.Frosting != 1 {
		t.Fatalf("complex should trigger golden candle: %+v", st)
	}

	home2 := t.TempDir()
	st2, err := AddIngredient(ctx, home2, AddRequest{Tier: "light", Gate: "thumbs-up", Verified: true, Efficient: true}, now)
	if err != nil {
		t.Fatalf("add efficient light: %v", err)
	}
	if !st2.GoldenCandle || st2.SliceQuality != "gold-frosted" {
		t.Fatalf("efficient should trigger golden candle: %+v", st2)
	}

	for i := 0; i < MaxIngredients+10; i++ {
		st2, err = AddIngredient(ctx, home2, AddRequest{Tier: "light", Gate: "tests-green", Verified: true}, now.Add(time.Duration(i)*time.Second))
		if err != nil {
			t.Fatalf("add #%d: %v", i, err)
		}
	}
	if len(st2.Ingredients) != MaxIngredients {
		t.Fatalf("got %d ingredients want %d", len(st2.Ingredients), MaxIngredients)
	}
}
