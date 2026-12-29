package mcp

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"llmcake/internal/cartridge"
)

func TestArcadeMCPTimezone(t *testing.T) {
	eng := testEngine(t)
	for _, tc := range []struct{ arg, want string }{
		{"\"Pacific/Kiritimati\"", "Pacific/Kiritimati"},
		{"\"America/New_York\"", "America/New_York"},
		{"\"Not/AZone\"", "UTC"},
		{"42", "UTC"},
	} {
		tz := ""
		if tc.arg != "42" {
			if err := json.Unmarshal([]byte(tc.arg), &tz); err != nil {
				t.Fatal(err)
			}
		}
		day, next, _ := cartridge.LocalDay(time.Now(), tz)
		_, code := cartridge.DailySeed("dungeon-crawler", day)
		_, mudCode := cartridge.DailySeed("hidden-mud", day)
		out := mcpExchange(t, eng, "",
			fmt.Sprintf("{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"tools/call\",\"params\":{\"name\":\"get_daily_challenge\",\"arguments\":{\"tz\":%s}}}", tc.arg),
			fmt.Sprintf("{\"jsonrpc\":\"2.0\",\"id\":2,\"method\":\"tools/call\",\"params\":{\"name\":\"play_crumb_zero\",\"arguments\":{\"seed\":\"daily\",\"tz\":%s}}}", tc.arg),
		)
		if len(out) != 2 {
			t.Fatalf("got %d responses", len(out))
		}
		daily, dailyErr := mcpText(t, out[0])
		play, playErr := mcpText(t, out[1])
		if dailyErr || playErr {
			t.Fatalf("mcp errors: %s / %s", daily, play)
		}
		for _, want := range []string{"date=" + day, "dungeon=" + code, "mud=" + mudCode, "reset_tz=" + tc.want, "next_reset_at=" + next} {
			if !strings.Contains(daily, want) {
				t.Errorf("daily tz %s: missing %q in %s", tc.arg, want, daily)
			}
		}
		for _, want := range []string{"seed=" + mudCode, "reset_tz=" + tc.want, "next_reset_at=" + next} {
			if !strings.Contains(play, want) {
				t.Errorf("play tz %s: missing %q in %s", tc.arg, want, play)
			}
		}
	}
}
