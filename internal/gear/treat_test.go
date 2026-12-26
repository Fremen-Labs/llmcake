package gear

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestApplyTreatSpendAndExtend(t *testing.T) {
	home := t.TempDir()
	ctx := context.Background()
	now := time.Date(2026, 12, 25, 16, 0, 0, 0, time.UTC)

	if _, _, err := ApplyTreat(ctx, home, "frosting-refill", now, 0); !errors.Is(err, ErrInsufficient) {
		t.Fatalf("got %v want ErrInsufficient", err)
	}
	if _, _, err := ApplyTreat(ctx, home, "no-such-treat", now, 10); !errors.Is(err, ErrUnknown) {
		t.Fatalf("got %v want ErrUnknown", err)
	}

	st, tr, err := ApplyTreat(ctx, home, "frosting-refill", now, 5)
	if err != nil {
		t.Fatalf("ApplyTreat: %v", err)
	}
	if st.Spent != 1 || !tr.Active || tr.RemainingHours != 24 {
		t.Fatalf("unexpected treat state: st=%+v tr=%+v", st, tr)
	}

	// Extending while active adds another 24h on top of existing expiry.
	st, tr, err = ApplyTreat(ctx, home, "frosting-refill", now.Add(2*time.Hour), 5)
	if err != nil {
		t.Fatalf("ApplyTreat extend: %v", err)
	}
	if st.Spent != 2 || !tr.Active || tr.RemainingHours != 46 {
		t.Fatalf("unexpected extended treat: st=%+v tr=%+v", st, tr)
	}

	// After expiry, DecorateTreats marks it inactive.
	dec := DecorateTreats(st, now.Add(72*time.Hour))
	for _, one := range dec {
		if one.ID == "frosting-refill" && one.Active {
			t.Fatalf("expected treat to expire: %+v", one)
		}
	}
}
