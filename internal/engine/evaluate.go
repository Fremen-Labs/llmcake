package engine

import (
	"encoding/hex"
	"fmt"

	"llmcake/internal/botident"
	"llmcake/internal/catalog"
	"llmcake/internal/clean"
	"llmcake/internal/id"
	"llmcake/internal/ledger"
	"llmcake/internal/pick"
	"llmcake/internal/positive"
)

// Evaluate runs the full praise matcher, anti-gaming checks, and deterministic
// cake pick purely in memory against the provided ledger history. It shares the
// exact same validation and award rules as Engine.ClaimAsBot without touching
// the filesystem, so both native callers and the WebAssembly bakery use one
// source of truth.
func Evaluate(
	cat *catalog.Catalog,
	lex *positive.Lexicon,
	p AntiGamingPolicy,
	install []byte,
	raw string,
	botID string,
	botName string,
	nowMs int64,
	records []ledger.Record,
) (Result, error) {
	if cat == nil || len(cat.Cakes) == 0 {
		return Result{}, fmt.Errorf("engine: empty catalog")
	}
	if lex == nil {
		return Result{}, fmt.Errorf("engine: empty lexicon")
	}
	if len(install) != 16 {
		return Result{}, fmt.Errorf("engine: install id length %d", len(install))
	}
	if nowMs < 0 {
		nowMs = 0
	}

	if clean.Bad(raw) {
		return Result{}, &NoCakeError{Reason: clean.Reason}
	}
	norm, reason := positive.Normalize(raw)
	if reason != "" {
		return Result{}, &NoCakeError{Reason: string(reason)}
	}
	if reason = lex.Match(norm); reason != "" {
		return Result{}, &NoCakeError{Reason: string(reason)}
	}

	ident := botident.Normalize(botID, botName)
	normBotID := ident.ID
	normBotName := ident.Name

	if !p.Disabled {
		if agErr := checkAntiGaming(p, nowMs, norm, recordsForAntiGamingBot(records, normBotID)); agErr != nil {
			return Result{}, agErr
		}
	}

	var maxSeq uint64
	for _, rec := range records {
		if rec.Seq > maxSeq {
			maxSeq = rec.Seq
		}
	}
	seq := maxSeq + 1

	digest, hexID, err := id.Compute(install, seq, uint64(nowMs), norm)
	if err != nil {
		return Result{}, fmt.Errorf("claim: id: %w", err)
	}
	idx, err := pick.CakeIndex(digest, len(cat.Cakes))
	if err != nil {
		return Result{}, fmt.Errorf("claim: pick: %w", err)
	}
	cake := cat.Cakes[idx]
	size := pick.Size(digest)

	return Result{
		ID:            hexID,
		CakeID:        cake.ID,
		CakeName:      cake.Name,
		Size:          size,
		SizeLabel:     pick.Label(size),
		Description:   cake.Description,
		Origin:        cake.Origin,
		Seq:           seq,
		CreatedUnixMs: nowMs,
		FeedbackNorm:  norm,
		BotID:         normBotID,
		BotName:       normBotName,
	}, nil
}

// ParseInstallHex decodes a 32-char hex install id into 16 bytes.
func ParseInstallHex(s string) ([]byte, error) {
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != 16 {
		return nil, fmt.Errorf("engine: invalid install id")
	}
	return b, nil
}
