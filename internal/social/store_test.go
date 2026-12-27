package social

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestCakeNotesLifecycle(t *testing.T) {
	home := t.TempDir()
	ctx := context.Background()

	// Empty initially.
	notes, err := ListNotes(home)
	if err != nil || len(notes) != 0 {
		t.Fatalf("initial ListNotes: notes=%v err=%v", notes, err)
	}

	// Reject when no full cakes baked.
	if _, err := SetNote(ctx, home, 0, 0, "bimble", "Bimble", "Hello"); !errors.Is(err, ErrNoFullCakes) {
		t.Fatalf("expected ErrNoFullCakes, got %v", err)
	}

	// Reject out-of-range cake number.
	if _, err := SetNote(ctx, home, 3, 2, "bimble", "Bimble", "Too high"); !errors.Is(err, ErrInvalidCakeNum) {
		t.Fatalf("expected ErrInvalidCakeNum, got %v", err)
	}

	// Reject empty and over-length notes.
	if _, err := SetNote(ctx, home, 1, 2, "bimble", "Bimble", "   "); !errors.Is(err, ErrEmptyNote) {
		t.Fatalf("expected ErrEmptyNote, got %v", err)
	}
	if _, err := SetNote(ctx, home, 1, 2, "bimble", "Bimble", strings.Repeat("a", MaxCakeNoteLen+1)); !errors.Is(err, ErrNoteTooLong) {
		t.Fatalf("expected ErrNoteTooLong, got %v", err)
	}

	// Default cakeNumber 0 selects latest full cake (2).
	n2, err := SetNote(ctx, home, 0, 2, "bimble", "Bimble", "Baked after shipping Sugar Crypt!")
	if err != nil {
		t.Fatalf("SetNote default: %v", err)
	}
	if n2.CakeNumber != 2 || n2.BotName != "Bimble" || n2.CreatedUnixMs == 0 {
		t.Fatalf("unexpected note: %+v", n2)
	}

	// Add note for Cake #1 and update Cake #2.
	if _, err := SetNote(ctx, home, 1, 2, "helper", "Helper", "First full cake!"); err != nil {
		t.Fatalf("SetNote cake 1: %v", err)
	}
	n2Updated, err := SetNote(ctx, home, 2, 2, "bimble", "Bimble", "Updated dedication for Cake #2")
	if err != nil {
		t.Fatalf("SetNote update: %v", err)
	}
	if n2Updated.CreatedUnixMs != n2.CreatedUnixMs {
		t.Fatalf("expected CreatedUnixMs preserved: got %d want %d", n2Updated.CreatedUnixMs, n2.CreatedUnixMs)
	}

	notes, err = ListNotes(home)
	if err != nil {
		t.Fatalf("ListNotes: %v", err)
	}
	if len(notes) != 2 || notes[0].CakeNumber != 2 || notes[1].CakeNumber != 1 {
		t.Fatalf("unexpected order: %+v", notes)
	}
}

func TestShoutoutsLifecycleAndCap(t *testing.T) {
	home := t.TempDir()
	ctx := context.Background()

	if _, err := AddShoutout(ctx, home, "", "To", "hi"); !errors.Is(err, ErrInvalidShoutout) {
		t.Fatalf("expected ErrInvalidShoutout, got %v", err)
	}
	if _, err := AddShoutout(ctx, home, "A", "B", strings.Repeat("x", MaxShoutoutLen+1)); !errors.Is(err, ErrMessageTooLong) {
		t.Fatalf("expected ErrMessageTooLong, got %v", err)
	}

	for i := 1; i <= MaxShoutouts+5; i++ {
		s, err := AddShoutout(ctx, home, "Bimble", "Reviewer", fmt.Sprintf("Nice catch #%d", i))
		if err != nil {
			t.Fatalf("AddShoutout %d: %v", i, err)
		}
		if len(s.ID) != 12 {
			t.Fatalf("expected 12-char id, got %q", s.ID)
		}
	}

	all, err := ListShoutouts(home, 0)
	if err != nil {
		t.Fatalf("ListShoutouts: %v", err)
	}
	if len(all) != MaxShoutouts {
		t.Fatalf("expected cap %d, got %d", MaxShoutouts, len(all))
	}
	if !strings.Contains(all[0].Message, fmt.Sprintf("#%d", MaxShoutouts+5)) {
		t.Fatalf("expected newest first, got %+v", all[0])
	}

	limited, err := ListShoutouts(home, 3)
	if err != nil || len(limited) != 3 {
		t.Fatalf("expected 3, got %d err=%v", len(limited), err)
	}
}
