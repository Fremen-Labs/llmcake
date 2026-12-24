package gear

import (
	"context"
	"errors"
	"testing"
)

func TestApplyPurchaseAndUnequip(t *testing.T) {
	home := t.TempDir()
	st, err := Apply(context.Background(), home, "apron", true, 90)
	if err != nil {
		t.Fatal(err)
	}
	if st.Spent != 90 || !st.Owned["apron"] || !st.Equipped["apron"] {
		t.Fatalf("%+v", st)
	}
	st, err = Apply(context.Background(), home, "apron", false, 90)
	if err != nil {
		t.Fatal(err)
	}
	if st.Spent != 90 || !st.Owned["apron"] || st.Equipped["apron"] {
		t.Fatalf("unequip %+v", st)
	}
}

func TestApplyInsufficient(t *testing.T) {
	_, err := Apply(context.Background(), t.TempDir(), "apron", true, 10)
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
