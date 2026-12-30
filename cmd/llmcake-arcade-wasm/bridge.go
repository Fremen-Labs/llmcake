package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"sync"

	"llmcake/data"
	"llmcake/internal/cartridge"
	cartridgesvc "llmcake/internal/cartridge/service"
	"llmcake/internal/catalog"
	"llmcake/internal/jsonx"
	"llmcake/internal/ledger"
)

type economyPayload struct {
	Claims        []ledger.Record `json:"claims"`
	SlicesEarned  int             `json:"slices_earned"`
	WalletBalance int             `json:"wallet_balance"`
}

type bridgeResponse struct {
	OK     bool   `json:"ok"`
	Status int    `json:"status,omitempty"`
	Error  string `json:"error,omitempty"`
	Reason string `json:"reason,omitempty"`
	Data   any    `json:"data,omitempty"`
}

var (
	arcadeOnce sync.Once
	arcadeSvc  *cartridgesvc.Service
	arcadeCat  *catalog.Catalog
)

func initArcade() {
	arcadeOnce.Do(func() {
		if raw, err := data.Cakes(); err == nil {
			if c, err := catalog.Load(raw); err == nil {
				arcadeCat = c
			}
		}
		reg := cartridgesvc.NewDefaultRegistry("")
		arcadeSvc = cartridgesvc.New(reg, cartridgesvc.Options{
			PerBotUnlocks: true,
		})
	})
}

func encodeBridge(v any) string {
	b, err := jsonx.Encode(v)
	if err != nil {
		return `{"ok":false,"error":"marshal-failed","reason":"could not encode response"}`
	}
	return string(bytes.TrimRight(b, "\n"))
}

func encodeOK(data any) string {
	return encodeBridge(bridgeResponse{OK: true, Data: data})
}

func encodeErr(err error) string {
	var svcErr *cartridgesvc.Error
	if errors.As(err, &svcErr) {
		return encodeBridge(bridgeResponse{
			OK:     false,
			Status: svcErr.Status,
			Error:  svcErr.Code,
			Reason: svcErr.Message,
		})
	}
	return encodeBridge(bridgeResponse{
		OK:     false,
		Status: 500,
		Error:  "internal",
		Reason: err.Error(),
	})
}

func parseEconomy(ecoJSON string) cartridgesvc.EconomySnapshot {
	initArcade()
	var ep economyPayload
	if ecoJSON != "" {
		_ = json.Unmarshal([]byte(ecoJSON), &ep)
	}
	slices := ep.SlicesEarned
	if slices == 0 && len(ep.Claims) > 0 {
		slices = len(ep.Claims)
	}
	return cartridgesvc.EconomySnapshot{
		Claims:        ep.Claims,
		Catalog:       arcadeCat,
		SlicesEarned:  slices,
		WalletBalance: ep.WalletBalance,
	}
}

func arcadeImportStateJSON(stateJSON string) string {
	initArcade()
	if err := arcadeSvc.Store().ImportJSON([]byte(stateJSON)); err != nil {
		return encodeErr(err)
	}
	return encodeOK(map[string]bool{"imported": true})
}

func arcadeExportStateJSON() string {
	initArcade()
	raw, err := arcadeSvc.Store().ExportJSON()
	if err != nil {
		return encodeErr(err)
	}
	return string(raw)
}

func arcadeListJSON(ecoJSON string, includeHidden bool) string {
	initArcade()
	res, err := arcadeSvc.List(context.Background(), parseEconomy(ecoJSON), includeHidden)
	if err != nil {
		return encodeErr(err)
	}
	return encodeOK(res)
}

func arcadeUnlockJSON(ecoJSON, cartID string) string {
	initArcade()
	res, err := arcadeSvc.Unlock(context.Background(), parseEconomy(ecoJSON), cartID)
	if err != nil {
		return encodeErr(err)
	}
	return encodeOK(res)
}

func arcadeStartSessionJSON(ecoJSON, cartID, reqJSON, tz string) string {
	initArcade()
	var req cartridgesvc.StartSessionRequest
	if reqJSON != "" {
		if err := json.Unmarshal([]byte(reqJSON), &req); err != nil {
			return encodeBridge(bridgeResponse{OK: false, Status: 400, Error: "bad-request", Reason: "invalid JSON"})
		}
	}
	if tz == "" {
		tz = req.TZ
	}
	res, err := arcadeSvc.StartSession(context.Background(), parseEconomy(ecoJSON), cartID, req, tz)
	if err != nil {
		return encodeErr(err)
	}
	return encodeOK(res)
}

func arcadeGetSessionJSON(cartID, sessionID, tz string) string {
	initArcade()
	res, err := arcadeSvc.GetSession(context.Background(), cartID, sessionID, tz)
	if err != nil {
		return encodeErr(err)
	}
	return encodeOK(res)
}

func arcadeActionJSON(cartID, sessionID, actJSON, tz string) string {
	initArcade()
	var act cartridge.ActionRequest
	if err := json.Unmarshal([]byte(actJSON), &act); err != nil {
		return encodeBridge(bridgeResponse{OK: false, Status: 400, Error: "bad-request", Reason: "invalid JSON"})
	}
	res, err := arcadeSvc.Action(context.Background(), cartID, sessionID, act, tz)
	if err != nil {
		return encodeErr(err)
	}
	return encodeOK(res)
}

func arcadeLeaderboardJSON(cartID string) string {
	initArcade()
	res, err := arcadeSvc.Leaderboard(context.Background(), cartID)
	if err != nil {
		return encodeErr(err)
	}
	return encodeOK(res)
}

func arcadeExpandJSON(ecoJSON, cartID, upgrade string) string {
	initArcade()
	res, err := arcadeSvc.Expand(context.Background(), parseEconomy(ecoJSON), cartID, upgrade)
	if err != nil {
		return encodeErr(err)
	}
	return encodeOK(res)
}

func arcadeAwardsJSON() string {
	initArcade()
	res, err := arcadeSvc.Awards(context.Background())
	if err != nil {
		return encodeErr(err)
	}
	return encodeOK(res)
}

func arcadeDailyJSON(tz string) string {
	initArcade()
	res := arcadeSvc.Daily(context.Background(), tz)
	return encodeOK(res)
}

func arcadeFloorNotesJSON(floor int) string {
	initArcade()
	res := arcadeSvc.FloorNotes(context.Background(), floor)
	return encodeOK(res)
}

func arcadeAddFloorNoteJSON(reqJSON string) string {
	initArcade()
	var req cartridgesvc.FloorNoteRequest
	if err := json.Unmarshal([]byte(reqJSON), &req); err != nil {
		return encodeBridge(bridgeResponse{OK: false, Status: 400, Error: "bad-request", Reason: "invalid JSON"})
	}
	res, err := arcadeSvc.AddFloorNote(context.Background(), req)
	if err != nil {
		return encodeErr(err)
	}
	return encodeOK(res)
}

func arcadeAutoDelveJSON(ecoJSON, reqJSON, tz string) string {
	initArcade()
	var req cartridgesvc.AutoDelveRequest
	if reqJSON != "" {
		if err := json.Unmarshal([]byte(reqJSON), &req); err != nil {
			return encodeBridge(bridgeResponse{OK: false, Status: 400, Error: "bad-request", Reason: "invalid JSON"})
		}
	}
	if tz == "" {
		tz = req.TZ
	}
	res, err := arcadeSvc.AutoDelve(context.Background(), parseEconomy(ecoJSON), req, tz)
	if err != nil {
		return encodeErr(err)
	}
	return encodeOK(res)
}
