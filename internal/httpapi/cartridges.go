package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"context"
	"crypto/rand"
	"encoding/hex"
	"llmcake/internal/cartridge"
	"llmcake/internal/cartridge/dungeon"
	"llmcake/internal/engine"
	"llmcake/internal/gear"
)

const maxCartridgeBodyBytes = 16384

type cartridgeCatalogItem struct {
	cartridge.CartridgeMeta
	Unlocked     bool  `json:"unlocked"`
	SlicesEarned int   `json:"slices_earned"`
	SlicesNeeded int   `json:"slices_needed"`
	UnlockedAtMs int64 `json:"unlocked_at_unix_ms,omitempty"`
}

type cartridgesListJSON struct {
	Cartridges         []cartridgeCatalogItem         `json:"cartridges"`
	SlicesEarned       int                            `json:"slices_earned"`
	DefaultAvatar      cartridge.AvatarSpec           `json:"default_avatar"`
	AvatarPresets      []cartridge.AvatarSpec         `json:"avatar_presets"`
	WalletBalance      int                            `json:"wallet_balance"`
	Expansions         cartridge.DungeonExpansions    `json:"expansions"`
	ExpansionTracks    []cartridge.ExpansionTrackInfo `json:"expansion_tracks"`
	MUDExpansions      cartridge.MUDExpansions        `json:"mud_expansions"`
	MUDExpansionTracks []cartridge.ExpansionTrackInfo `json:"mud_expansion_tracks"`
	LoreChapters       []cartridge.LoreChapter        `json:"lore_chapters"`
}

type unlockResponseJSON struct {
	CartridgeID  string `json:"cartridge_id"`
	Unlocked     bool   `json:"unlocked"`
	SlicesEarned int    `json:"slices_earned"`
	UnlockedAtMs int64  `json:"unlocked_at_unix_ms"`
}

type startSessionReq struct {
	PlayerName   string                `json:"player_name,omitempty"`
	BotID        string                `json:"bot_id,omitempty"`
	AvatarID     string                `json:"avatar_id,omitempty"`
	Avatar       *cartridge.AvatarSpec `json:"avatar,omitempty"`
	SeedOverride *int64                `json:"seed_override,omitempty"`
	SeedCode     string                `json:"seed_code,omitempty"`
	Daily        bool                  `json:"daily,omitempty"`
	Hardcore     bool                  `json:"hardcore,omitempty"`
	Difficulty   string                `json:"difficulty,omitempty"`
	TZ           string                `json:"tz,omitempty"`
}

type leaderboardJSON struct {
	CartridgeID string                       `json:"cartridge_id"`
	Entries     []cartridge.LeaderboardEntry `json:"entries"`
}

type sessionClockJSON struct {
	NextResetAt string `json:"next_reset_at"`
	ResetTZ     string `json:"reset_tz"`
}

type sessionViewJSON struct {
	cartridge.SessionState
	sessionClockJSON
}

type actionViewJSON struct {
	cartridge.ActionResponse
	sessionClockJSON
}

// requestTZ reads an optional IANA timezone from the query string, falling back
// to a JSON body field when the query is empty.
func requestTZ(r *http.Request, bodyTZ string) string {
	if q := strings.TrimSpace(r.URL.Query().Get("tz")); q != "" {
		return q
	}
	return strings.TrimSpace(bodyTZ)
}

func clockFor(tz string) sessionClockJSON {
	_, next, name := cartridge.LocalDay(time.Now(), tz)
	return sessionClockJSON{NextResetAt: next, ResetTZ: name}
}

// publicSession returns a response copy. Sugar Crypt state is fog-masked so
// unexplored tiles, and anything standing on them, are not sent. The stored
// session is never modified.
func publicSession(sess cartridge.SessionState) cartridge.SessionState {
	if sess.CartridgeID != dungeon.CartridgeID || len(sess.State) == 0 {
		return sess
	}
	var st dungeon.State
	if err := json.Unmarshal(sess.State, &st); err != nil {
		return sess
	}
	raw, err := json.Marshal(dungeon.MaskFog(st))
	if err != nil {
		return sess
	}
	sess.State = raw
	return sess
}

