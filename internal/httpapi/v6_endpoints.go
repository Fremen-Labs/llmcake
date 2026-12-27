package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"llmcake/internal/cartridge"
	"llmcake/internal/engine"
)

type botLeaderboardRow struct {
	BotID            string `json:"bot_id"`
	BotName          string `json:"bot_name"`
	Slices           int    `json:"slices"`
	BestCryptScore   int    `json:"best_crypt_score"`
	BestMudScore     int    `json:"best_mud_score"`
	MilestonesEarned int    `json:"milestones_earned"`
	AwardsUnlocked   int    `json:"awards_unlocked"`
}

type botsResponseJSON struct {
	Bots []botLeaderboardRow `json:"bots"`
}

func (s *Server) botsList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	list, err := s.backend.List(r.Context())
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	byID := map[string]*botLeaderboardRow{}
	ensure := func(id, name string) *botLeaderboardRow {
		if id == "" {
			id = "default"
		}
		row, ok := byID[id]
		if !ok {
			if name == "" {
				if id == "default" {
					name = "Primary Baker"
				} else {
					name = id
				}
			}
			row = &botLeaderboardRow{BotID: id, BotName: name}
			byID[id] = row
		} else if name != "" && (row.BotName == "" || row.BotName == id || row.BotName == "Primary Baker") {
			row.BotName = name
		}
		return row
	}

	for _, rec := range list.Records {
		row := ensure(rec.BotID, rec.BotName)
		row.Slices++
	}
	if bEng, ok := s.backend.(*engine.Engine); ok {
		if ms, err := bEng.ListMilestones(); err == nil {
			for _, m := range ms {
				row := ensure(m.BotID, m.BotName)
				row.MilestonesEarned++
			}
		}
	}
	for _, entry := range s.cartridges.Store().AllLeaderboardEntries() {
		id := entry.BotID
		if id == "" {
			id = "default"
		}
		row := ensure(id, entry.PlayerName)
		if entry.CartridgeID == "dungeon-crawler" && entry.Score > row.BestCryptScore {
			row.BestCryptScore = entry.Score
		}
		if entry.CartridgeID == "hidden-mud" && entry.Score > row.BestMudScore {
			row.BestMudScore = entry.Score
		}
	}
	views, _, _ := s.cartridges.Store().GetAwards()
	unlocked := 0
	for _, v := range views {
		if v.Unlocked {
			unlocked++
		}
	}
	if row, ok := byID["default"]; ok {
		row.AwardsUnlocked = unlocked
	}

	rows := make([]botLeaderboardRow, 0, len(byID))
	for _, r := range byID {
		rows = append(rows, *r)
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Slices != rows[j].Slices {
			return rows[i].Slices > rows[j].Slices
		}
		return (rows[i].BestCryptScore + rows[i].BestMudScore) > (rows[j].BestCryptScore + rows[j].BestMudScore)
	})
	s.writeJSON(w, http.StatusOK, botsResponseJSON{Bots: rows}, "")
}

type milestonesListJSON struct {
	Milestones       []engine.MilestoneRecord `json:"milestones"`
	HasReleaseCake   bool                     `json:"has_release_cake"`
	HasBugSquashTart bool                     `json:"has_bug_squash_tart"`
}

func (s *Server) milestones(w http.ResponseWriter, r *http.Request) {
	bEng, ok := s.backend.(*engine.Engine)
	if !ok {
		s.writeErr(w, http.StatusServiceUnavailable, "unavailable", "")
		return
	}
	switch r.Method {
	case http.MethodGet:
		recs, err := bEng.ListMilestones()
		if err != nil {
			s.writeErr(w, http.StatusInternalServerError, "internal", "")
			return
		}
		s.writeJSON(w, http.StatusOK, milestonesListJSON{
			Milestones:       recs,
			HasReleaseCake:   engine.HasMilestoneKind(bEng.Home(), engine.MilestoneReleaseCake),
			HasBugSquashTart: engine.HasMilestoneKind(bEng.Home(), engine.MilestoneBugSquashTart),
		}, "")
	case http.MethodPost:
		if !s.checkWriteCSRF(w, r) {
			return
		}
		r.Body = http.MaxBytesReader(underlyingWriter(w), r.Body, maxBodyBytes)
		body, err := io.ReadAll(r.Body)
		if err != nil {
			s.writeErr(w, http.StatusBadRequest, "bad-request", "")
			return
		}
		var req engine.MilestoneRequest
		if err := json.Unmarshal(body, &req); err != nil {
			s.writeErr(w, http.StatusBadRequest, "bad-request", "invalid JSON")
			return
		}
		rec, cakeRes, err := bEng.AwardMilestone(r.Context(), req)
		if err != nil {
			switch {
			case errors.Is(err, engine.ErrInvalidMilestone):
				s.writeErr(w, http.StatusBadRequest, "invalid-milestone", err.Error())
			case errors.Is(err, engine.ErrDuplicateMilestone):
				s.writeErrDetail(w, http.StatusConflict, "duplicate-milestone", "duplicate-milestone", "This commit/PR milestone was already claimed for a cake slice; each shipped commit or PR can only be rewarded once.", 0)
			case errors.Is(err, engine.ErrMilestoneDailyCap):
				waitSec := secondsUntilNextUTCDay(time.Now())
				s.writeErrDetail(w, http.StatusTooManyRequests, "daily-cap", "daily-cap", fmt.Sprintf("Daily milestone cake cap reached (max 6 shipped-work milestones per UTC day). Try again after midnight UTC (in %ds).", waitSec), waitSec)
			default:
				s.writeErr(w, http.StatusInternalServerError, "internal", "")
			}
			return
		}
		s.broker.publish(liveEvent{Kind: "claim", CakeName: cakeRes.CakeName})
		s.writeJSON(w, http.StatusCreated, rec, "")
	default:
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
	}
}

