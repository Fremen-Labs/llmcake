package cartridge

import (
	"strings"
	"time"
)

// LocalDay resolves an optional IANA timezone name and returns the player's
// local calendar date (YYYY-MM-DD), the next local midnight as RFC3339, and
// the timezone that was actually used. Missing, "Local", or invalid names
// fall back to UTC.
func LocalDay(now time.Time, tz string) (day, nextResetAt, resetTZ string) {
	loc, name := loadResetLocation(tz)
	local := now.In(loc)
	day = local.Format("2006-01-02")
	next := time.Date(local.Year(), local.Month(), local.Day()+1, 0, 0, 0, 0, loc)
	return day, next.Format(time.RFC3339), name
}

func loadResetLocation(tz string) (*time.Location, string) {
	name := strings.TrimSpace(tz)
	if name == "" || strings.EqualFold(name, "Local") {
		return time.UTC, "UTC"
	}
	loc, err := time.LoadLocation(name)
	if err != nil || loc == nil {
		return time.UTC, "UTC"
	}
	return loc, name
}