func (s *Server) cartridgesList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	list, err := s.backend.List(r.Context())
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	slicesEarned := len(list.Records)
	unlockedMap, err := s.cartridges.Store().UnlockedMap()
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}

	includeHidden := strings.EqualFold(r.URL.Query().Get("include_hidden"), "true") || r.URL.Query().Get("include_hidden") == "1"
	metas := s.cartridges.List(includeHidden)
	items := make([]cartridgeCatalogItem, 0, len(metas))
	for _, meta := range metas {
		unlockedAt, unlocked := unlockedMap[meta.ID]
		if meta.UnlockSlices == 0 {
			unlocked = true
		}
		needed := meta.UnlockSlices - slicesEarned
		if needed < 0 {
			needed = 0
		}
		items = append(items, cartridgeCatalogItem{
			CartridgeMeta: meta,
			Unlocked:      unlocked,
			SlicesEarned:  slicesEarned,
			SlicesNeeded:  needed,
			UnlockedAtMs:  unlockedAt,
		})
	}

	gearSt, _ := gear.Load(s.backend.Home())
	exp, cartSpent, _ := s.cartridges.Store().GetExpansions()
	mudExp, _, _ := s.cartridges.Store().GetMUDExpansions()
	walletBal := slicesEarned - gearSt.Spent - cartSpent
	if walletBal < 0 {
		walletBal = 0
	}

	s.writeJSON(w, http.StatusOK, cartridgesListJSON{
		Cartridges:         items,
		SlicesEarned:       slicesEarned,
		DefaultAvatar:      s.cartridges.Avatars().DefaultAvatar(),
		AvatarPresets:      s.cartridges.Avatars().Presets(),
		WalletBalance:      walletBal,
		Expansions:         exp,
		ExpansionTracks:    cartridge.DescribeExpansions(exp),
		MUDExpansions:      mudExp,
		MUDExpansionTracks: cartridge.DescribeMUDExpansions(mudExp),
		LoreChapters:       cartridge.LoreChronicle(),
	}, "")
}

func (s *Server) cartridgeUnlock(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	if !s.checkWriteCSRF(w, r) {
		return
	}
	cartID := r.PathValue("id")
	cart, ok := s.cartridges.Get(cartID)
	if !ok {
		s.writeErr(w, http.StatusNotFound, "not-found", "unknown cartridge")
		return
	}
	list, err := s.backend.List(r.Context())
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	slicesEarned := len(list.Records)
	meta := cart.Meta()
	if slicesEarned < meta.UnlockSlices {
		s.writeErr(w, http.StatusPaymentRequired, "insufficient-slices", "earn more cake slices to unlock this cartridge")
		return
	}
	now := time.Now().UnixMilli()
	if err := s.cartridges.Store().MarkUnlocked(meta.ID, now); err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	s.writeJSON(w, http.StatusOK, unlockResponseJSON{
		CartridgeID:  meta.ID,
		Unlocked:     true,
		SlicesEarned: slicesEarned,
		UnlockedAtMs: now,
	}, "")
}

