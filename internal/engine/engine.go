// Package engine awards one cake for courteous, celebratory, or congratulatory feedback.
package engine

import (
	"context"
	"encoding/hex"
	"fmt"
	"time"

	"llmcake/internal/catalog"
	"llmcake/internal/clean"
	"llmcake/internal/id"
	"llmcake/internal/ledger"
	"llmcake/internal/pick"
	"llmcake/internal/positive"
)

// Result is the in-memory award. Wire JSON uses its own struct.
type Result struct {
	ID            string
	CakeID        string
	CakeName      string
	Size          string
	SizeLabel     string
	Description   string
	Origin        string
	Seq           uint64
	CreatedUnixMs int64
	FeedbackNorm  string
	BotID         string
	BotName       string
}

// List is a ledger scan. Description and origin are joined by the caller.
type List struct {
	Records        []ledger.Record
	Rejected       int
	SkippedVersion int
}

// NoCakeError is a refusal. It is not an infrastructure failure and it is not persisted.
type NoCakeError struct {
	Reason        string
	Message       string
	RetryAfterSec int
}

func (e *NoCakeError) Error() string {
	return "no-cake: " + e.Reason
}

// HumanMessage returns a clear, human- and bot-readable explanation of why no slice was awarded.
func (e *NoCakeError) HumanMessage() string {
	if e.Message != "" {
		return e.Message
	}
	switch e.Reason {
	case "empty":
		return "Feedback is empty; share genuine praise or thanks to claim a cake slice."
	case "no-positive":
		return "No congratulatory or appreciative phrase was detected in the feedback."
	case "cooldown":
		return fmt.Sprintf("Cake cooldown active: please wait %ds before claiming another slice.", e.RetryAfterSec)
	case "duplicate":
		return "Near-duplicate or synonym compliment rejected: a very similar compliment was already rewarded recently."
	case "low-effort-repeat":
		return "Short repetitive praise is paced; wait a few minutes or share a specific 4+ word compliment."
	case "rate-limited":
		return fmt.Sprintf("Cake rate limit reached; please wait %ds before claiming again.", e.RetryAfterSec)
	default:
		return "No cake slice awarded (" + e.Reason + ")."
	}
}

// Engine shares one Claim implementation between the CLI and HTTP.
type Engine struct {
	home       string
	cat        *catalog.Catalog
	lex        *positive.Lexicon
	now        func() time.Time
	antiGaming AntiGamingPolicy
}

// New binds a home directory, catalog, and lexicon. The catalog must be non-empty.
func New(home string, cat *catalog.Catalog, lex *positive.Lexicon) (*Engine, error) {
	if home == "" {
		return nil, fmt.Errorf("engine: empty home")
	}
	if cat == nil || len(cat.Cakes) == 0 {
		return nil, fmt.Errorf("engine: empty catalog")
	}
	if lex == nil {
		return nil, fmt.Errorf("engine: empty lexicon")
	}
	return &Engine{home: home, cat: cat, lex: lex, now: time.Now, antiGaming: DefaultAntiGamingPolicy()}, nil
}

// SetAntiGaming overrides the congrats-to-cake anti-gaming policy.
func (e *Engine) SetAntiGaming(p AntiGamingPolicy) {
	e.antiGaming = p
}

// SetClock replaces the award clock. A nil clock restores time.Now.
func (e *Engine) SetClock(now func() time.Time) {
	if now == nil {
		e.now = time.Now
		return
	}
	e.now = now
}

// Catalog returns the embedded catalog used for picks and joins.
func (e *Engine) Catalog() *catalog.Catalog { return e.cat }

// Home is the install directory. Custom cakes are stored there, not in the embedded catalog.
func (e *Engine) Home() string {
	if e == nil {
		return ""
	}
	return e.home
}

// Claim normalizes and matches first. A refusal returns before the ledger lock
// and does not create an install id. Any other error awards nothing.
func (e *Engine) Claim(ctx context.Context, raw string) (Result, error) {
	return e.ClaimAsBot(ctx, raw, "", "")
}

// ClaimAsBot awards a cake slice attributed to an optional bot identity.
// Anti-gaming checks only consider earlier claims credited to the same bot.
func (e *Engine) ClaimAsBot(ctx context.Context, raw, botID, botName string) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, fmt.Errorf("claim: %w", err)
	}
	if clean.Bad(raw) {
		return Result{}, &NoCakeError{Reason: clean.Reason}
	}
	norm, reason := positive.Normalize(raw)
	if reason != "" {
		return Result{}, &NoCakeError{Reason: string(reason)}
	}
	if reason = e.lex.Match(norm); reason != "" {
		return Result{}, &NoCakeError{Reason: string(reason)}
	}
	if !e.antiGaming.Disabled {
		if sc, err := ledger.Read(ctx, e.home); err == nil {
			nowMs := e.now().UnixMilli()
			if nowMs < 0 {
				nowMs = 0
			}
			// Anti-gaming limits (cooldown, burst/daily caps, near-duplicate and
			// short-praise pacing) are scoped to the claiming bot, so one bot's
			// recent praise never blocks a different bot on the same install.
			if agErr := checkAntiGaming(e.antiGaming, nowMs, norm, recordsForAntiGamingBot(sc.Records, botID)); agErr != nil {
				return Result{}, agErr
			}
		}
	}
	return e.appendAwardBot(ctx, norm, botID, botName)
}

