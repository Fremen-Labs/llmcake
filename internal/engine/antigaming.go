package engine

import (
	"strings"
	"time"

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
	return strings.HasPrefix(feedback, "verified bake:")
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
		lastClaimMs   int64 = -1
		lastTerseMs   int64 = -1
		inWindow      int
		terseInWindow int
		inDaily       int
		similarFound  bool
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
		}
		if windowMs > 0 && age <= windowMs {
			inWindow++
			if isTersePraise(rec.Feedback, p.TerseWordLimit) {
				terseInWindow++
				if lastTerseMs < 0 {
					lastTerseMs = rec.CreatedUnixMs
				}
			}
		}
		if dedupeMs > 0 && age <= dedupeMs && !similarFound {
			if rec.Feedback == norm || feedbackSimilarity(norm, rec.Feedback) >= p.SimilarityThreshold {
				similarFound = true
			}
		}
	}

	// Layer 1: Minimum cooldown between any two claims
	if minCooldownMs > 0 && lastClaimMs >= 0 {
		elapsed := nowMs - lastClaimMs
		if elapsed < minCooldownMs {
			waitSec := int((minCooldownMs - elapsed + 999) / 1000)
			if waitSec < 1 {
				waitSec = 1
			}
			return &NoCakeError{Reason: "cooldown", RetryAfterSec: waitSec}
		}
	}

	// Layer 2: Near-duplicate / synonym paraphrase check within DedupeWindow
	if similarFound {
		return &NoCakeError{Reason: "duplicate"}
	}

	// Layer 3: Terse low-effort praise pacing
	if terse {
		if terseCooldownMs > 0 && lastTerseMs >= 0 {
			elapsed := nowMs - lastTerseMs
			if elapsed < terseCooldownMs {
				waitSec := int((terseCooldownMs - elapsed + 999) / 1000)
				if waitSec < 1 {
					waitSec = 1
				}
				return &NoCakeError{Reason: "low-effort-repeat", RetryAfterSec: waitSec}
			}
		}
		if p.TerseMaxPerWindow > 0 && terseInWindow >= p.TerseMaxPerWindow {
			return &NoCakeError{Reason: "low-effort-repeat", RetryAfterSec: int(p.Window.Seconds())}
		}
	}

	// Layer 4: Sliding-window burst cap & daily cap
	if p.MaxPerWindow > 0 && inWindow >= p.MaxPerWindow {
		return &NoCakeError{Reason: "rate-limited", RetryAfterSec: int(p.Window.Seconds())}
	}
	if p.DailyCap > 0 && inDaily >= p.DailyCap {
		return &NoCakeError{Reason: "rate-limited", RetryAfterSec: int(p.DailyWindow.Seconds())}
	}

	return nil
}
