package cartridge

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// FormatSeedCode encodes a seed into a clean, shareable cartridge code
// like CRYPT-4A9F-02C1 or CRUMB-8B1E-77D4.
func FormatSeedCode(cartridgeID string, seed int64) string {
	prefix := "CRYPT"
	if cartridgeID == "hidden-mud" {
		prefix = "CRUMB"
	}
	u := uint32(uint64(seed) & 0xffffffff) // #nosec G115 -- deterministic 32-bit share code
	hi := (u >> 16) & 0xffff
	lo := u & 0xffff
	return fmt.Sprintf("%s-%04X-%04X", prefix, hi, lo)
}

// ParseSeedCode decodes a shareable CRYPT-XXXX-XXXX or CRUMB-XXXX-XXXX code
// back to its deterministic int64 seed.
func ParseSeedCode(raw string) (int64, bool) {
	s := strings.ToUpper(strings.TrimSpace(raw))
	parts := strings.Split(s, "-")
	if len(parts) != 3 {
		return 0, false
	}
	if parts[0] != "CRYPT" && parts[0] != "CRUMB" {
		return 0, false
	}
	if len(parts[1]) != 4 || len(parts[2]) != 4 {
		return 0, false
	}
	v, err := strconv.ParseUint(parts[1]+parts[2], 16, 32)
	if err != nil {
		return 0, false
	}
	return int64(v), true
}

// TodayUTC returns the current UTC date string YYYY-MM-DD.
func TodayUTC() string {
	return time.Now().UTC().Format("2006-01-02")
}

// DailySeed deterministically derives the daily challenge seed & shareable code
// for cartridgeID on dayUTC (YYYY-MM-DD).
func DailySeed(cartridgeID, dayUTC string) (int64, string) {
	if dayUTC == "" {
		dayUTC = TodayUTC()
	}
	sum := sha256.Sum256([]byte("llmcake-daily:" + dayUTC + ":" + cartridgeID))
	u := binary.BigEndian.Uint32(sum[:4])
	seed := int64(u)
	return seed, FormatSeedCode(cartridgeID, seed)
}