// AwardPuzzleCake awards one earned cake slice when a player solves a unique
// interactive puzzle for the first time (anti-farming enforced by cartridge.Store).
func (e *Engine) AwardPuzzleCake(ctx context.Context, puzzleTitle string) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, fmt.Errorf("claim: %w", err)
	}
	title := puzzleTitle
	if title == "" {
		title = "Arcade Cipher"
	}
	return e.appendAward(ctx, fmt.Sprintf("puzzle solved: %s", title))
}

// DevGrantSlices is the local-developer grant size.
const DevGrantSlices = 1000

// AwardDevGrant appends DevGrantSlices ledger awards for a local developer install.
func (e *Engine) AwardDevGrant(ctx context.Context) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, fmt.Errorf("claim: %w", err)
	}
	_, err := ledger.AppendMany(ctx, e.home, DevGrantSlices, func(install []byte, seq uint64) (ledger.Record, error) {
		ms := e.now().UnixMilli()
		if ms < 0 {
			ms = 0
		}
		feedback := "local developer grant"
		digest, hexID, err := id.Compute(install, seq, uint64(ms), feedback)
		if err != nil {
			return ledger.Record{}, fmt.Errorf("claim: id: %w", err)
		}
		idx, err := pick.CakeIndex(digest, len(e.cat.Cakes))
		if err != nil {
			return ledger.Record{}, fmt.Errorf("claim: pick: %w", err)
		}
		cake := e.cat.Cakes[idx]
		size := pick.Size(digest)
		return ledger.Record{
			V:             1,
			ID:            hexID,
			InstallID:     hex.EncodeToString(install),
			Seq:           seq,
			CreatedUnixMs: ms,
			Feedback:      feedback,
			CakeID:        cake.ID,
			CakeName:      cake.Name,
			Size:          size,
			CatalogSHA256: e.cat.SHA256,
		}, nil
	})
	if err != nil {
		return 0, err
	}
	sc, err := ledger.Read(ctx, e.home)
	if err != nil {
		return 0, fmt.Errorf("claim: read ledger: %w", err)
	}
	return len(sc.Records), nil
}

// AwardVerifiedBake awards one cake slice from a verified Mixing Bowl bake.
func (e *Engine) AwardVerifiedBake(ctx context.Context, quality string, points int, golden bool) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, fmt.Errorf("claim: %w", err)
	}
	if quality == "" {
		quality = "solid"
	}
	note := fmt.Sprintf("verified bake: %s slice (%d pts)", quality, points)
	if golden {
		note = fmt.Sprintf("verified bake: %s slice (%d pts, golden candle)", quality, points)
	}
	return e.appendAward(ctx, note)
}

func (e *Engine) appendAward(ctx context.Context, feedback string) (Result, error) {
	return e.appendAwardBot(ctx, feedback, "", "")
}

func (e *Engine) appendAwardBot(ctx context.Context, feedback, botID, botName string) (Result, error) {
	var out Result
	_, err := ledger.Append(ctx, e.home, func(install []byte, seq uint64) (ledger.Record, error) {
		ms := e.now().UnixMilli()
		if ms < 0 {
			ms = 0
		}
		digest, hexID, err := id.Compute(install, seq, uint64(ms), feedback)
		if err != nil {
			return ledger.Record{}, fmt.Errorf("claim: id: %w", err)
		}
		idx, err := pick.CakeIndex(digest, len(e.cat.Cakes))
		if err != nil {
			return ledger.Record{}, fmt.Errorf("claim: pick: %w", err)
		}
		cake := e.cat.Cakes[idx]
		size := pick.Size(digest)
		out = Result{
			ID:            hexID,
			CakeID:        cake.ID,
			CakeName:      cake.Name,
			Size:          size,
			SizeLabel:     pick.Label(size),
			Description:   cake.Description,
			Origin:        cake.Origin,
			Seq:           seq,
			CreatedUnixMs: ms,
			FeedbackNorm:  feedback,
			BotID:         botID,
			BotName:       botName,
		}
		return ledger.Record{
			V:             1,
			ID:            hexID,
			InstallID:     hex.EncodeToString(install),
			Seq:           seq,
			CreatedUnixMs: ms,
			Feedback:      feedback,
			CakeID:        cake.ID,
			CakeName:      cake.Name,
			Size:          size,
			CatalogSHA256: e.cat.SHA256,
			BotID:         botID,
			BotName:       botName,
		}, nil
	})
	if err != nil {
		return Result{}, err
	}
	return out, nil
}

// List reads awarded lines. It does not create the install id or the home directory.
func (e *Engine) List(ctx context.Context) (List, error) {
	sc, err := ledger.Read(ctx, e.home)
	if err != nil {
		return List{}, fmt.Errorf("claim: read ledger: %w", err)
	}
	return List{Records: sc.Records, Rejected: sc.Rejected, SkippedVersion: sc.SkippedVersion}, nil
}
