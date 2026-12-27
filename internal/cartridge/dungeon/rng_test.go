package dungeon

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"llmcake/internal/cartridge"
)

func TestDungeonRNGQualityAndConnectivity50Runs(t *testing.T) {
	c := New()
	av := cartridge.NewBuiltinAvatarProvider().DefaultAvatar()
	seenGrids := make(map[string]bool)

	for i := 0; i < 50; i++ {
		tier := i % 4 // exercises 21x15, 27x19, 35x23, and 43x27!
		sess, err := c.Start(context.Background(), cartridge.StartOptions{
			SessionID:  fmt.Sprintf("rng-%d", i),
			PlayerName: "RNGTester",
			Avatar:     av,
			Expansions: cartridge.DungeonExpansions{CryptSize: tier, ArcaneVault: tier % 4},
		})
		if err != nil {
			t.Fatalf("run %d start: %v", i, err)
		}
		var st State
		if err := json.Unmarshal(sess.State, &st); err != nil {
			t.Fatalf("run %d decode: %v", i, err)
		}
		if !VerifyConnectivity(st) {
			t.Fatalf("run %d (tier %d, %dx%d) failed BFS connectivity!", i, tier, st.Width, st.Height)
		}
		if st.ActivePuzzle == nil {
			t.Fatalf("run %d missing Runic Oven puzzle", i)
		}
		h := fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(st.Grid, "\n"))))
		seenGrids[h] = true
	}
	t.Logf("[Sugar Crypt RNG Audit] 50/50 BFS-connected dungeons across 21x15..43x27; unique layouts=%d/50", len(seenGrids))
	if len(seenGrids) < 48 {
		t.Fatalf("insufficient dungeon randomness: only %d/50 unique layouts", len(seenGrids))
	}
}