type dailyChallengeJSON struct {
	DateUTC         string                       `json:"date_utc"`
	DungeonSeedCode string                       `json:"dungeon_seed_code"`
	MudSeedCode     string                       `json:"mud_seed_code"`
	DungeonEntries  []cartridge.LeaderboardEntry `json:"dungeon_leaderboard"`
	MudEntries      []cartridge.LeaderboardEntry `json:"mud_leaderboard"`
}

func (s *Server) cartridgeDaily(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	day := cartridge.TodayUTC()
	_, dCode := cartridge.DailySeed("dungeon-crawler", day)
	_, mCode := cartridge.DailySeed("hidden-mud", day)
	s.writeJSON(w, http.StatusOK, dailyChallengeJSON{
		DateUTC:         day,
		DungeonSeedCode: dCode,
		MudSeedCode:     mCode,
		DungeonEntries:  s.cartridges.Store().DailyLeaderboard(day, "dungeon-crawler"),
		MudEntries:      s.cartridges.Store().DailyLeaderboard(day, "hidden-mud"),
	}, "")
}

type floorNoteReq struct {
	Floor  int    `json:"floor"`
	X      int    `json:"x"`
	Y      int    `json:"y"`
	Author string `json:"author"`
	BotID  string `json:"bot_id,omitempty"`
	Text   string `json:"text"`
}

func (s *Server) dungeonFloorNotes(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		floor := 1
		if raw := r.URL.Query().Get("floor"); raw != "" {
			if n, err := strconv.Atoi(raw); err == nil && n > 0 {
				floor = n
			}
		}
		s.writeJSON(w, http.StatusOK, map[string]any{
			"floor": floor,
			"notes": s.cartridges.Store().FloorNotes(floor),
		}, "")
	case http.MethodPost:
		if !s.checkWriteCSRF(w, r) {
			return
		}
		r.Body = http.MaxBytesReader(underlyingWriter(w), r.Body, maxBodyBytes)
		body, err := io.ReadAll(r.Body)
		if err != nil {
			s.writeErr(w, http.StatusBadRequest, "bad-request", "")
			return
		}
		var req floorNoteReq
		if err := json.Unmarshal(body, &req); err != nil {
			s.writeErr(w, http.StatusBadRequest, "bad-request", "invalid JSON")
			return
		}
		txt := strings.TrimSpace(req.Text)
		if txt == "" {
			s.writeErr(w, http.StatusBadRequest, "bad-request", "text is required")
			return
		}
		if len(txt) > 80 {
			txt = txt[:80]
		}
		author := strings.TrimSpace(req.Author)
		if author == "" {
			author = "Anonymous Baker"
		}
		if req.Floor < 1 {
			req.Floor = 1
		}
		note := cartridge.FloorNote{
			ID:       fmt.Sprintf("n-%d-%d", req.Floor, time.Now().UnixNano()),
			Floor:    req.Floor,
			X:        req.X,
			Y:        req.Y,
			Author:   author,
			BotID:    strings.TrimSpace(req.BotID),
			Text:     txt,
			AtUnixMs: time.Now().UnixMilli(),
		}
		notes, err := s.cartridges.Store().AddFloorNote(note)
		if err != nil {
			s.writeErr(w, http.StatusInternalServerError, "internal", "")
			return
		}
		s.writeJSON(w, http.StatusCreated, map[string]any{"note": note, "notes": notes}, "")
	default:
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
	}
}