func (s *Server) cartridgeSessions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	if !s.checkWriteCSRF(w, r) {
		return
	}
	cartID := r.PathValue("id")
	cart, ok := s.cartridges.Get(cartID)
	if !ok {
		s.writeErr(w, http.StatusNotFound, "not-found", "unknown cartridge")
		return
	}
	list, err := s.backend.List(r.Context())
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	slicesEarned := len(list.Records)
	meta := cart.Meta()
	unlockedMap, err := s.cartridges.Store().UnlockedMap()
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	if meta.UnlockSlices > 0 {
		if _, unlocked := unlockedMap[meta.ID]; !unlocked {
			if slicesEarned < meta.UnlockSlices {
				s.writeErr(w, http.StatusForbidden, "cartridge-locked", "unlock this cartridge once you have enough slices")
				return
			}
			// Auto-unlock smoothly if threshold is met when a bot/user starts directly.
			_ = s.cartridges.Store().MarkUnlocked(meta.ID, time.Now().UnixMilli())
		}
	}

	r.Body = http.MaxBytesReader(underlyingWriter(w), r.Body, maxCartridgeBodyBytes)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			s.writeErr(w, http.StatusRequestEntityTooLarge, "too-large", "")
			return
		}
		s.writeErr(w, http.StatusBadRequest, "bad-request", "")
		return
	}

	var req startSessionReq
	if len(bytes.TrimSpace(body)) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			s.writeErr(w, http.StatusBadRequest, "bad-request", "invalid JSON")
			return
		}
	}

	avatarSpec := req.Avatar
	if avatarSpec == nil && strings.TrimSpace(req.AvatarID) != "" {
		if preset, found := s.cartridges.Avatars().GetAvatar(strings.TrimSpace(req.AvatarID)); found {
			avatarSpec = &preset
		}
	}
	avatar := cartridge.NormalizeAvatar(avatarSpec, s.cartridges.Avatars())

	sessionID, err := newSessionID()
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}

	opts := cartridge.StartOptions{
		SessionID:        sessionID,
		PlayerName:       strings.TrimSpace(req.PlayerName),
		BotID:            strings.TrimSpace(req.BotID),
		Avatar:           avatar,
		Claims:           list.Records,
		Catalog:          s.backend.Catalog(),
		NowUnixMs:        time.Now().UnixMilli(),
		Expansions:       func() cartridge.DungeonExpansions { e, _, _ := s.cartridges.Store().GetExpansions(); return e }(),
		MUDExpansions:    func() cartridge.MUDExpansions { e, _, _ := s.cartridges.Store().GetMUDExpansions(); return e }(),
		HasReleaseCake:   engine.HasMilestoneKind(s.backend.Home(), engine.MilestoneReleaseCake),
		HasBugSquashTart: engine.HasMilestoneKind(s.backend.Home(), engine.MilestoneBugSquashTart),
		Hardcore:         req.Hardcore,
		Difficulty:       strings.TrimSpace(req.Difficulty),
	}
	tz := requestTZ(r, req.TZ)
	if req.Daily {
		day, _, _ := cartridge.LocalDay(time.Now(), tz)
		dSeed, _ := cartridge.DailySeed(cartID, day)
		opts.SeedOverride = dSeed
		opts.HasSeed = true
		opts.IsDaily = true
		opts.DailyDate = day
		pKey := opts.BotID
		if pKey == "" {
			pKey = opts.PlayerName
		}
		if pKey == "" {
			pKey = "default"
		}
		ranked, _ := s.cartridges.Store().ClaimDailyAttempt(day, cartID, pKey)
		opts.DailyRanked = ranked
		if ranked {
			_, _ = s.cartridges.Store().RecordStats("Daily Challenge", func(ps *cartridge.PlayerStats) {
				ps.DailyRunsCompleted++
			})
		}
	} else if strings.TrimSpace(req.SeedCode) != "" {
		if parsedSeed, ok := cartridge.ParseSeedCode(req.SeedCode); ok {
			opts.SeedOverride = parsedSeed
			opts.HasSeed = true
		} else {
			s.writeErr(w, http.StatusBadRequest, "invalid-seed-code", "seed_code must match CRYPT-XXXX-XXXX or CRUMB-XXXX-XXXX")
			return
		}
	} else if req.SeedOverride != nil {
		opts.SeedOverride = *req.SeedOverride
		opts.HasSeed = true
	}

	if cartID == dungeon.CartridgeID && !dungeon.ValidDifficulty(req.Difficulty) {
		s.writeErr(w, http.StatusBadRequest, "invalid-difficulty", "difficulty must be one of casual, standard, nightmare, burnt_batch")
		return
	}
	sess, err := cart.Start(r.Context(), opts)
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	if err := s.cartridges.Store().SaveSession(sess); err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	s.writeJSON(w, http.StatusCreated, sessionViewJSON{SessionState: publicSession(sess), sessionClockJSON: clockFor(tz)}, "")
}

func (s *Server) cartridgeSessionGet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	cartID := r.PathValue("id")
	if _, ok := s.cartridges.Get(cartID); !ok {
		s.writeErr(w, http.StatusNotFound, "not-found", "unknown cartridge")
		return
	}
	sessionID := r.PathValue("sessionId")
	sess, err := s.cartridges.Store().GetSession(cartID, sessionID)
	if err != nil {
		if errors.Is(err, cartridge.ErrUnknownSession) {
			s.writeErr(w, http.StatusNotFound, "not-found", "unknown session")
			return
		}
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	s.writeJSON(w, http.StatusOK, sessionViewJSON{SessionState: publicSession(sess), sessionClockJSON: clockFor(requestTZ(r, ""))}, "")
}

