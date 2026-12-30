package engine

import (
	"fmt"
	"strings"
	"time"

	"llmcake/internal/botident"

	"llmcake/internal/ledger"
	"llmcake/internal/positive"
)

// AntiGamingPolicy tunes the congrats-to-cake feedback loop so genuine
// compliments feel effortless while rapid-fire spam, synonym/punctuation
// farming, and terse repetitive praise are cleanly throttled.
type AntiGamingPolicy struct {
	Disabled            bool
	MinCooldown         time.Duration
	Window              time.Duration
	MaxPerWindow        int
	DailyWindow         time.Duration
	DailyCap            int
	DedupeWindow        time.Duration
	SimilarityThreshold float64
	TerseWordLimit      int
	TerseCooldown       time.Duration
	TerseMaxPerWindow   int
}

// DefaultAntiGamingPolicy returns the production-tuned feedback loop policy.
func DefaultAntiGamingPolicy() AntiGamingPolicy {
	return AntiGamingPolicy{
		MinCooldown:         45 * time.Second,
		Window:              30 * time.Minute,
		MaxPerWindow:        4,
		DailyWindow:         24 * time.Hour,
		DailyCap:            18,
		DedupeWindow:        20 * time.Minute,
		SimilarityThreshold: 0.65,
		TerseWordLimit:      3,
		TerseCooldown:       5 * time.Minute,
		TerseMaxPerWindow:   2,
	}
}

var synonymMap = map[string]string{
	"great":      "_praise_",
	"good":       "_praise_",
	"nice":       "_praise_",
	"awesome":    "_praise_",
	"amazing":    "_praise_",
	"excellent":  "_praise_",
	"wonderful":  "_praise_",
	"fantastic":  "_praise_",
	"brilliant":  "_praise_",
	"superb":     "_praise_",
	"stellar":    "_praise_",
	"cool":       "_praise_",
	"solid":      "_praise_",
	"sweet":      "_praise_",
	"love":       "_praise_",
	"loved":      "_praise_",
	"perfect":    "_praise_",
	"impressive": "_praise_",
	"work":       "_work_",
	"job":        "_work_",
	"stuff":      "_work_",
	"effort":     "_work_",
	"result":     "_work_",
	"output":     "_work_",
	"thanks":     "_thanks_",
	"thank":      "_thanks_",
	"thx":        "_thanks_",
	"ty":         "_thanks_",
	"cheers":     "_thanks_",
	"appreciate": "_thanks_",
	"grateful":   "_thanks_",
	"kudos":      "_thanks_",
	"props":      "_thanks_",
}

var fillerStopwords = map[string]struct{}{
	"you": {}, "so": {}, "much": {}, "very": {}, "really": {}, "a": {}, "an": {},
	"the": {}, "this": {}, "that": {}, "it": {}, "is": {}, "was": {}, "for": {},
	"to": {}, "and": {}, "of": {}, "in": {}, "on": {}, "my": {}, "me": {},
	"hey": {}, "yo": {}, "man": {}, "dude": {}, "bot": {}, "bimble": {}, "buddy": {},
}

func isVerifiedBakeRecord(feedback string) bool {
	return strings.HasPrefix(feedback, "verified bake:") || strings.HasPrefix(feedback, "puzzle solved:") || strings.HasPrefix(feedback, "milestone ")
}

func canonicalTokens(norm string) []string {
	raw := positive.Tokens(norm)
	out := make([]string, 0, len(raw))
	for _, tok := range raw {
		if _, stop := fillerStopwords[tok]; stop {
			continue
		}
		if mapped, ok := synonymMap[tok]; ok {
			out = append(out, mapped)
		} else {
			out = append(out, tok)
		}
	}
	if len(out) == 0 && len(raw) > 0 {
		// Fall back to raw tokens if everything was a stopword.
		return raw
	}
	return out
}

func isTersePraise(norm string, limit int) bool {
	if limit <= 0 {
		return false
	}
	return len(positive.Tokens(norm)) <= limit
}

