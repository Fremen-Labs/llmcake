package cartridge

import (
	"testing"
	"time"
	_ "time/tzdata"
)

func TestLocalDayNewYorkEveningAndUTCFallback(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 28, 19, 30, 0, 0, ny)
	day, next, tz := LocalDay(now, "America/New_York")
	if day != "2026-12-28" || tz != "America/New_York" || next != "2026-12-29T00:00:00-05:00" {
		t.Fatalf("got day=%s next=%s tz=%s", day, next, tz)
	}
	gotSeed, _ := DailySeed("dungeon-crawler", day)
	wantSeed, _ := DailySeed("dungeon-crawler", "2026-12-28")
	utcSeed, _ := DailySeed("dungeon-crawler", "2026-12-29")
	if gotSeed != wantSeed || gotSeed == utcSeed {
		t.Fatalf("local seed %d, want Dec 28 seed %d (UTC Dec 29 seed %d)", gotSeed, wantSeed, utcSeed)
	}
	for _, invalid := range []string{"", "Not/AZone", "Local"} {
		day, next, tz := LocalDay(now, invalid)
		if day != "2026-12-29" || tz != "UTC" || next != "2026-12-30T00:00:00Z" {
			t.Fatalf("tz %q: got day=%s next=%s tz=%s", invalid, day, next, tz)
		}
	}
}