func (s *Server) cartridgeSessionAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	if !s.checkWriteCSRF(w, r) {
		return
	}
	cartID := r.PathValue("id")
	cart, ok := s.cartridges.Get(cartID)
	if !ok {
		s.writeErr(w, http.StatusNotFound, "not-found", "unknown cartridge")
		return
	}
	sessionID := r.PathValue("sessionId")
	sess, err := s.cartridges.Store().GetSession(cartID, sessionID)
	if err != nil {
		if errors.Is(err, cartridge.ErrUnknownSession) {
			s.writeErr(w, http.StatusNotFound, "not-found", "unknown session")
			return
		}
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}

	r.Body = http.MaxBytesReader(underlyingWriter(w), r.Body, maxBodyBytes)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			s.writeErr(w, http.StatusRequestEntityTooLarge, "too-large", "")
			return
		}
		s.writeErr(w, http.StatusBadRequest, "bad-request", "")
		return
	}
	var act cartridge.ActionRequest
	if err := json.Unmarshal(body, &act); err != nil {
		s.writeErr(w, http.StatusBadRequest, "bad-request", "invalid JSON")
		return
	}

	resp, err := cart.Step(r.Context(), sess, act)
	if err != nil {
		switch {
		case errors.Is(err, cartridge.ErrSessionEnded):
			s.writeErr(w, http.StatusConflict, "session-ended", "session has already ended")
		case errors.Is(err, cartridge.ErrInvalidAction):
			s.writeErr(w, http.StatusBadRequest, "invalid-action", err.Error())
		default:
			s.writeErr(w, http.StatusInternalServerError, "internal", "")
		}
		return
	}

	if resp.PuzzleCakeGranted {
		if bEng, ok := s.backend.(interface {
			AwardPuzzleCake(ctx context.Context, title string) (engine.Result, error)
		}); ok {
			if cakeRes, err := bEng.AwardPuzzleCake(r.Context(), resp.PuzzleCakeName); err == nil {
				resp.PuzzleCakeName = cakeRes.CakeName
				s.noteLedgerSeq(cakeRes.Seq)
				s.broker.publish(liveEvent{Kind: "claim", CakeName: cakeRes.CakeName, Seq: cakeRes.Seq})
			}
		}
	}
	if err := s.cartridges.Store().SaveSession(resp.Session); err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	if resp.Session.Score > 0 {
		sigCake := "The Crumbless Void"
		if len(resp.Session.AttributedCakes) > 0 {
			sigCake = resp.Session.AttributedCakes[0].CakeName
		}
		entry := cartridge.LeaderboardEntry{
			ID:             resp.Session.ID,
			CartridgeID:    resp.Session.CartridgeID,
			PlayerName:     resp.Session.PlayerName,
			BotID:          resp.Session.BotID,
			AvatarID:       resp.Session.Avatar.ID,
			AvatarName:     resp.Session.Avatar.Name,
			Score:          resp.Session.Score,
			Turns:          resp.Session.Turn,
			SignatureCake:  sigCake,
			AchievedUnixMs: resp.Session.UpdatedUnixMs,
		}
		_ = s.cartridges.Store().RecordScore(entry)
		if resp.Session.IsDaily && resp.Session.DailyRanked && resp.Session.DailyDate != "" {
			_ = s.cartridges.Store().RecordDailyScore(resp.Session.DailyDate, entry)
		}
	}
	resp.Session = publicSession(resp.Session)
	var tzBody struct {
		TZ string `json:"tz"`
	}
	_ = json.Unmarshal(body, &tzBody)
	s.writeJSON(w, http.StatusOK, actionViewJSON{ActionResponse: resp, sessionClockJSON: clockFor(requestTZ(r, tzBody.TZ))}, "")
}

func (s *Server) cartridgeLeaderboard(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	cartID := r.PathValue("id")
	if _, ok := s.cartridges.Get(cartID); !ok {
		s.writeErr(w, http.StatusNotFound, "not-found", "unknown cartridge")
		return
	}
	entries, err := s.cartridges.Store().Leaderboard(cartID)
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	s.writeJSON(w, http.StatusOK, leaderboardJSON{
		CartridgeID: cartID,
		Entries:     entries,
	}, "")
}

func newSessionID() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw[:]), nil
}

type expandReq struct {
	Upgrade string `json:"upgrade"`
}

type expandRespJSON struct {
	CartridgeID        string                         `json:"cartridge_id"`
	Upgrade            string                         `json:"upgrade"`
	Cost               int                            `json:"cost"`
	WalletBalance      int                            `json:"wallet_balance"`
	SlicesEarned       int                            `json:"slices_earned"`
	Expansions         cartridge.DungeonExpansions    `json:"expansions"`
	ExpansionTracks    []cartridge.ExpansionTrackInfo `json:"expansion_tracks"`
	MUDExpansions      cartridge.MUDExpansions        `json:"mud_expansions"`
	MUDExpansionTracks []cartridge.ExpansionTrackInfo `json:"mud_expansion_tracks"`
}

