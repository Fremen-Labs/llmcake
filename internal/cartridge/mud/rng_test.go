package mud

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"llmcake/internal/cartridge"
)

func TestMUDRNGQualityAndConnectivity50Runs(t *testing.T) {
	c := New(cartridge.NewStore(""))
	av := cartridge.NewBuiltinAvatarProvider().DefaultAvatar()
	hazardsSeen := map[string]bool{}
	cacheRoomsSeen := map[string]bool{}

	for i := 0; i < 50; i++ {
		tier := i % 4
		sess, err := c.Start(context.Background(), cartridge.StartOptions{
			SessionID:  fmt.Sprintf("mud-rng-%d", i),
			PlayerName: "MudRNGTester",
			Avatar:     av,
			MUDExpansions: cartridge.MUDExpansions{
				OuterDistricts:     tier,
				UndergroundTunnels: tier,
			},
		})
		if err != nil {
			t.Fatalf("run %d start: %v", i, err)
		}
		var st State
		if err := json.Unmarshal(sess.State, &st); err != nil {
			t.Fatalf("run %d decode: %v", i, err)
		}
		if !VerifyGraphConnectivity(st.Rooms) {
			t.Fatalf("run %d (tier %d, %d rooms) failed BFS graph connectivity!", i, tier, len(st.Rooms))
		}
		if tier == 3 && len(st.Rooms) != 14 {
			t.Fatalf("expected 14 multi-level rooms at tier 3, got %d", len(st.Rooms))
		}
		hazardsSeen[st.HazardMod] = true
		for id, rm := range st.Rooms {
			for _, it := range rm.Items {
				if it.ID == "rand-magic" {
					cacheRoomsSeen[id] = true
				}
			}
		}
	}
	t.Logf("[Crumb Zero RNG Audit] 50/50 BFS-connected town graphs (8..14 rooms); distinct hazards=%d, distinct random cache rooms=%d", len(hazardsSeen), len(cacheRoomsSeen))
	if len(hazardsSeen) < 3 || len(cacheRoomsSeen) < 4 {
		t.Fatalf("insufficient MUD randomness: hazards=%d cacheRooms=%d", len(hazardsSeen), len(cacheRoomsSeen))
	}
}
