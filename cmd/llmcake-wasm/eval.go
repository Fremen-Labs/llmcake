package main

import (
	"encoding/json"
	"errors"
	"strings"
	"sync"

	"llmcake/data"
	"llmcake/internal/catalog"
	"llmcake/internal/engine"
	"llmcake/internal/jsonx"
	"llmcake/internal/ledger"
	"llmcake/internal/positive"
)

const wasmVersion = "0.1.0-alpha"

type runtimeDeps struct {
	cat *catalog.Catalog
	lex *positive.Lexicon
}

var (
	depsOnce sync.Once
	depsVal  runtimeDeps
	depsErr  error
)

func loadDeps() (runtimeDeps, error) {
	depsOnce.Do(func() {
		cakesRaw, err := data.Cakes()
		if err != nil {
			depsErr = err
			return
		}
		cat, err := catalog.Load(cakesRaw)
		if err != nil {
			depsErr = err
			return
		}
		lex, err := positive.Load(data.Phrases())
		if err != nil {
			depsErr = err
			return
		}
		depsVal = runtimeDeps{cat: cat, lex: lex}
	})
	return depsVal, depsErr
}

type historyItem struct {
	Seq           uint64 `json:"seq"`
	CreatedUnixMs int64  `json:"created_unix_ms"`
	Feedback      string `json:"feedback"`
	BotID         string `json:"bot_id,omitempty"`
	BotName       string `json:"bot_name,omitempty"`
}

type claimWire struct {
	ID            string `json:"id"`
	CakeID        string `json:"cake_id"`
	CakeName      string `json:"cake_name"`
	Size          string `json:"size"`
	SizeLabel     string `json:"size_label"`
	Description   string `json:"description"`
	Origin        string `json:"origin"`
	Seq           uint64 `json:"seq"`
	CreatedUnixMs int64  `json:"created_unix_ms"`
	Feedback      string `json:"feedback"`
	BotID         string `json:"bot_id,omitempty"`
	BotName       string `json:"bot_name,omitempty"`
	CatalogSHA256 string `json:"catalog_sha256"`
}

type evalResponse struct {
	OK            bool       `json:"ok"`
	Accepted      bool       `json:"accepted"`
	Reason        string     `json:"reason,omitempty"`
	Message       string     `json:"message,omitempty"`
	RetryAfterSec int        `json:"retry_after_sec,omitempty"`
	Claim         *claimWire `json:"claim,omitempty"`
}

type cakeWire struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Origin      string `json:"origin"`
}

type catalogResponse struct {
	Cakes  []cakeWire `json:"cakes"`
	SHA256 string     `json:"sha256"`
}

var defaultInstallBytes = []byte{
	0x6c, 0x6c, 0x6d, 0x63, 0x61, 0x6b, 0x65, 0x77,
	0x61, 0x73, 0x6d, 0x61, 0x6c, 0x70, 0x68, 0x61,
}

func encodeResponse(v any) string {
	b, err := jsonx.Encode(v)
	if err != nil {
		return `{"ok":false,"accepted":false,"reason":"internal","message":"encode failed"}`
	}
	return strings.TrimRight(string(b), "\n")
}

// evaluateJSON evaluates a praise claim against a JSON array of prior records
// and returns a JSON-encoded evalResponse.
func evaluateJSON(text, botID, botName, historyJSON string, nowMs int64, installHex string) string {
	deps, err := loadDeps()
	if err != nil {
		return encodeResponse(evalResponse{
			OK:      false,
			Reason:  "internal",
			Message: err.Error(),
		})
	}

	var hist []historyItem
	if trimmed := strings.TrimSpace(historyJSON); trimmed != "" {
		if err := json.Unmarshal([]byte(trimmed), &hist); err != nil {
			return encodeResponse(evalResponse{
				OK:      false,
				Reason:  "bad-history",
				Message: "history JSON could not be parsed",
			})
		}
	}

	records := make([]ledger.Record, len(hist))
	for i, h := range hist {
		records[i] = ledger.Record{
			Seq:           h.Seq,
			CreatedUnixMs: h.CreatedUnixMs,
			Feedback:      h.Feedback,
			BotID:         h.BotID,
			BotName:       h.BotName,
		}
	}

	install := defaultInstallBytes
	if strings.TrimSpace(installHex) != "" {
		if parsed, err := engine.ParseInstallHex(strings.TrimSpace(installHex)); err == nil {
			install = parsed
		}
	}

	res, err := engine.Evaluate(
		deps.cat,
		deps.lex,
		engine.DefaultAntiGamingPolicy(),
		install,
		text,
		botID,
		botName,
		nowMs,
		records,
	)
	if err != nil {
		var noCake *engine.NoCakeError
		if errors.As(err, &noCake) {
			return encodeResponse(evalResponse{
				OK:            true,
				Accepted:      false,
				Reason:        noCake.Reason,
				Message:       noCake.HumanMessage(),
				RetryAfterSec: noCake.RetryAfterSec,
			})
		}
		return encodeResponse(evalResponse{
			OK:      false,
			Reason:  "internal",
			Message: err.Error(),
		})
	}

	return encodeResponse(evalResponse{
		OK:       true,
		Accepted: true,
		Claim: &claimWire{
			ID:            res.ID,
			CakeID:        res.CakeID,
			CakeName:      res.CakeName,
			Size:          res.Size,
			SizeLabel:     res.SizeLabel,
			Description:   res.Description,
			Origin:        res.Origin,
			Seq:           res.Seq,
			CreatedUnixMs: res.CreatedUnixMs,
			Feedback:      res.FeedbackNorm,
			BotID:         res.BotID,
			BotName:       res.BotName,
			CatalogSHA256: deps.cat.SHA256,
		},
	})
}

func catalogJSON() string {
	deps, err := loadDeps()
	if err != nil {
		return encodeResponse(catalogResponse{Cakes: []cakeWire{}})
	}
	cakes := make([]cakeWire, len(deps.cat.Cakes))
	for i, c := range deps.cat.Cakes {
		cakes[i] = cakeWire{
			ID:          c.ID,
			Name:        c.Name,
			Description: c.Description,
			Origin:      c.Origin,
		}
	}
	return encodeResponse(catalogResponse{
		Cakes:  cakes,
		SHA256: deps.cat.SHA256,
	})
}