func (s *Server) cartridgeExpand(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	if !s.checkWriteCSRF(w, r) {
		return
	}
	cartID := r.PathValue("id")
	if cartID != "dungeon-crawler" && cartID != "hidden-mud" {
		s.writeErr(w, http.StatusNotFound, "not-found", "expansions are available for dungeon-crawler and hidden-mud")
		return
	}

	r.Body = http.MaxBytesReader(underlyingWriter(w), r.Body, maxBodyBytes)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		s.writeErr(w, http.StatusBadRequest, "bad-request", "")
		return
	}
	var req expandReq
	if err := json.Unmarshal(body, &req); err != nil || strings.TrimSpace(req.Upgrade) == "" {
		s.writeErr(w, http.StatusBadRequest, "bad-request", "provide upgrade: crypt_size, bakery_horde, or gilded_pantry")
		return
	}

	list, err := s.backend.List(r.Context())
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	slicesEarned := len(list.Records)
	gearSt, err := gear.Load(s.backend.Home())
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	_, prevCartSpent, err := s.cartridges.Store().GetExpansions()
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	available := slicesEarned - gearSt.Spent - prevCartSpent
	if available < 0 {
		available = 0
	}

	var (
		exp          cartridge.DungeonExpansions
		mudExp       cartridge.MUDExpansions
		newCartSpent int
		cost         int
	)
	if cartID == "dungeon-crawler" {
		exp, newCartSpent, cost, err = s.cartridges.Store().UpgradeExpansion(strings.TrimSpace(req.Upgrade), available)
		mudExp, _, _ = s.cartridges.Store().GetMUDExpansions()
	} else {
		mudExp, newCartSpent, cost, err = s.cartridges.Store().UpgradeMUDExpansion(strings.TrimSpace(req.Upgrade), available)
		exp, _, _ = s.cartridges.Store().GetExpansions()
	}
	if err != nil {
		switch {
		case errors.Is(err, cartridge.ErrUnknownUpgrade):
			s.writeErr(w, http.StatusBadRequest, "unknown-upgrade", "unknown expansion track for "+cartID)
		case errors.Is(err, cartridge.ErrMaxTier):
			s.writeErr(w, http.StatusConflict, "max-tier", "upgrade is already at max tier")
		case errors.Is(err, cartridge.ErrInsufficient):
			s.writeErr(w, http.StatusPaymentRequired, "insufficient-slices", "not enough cake slices in wallet balance")
		default:
			s.writeErr(w, http.StatusInternalServerError, "internal", "")
		}
		return
	}

	_, _ = s.cartridges.Store().RecordStats("Arcade Expansion", func(ps *cartridge.PlayerStats) {
		ps.ExpansionsBought++
	})
	newBal := slicesEarned - gearSt.Spent - newCartSpent
	if newBal < 0 {
		newBal = 0
	}
	s.writeJSON(w, http.StatusOK, expandRespJSON{
		CartridgeID:        cartID,
		Upgrade:            strings.TrimSpace(req.Upgrade),
		Cost:               cost,
		WalletBalance:      newBal,
		SlicesEarned:       slicesEarned,
		Expansions:         exp,
		ExpansionTracks:    cartridge.DescribeExpansions(exp),
		MUDExpansions:      mudExp,
		MUDExpansionTracks: cartridge.DescribeMUDExpansions(mudExp),
	}, "")
}

type awardsResponseJSON struct {
	Awards        []cartridge.AwardView `json:"awards"`
	Stats         cartridge.PlayerStats `json:"stats"`
	UnlockedCount int                   `json:"unlocked_count"`
	TotalCount    int                   `json:"total_count"`
}

func (s *Server) cartridgeAwards(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	views, stats, err := s.cartridges.Store().GetAwards()
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	unlocked := 0
	for _, v := range views {
		if v.Unlocked {
			unlocked++
		}
	}
	s.writeJSON(w, http.StatusOK, awardsResponseJSON{
		Awards:        views,
		Stats:         stats,
		UnlockedCount: unlocked,
		TotalCount:    len(views),
	}, "")
}