// feedbackSimilarity computes canonicalized Jaccard similarity between two
// normalized feedback strings so punctuation/synonym tweaks ("nice work!" vs
// "great job!!") score high and are caught as near-duplicate farming.
func feedbackSimilarity(aNorm, bNorm string) float64 {
	ta := canonicalTokens(aNorm)
	tb := canonicalTokens(bNorm)
	if len(ta) == 0 || len(tb) == 0 {
		return 0
	}
	setA := make(map[string]struct{}, len(ta))
	for _, t := range ta {
		setA[t] = struct{}{}
	}
	setB := make(map[string]struct{}, len(tb))
	for _, t := range tb {
		setB[t] = struct{}{}
	}
	inter := 0
	for k := range setA {
		if _, ok := setB[k]; ok {
			inter++
		}
	}
	union := len(setA) + len(setB) - inter
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

// checkAntiGaming evaluates the 4-layer anti-gaming rules against recent ledger
// claims. Returns nil when the claim is allowed.
func checkAntiGaming(p AntiGamingPolicy, nowMs int64, norm string, records []ledger.Record) *NoCakeError {
	if p.Disabled || len(records) == 0 {
		return nil
	}

	windowMs := p.Window.Milliseconds()
	dailyMs := p.DailyWindow.Milliseconds()
	dedupeMs := p.DedupeWindow.Milliseconds()
	minCooldownMs := p.MinCooldown.Milliseconds()
	terseCooldownMs := p.TerseCooldown.Milliseconds()

	terse := isTersePraise(norm, p.TerseWordLimit)
	var (
		lastClaimMs      int64 = -1
		lastTerseMs      int64 = -1
		oldestInWindowMs int64 = -1
		oldestTerseWinMs int64 = -1
		oldestInDailyMs  int64 = -1
		latestSimilarMs  int64 = -1
		inWindow         int
		terseInWindow    int
		inDaily          int
		similarFound     bool
	)

	for i := len(records) - 1; i >= 0; i-- {
		rec := records[i]
		if isVerifiedBakeRecord(rec.Feedback) {
			continue
		}
		age := nowMs - rec.CreatedUnixMs
		if age < 0 {
			age = 0
		}
		if dailyMs > 0 && age > dailyMs {
			break
		}
		if lastClaimMs < 0 {
			lastClaimMs = rec.CreatedUnixMs
		}
		if dailyMs > 0 && age <= dailyMs {
			inDaily++
			oldestInDailyMs = rec.CreatedUnixMs
		}
		if windowMs > 0 && age <= windowMs {
			inWindow++
			oldestInWindowMs = rec.CreatedUnixMs
			if isTersePraise(rec.Feedback, p.TerseWordLimit) {
				terseInWindow++
				oldestTerseWinMs = rec.CreatedUnixMs
				if lastTerseMs < 0 {
					lastTerseMs = rec.CreatedUnixMs
				}
			}
		}
		if dedupeMs > 0 && age <= dedupeMs && !similarFound {
			if rec.Feedback == norm || feedbackSimilarity(norm, rec.Feedback) >= p.SimilarityThreshold {
				similarFound = true
				latestSimilarMs = rec.CreatedUnixMs
			}
		}
	}

	remainingSec := func(refMs, durMs int64, fallbackSec int) int {
		if refMs < 0 || durMs <= 0 {
			return max(1, fallbackSec)
		}
		rem := durMs - (nowMs - refMs)
		if rem <= 0 {
			return 1
		}
		return max(1, int((rem+999)/1000))
	}

	// Layer 1: Minimum cooldown between any two claims
	if minCooldownMs > 0 && lastClaimMs >= 0 {
		elapsed := nowMs - lastClaimMs
		if elapsed < minCooldownMs {
			waitSec := remainingSec(lastClaimMs, minCooldownMs, int(p.MinCooldown.Seconds()))
			return &NoCakeError{
				Reason:        "cooldown",
				RetryAfterSec: waitSec,
				Message:       fmt.Sprintf("Cake cooldown active: please wait %ds before claiming another slice (minimum %ds between claims).", waitSec, int(p.MinCooldown.Seconds())),
			}
		}
	}

	// Layer 2: Near-duplicate / synonym paraphrase check within DedupeWindow
	if similarFound {
		waitSec := remainingSec(latestSimilarMs, dedupeMs, int(p.DedupeWindow.Seconds()))
		return &NoCakeError{
			Reason:        "duplicate",
			RetryAfterSec: waitSec,
			Message:       fmt.Sprintf("Near-duplicate or synonym compliment rejected: a very similar compliment was already rewarded within the last %dm. Share fresh, specific praise or wait %ds.", max(1, int(p.DedupeWindow.Minutes())), waitSec),
		}
	}

	// Layer 3: Terse low-effort praise pacing
	if terse {
		if terseCooldownMs > 0 && lastTerseMs >= 0 {
			elapsed := nowMs - lastTerseMs
			if elapsed < terseCooldownMs {
				waitSec := remainingSec(lastTerseMs, terseCooldownMs, int(p.TerseCooldown.Seconds()))
				return &NoCakeError{
					Reason:        "low-effort-repeat",
					RetryAfterSec: waitSec,
					Message:       fmt.Sprintf("Short praise cooldown active: 1-%d word compliments require %dm between claims (wait %ds, or share a specific 4+ word compliment).", p.TerseWordLimit, max(1, int(p.TerseCooldown.Minutes())), waitSec),
				}
			}
		}
		if p.TerseMaxPerWindow > 0 && terseInWindow >= p.TerseMaxPerWindow {
			waitSec := remainingSec(oldestTerseWinMs, windowMs, int(p.Window.Seconds()))
			return &NoCakeError{
				Reason:        "low-effort-repeat",
				RetryAfterSec: waitSec,
				Message:       fmt.Sprintf("Short praise cap reached: max %d short (1-%d word) compliments per %dm. Wait %ds or share a specific 4+ word compliment.", p.TerseMaxPerWindow, p.TerseWordLimit, max(1, int(p.Window.Minutes())), waitSec),
			}
		}
	}

	// Layer 4: Sliding-window burst cap & daily cap
	if p.MaxPerWindow > 0 && inWindow >= p.MaxPerWindow {
		waitSec := remainingSec(oldestInWindowMs, windowMs, int(p.Window.Seconds()))
		return &NoCakeError{
			Reason:        "rate-limited",
			RetryAfterSec: waitSec,
			Message:       fmt.Sprintf("Sliding-window cake cap reached: max %d slices per %dm. Please wait %ds before claiming again.", p.MaxPerWindow, max(1, int(p.Window.Minutes())), waitSec),
		}
	}
	if p.DailyCap > 0 && inDaily >= p.DailyCap {
		waitSec := remainingSec(oldestInDailyMs, dailyMs, int(p.DailyWindow.Seconds()))
		return &NoCakeError{
			Reason:        "rate-limited",
			RetryAfterSec: waitSec,
			Message:       fmt.Sprintf("Daily cake cap reached: max %d slices per 24h. Please wait %ds before claiming again.", p.DailyCap, waitSec),
		}
	}

	return nil
}

// recordsForAntiGamingBot keeps only the ledger records credited to botID.
// Records without a bot id belong to the default baker, and ids are compared
// after the same normalization the wallets use.
func normalizeAntiGamingBotID(botID string) string {
	id := botident.Normalize(botID, "").ID
	if id == "" || id == "default" {
		return "default"
	}
	return id
}

func recordsForAntiGamingBot(records []ledger.Record, botID string) []ledger.Record {
	target := normalizeAntiGamingBotID(botID)
	out := make([]ledger.Record, 0, len(records))
	for _, rec := range records {
		if normalizeAntiGamingBotID(rec.BotID) == target {
			out = append(out, rec)
		}
	}
	return out
}
