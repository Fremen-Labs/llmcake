package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"llmcake/internal/cartridge"
	"llmcake/internal/cartridge/dungeon"
	"llmcake/internal/engine"
)

type autoDelveReq struct {
	PlayerName   string `json:"player_name,omitempty"`
	BotID        string `json:"bot_id,omitempty"`
	AvatarID     string `json:"avatar_id,omitempty"`
	SeedOverride *int64 `json:"seed_override,omitempty"`
	SeedCode     string `json:"seed_code,omitempty"`
	Daily        bool   `json:"daily,omitempty"`
	Hardcore     bool   `json:"hardcore,omitempty"`
	Difficulty   string `json:"difficulty,omitempty"`
	MaxTurns     int    `json:"max_turns,omitempty"`
	TZ           string `json:"tz,omitempty"`
}

func (s *Server) dungeonAutoDelve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	if !s.checkWriteCSRF(w, r) {
		return
	}
	r.Body = http.MaxBytesReader(underlyingWriter(w), r.Body, maxCartridgeBodyBytes)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		s.writeErr(w, http.StatusBadRequest, "bad-request", "")
		return
	}
	var req autoDelveReq
	if len(strings.TrimSpace(string(body))) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			s.writeErr(w, http.StatusBadRequest, "bad-request", "invalid JSON")
			return
		}
	}

	cart, ok := s.cartridges.Get(dungeon.CartridgeID)
	if !ok {
		s.writeErr(w, http.StatusNotFound, "not-found", "dungeon cartridge unavailable")
		return
	}
	dung, ok := cart.(*dungeon.Cartridge)
	if !ok {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}

	if !dungeon.ValidDifficulty(req.Difficulty) {
		s.writeErr(w, http.StatusBadRequest, "invalid-difficulty", "difficulty must be one of casual, standard, nightmare, burnt_batch")
		return
	}
	list, err := s.backend.List(r.Context())
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}

	avatar := s.cartridges.Avatars().DefaultAvatar()
	if req.AvatarID != "" {
		for _, preset := range s.cartridges.Avatars().Presets() {
			if preset.ID == req.AvatarID {
				avatar = preset
				break
			}
		}
	}
	playerName := strings.TrimSpace(req.PlayerName)
	if playerName == "" {
		playerName = avatar.Name
	}
	botID := strings.TrimSpace(req.BotID)
	if botID == "" {
		botID = strings.ToLower(strings.ReplaceAll(playerName, " ", "-"))
	}

	exp, _, _ := s.cartridges.Store().GetExpansions()
	startOpts := cartridge.StartOptions{
		SessionID:        "autodelve-" + time.Now().UTC().Format("20060102150405"),
		PlayerName:       playerName,
		BotID:            botID,
		Avatar:           avatar,
		Claims:           list.Records,
		Catalog:          s.backend.Catalog(),
		NowUnixMs:        time.Now().UnixMilli(),
		Expansions:       exp,
		HasReleaseCake:   engine.HasMilestoneKind(s.backend.Home(), engine.MilestoneReleaseCake),
		HasBugSquashTart: engine.HasMilestoneKind(s.backend.Home(), engine.MilestoneBugSquashTart),
		Hardcore:         req.Hardcore,
		Difficulty:       strings.TrimSpace(req.Difficulty),
	}

	recordStats := false
	if req.Daily {
		day, _, _ := cartridge.LocalDay(time.Now(), requestTZ(r, req.TZ))
		dSeed, _ := cartridge.DailySeed(dungeon.CartridgeID, day)
		startOpts.SeedOverride = dSeed
		startOpts.HasSeed = true
		startOpts.IsDaily = true
		startOpts.DailyDate = day
		ranked, _ := s.cartridges.Store().ClaimDailyAttempt(day, dungeon.CartridgeID+"-autodelve", botID)
		startOpts.DailyRanked = ranked
		recordStats = ranked
		if ranked {
			_, _ = s.cartridges.Store().RecordStats("Daily Auto-Delve", func(ps *cartridge.PlayerStats) {
				ps.DailyRunsCompleted++
			})
		}
	} else if strings.TrimSpace(req.SeedCode) != "" {
		if parsed, ok := cartridge.ParseSeedCode(req.SeedCode); ok {
			startOpts.SeedOverride = parsed
			startOpts.HasSeed = true
		} else {
			s.writeErr(w, http.StatusBadRequest, "invalid-seed-code", "seed_code must match CRYPT-XXXX-XXXX")
			return
		}
	} else if req.SeedOverride != nil {
		startOpts.SeedOverride = *req.SeedOverride
		startOpts.HasSeed = true
	}

	replay, err := dung.RunAutoDelve(r.Context(), dungeon.AutoDelveOptions{
		Start:       startOpts,
		MaxTurns:    req.MaxTurns,
		RecordStats: recordStats,
	})
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}

	if recordStats && replay.Summary.FinalScore > 0 {
		_ = s.cartridges.Store().RecordScore(cartridge.LeaderboardEntry{
			ID:             startOpts.SessionID,
			CartridgeID:    dungeon.CartridgeID,
			PlayerName:     playerName + " [BOT]",
			BotID:          botID,
			AvatarID:       avatar.ID,
			AvatarName:     avatar.Name,
			Score:          replay.Summary.FinalScore,
			Turns:          replay.Summary.TurnsPlayed,
			SignatureCake:  "Daily Auto-Delve",
			AchievedUnixMs: time.Now().UnixMilli(),
		})
	}

	s.writeJSON(w, http.StatusOK, replay, "")
}

func secondsUntilNextUTCDay(now time.Time) int {
	utc := now.UTC()
	next := time.Date(utc.Year(), utc.Month(), utc.Day()+1, 0, 0, 0, 0, time.UTC)
	sec := int(next.Sub(utc).Seconds())
	if sec < 1 {
		return 1
	}
	return sec
}
