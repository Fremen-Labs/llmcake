// Package service provides shared Cartridge Arcade orchestration used by both
// the local HTTP API (internal/httpapi) and the browser WebAssembly build
// (cmd/llmcake-arcade-wasm) so the two cannot drift.
package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"llmcake/internal/cartridge"
	"llmcake/internal/cartridge/dungeon"
	"llmcake/internal/cartridge/mud"
	"llmcake/internal/catalog"
	"llmcake/internal/jsonx"
	"llmcake/internal/ledger"
)

// Error is a typed service error with HTTP status, machine code, and message.
type Error struct {
	Status  int    `json:"status"`
	Code    string `json:"error"`
	Message string `json:"reason"`
}

func (e *Error) Error() string {
	if e.Message != "" {
		return e.Code + ": " + e.Message
	}
	return e.Code
}

func errf(status int, code, msg string) *Error {
	return &Error{Status: status, Code: code, Message: msg}
}

// EconomySnapshot carries the caller's slice/wallet/catalog context into service calls.
type EconomySnapshot struct {
	Claims           []ledger.Record
	Catalog          *catalog.Catalog
	SlicesEarned     int
	WalletBalance    int
	HasReleaseCake   bool
	HasBugSquashTart bool
}

// PuzzleCakeAwarder is an optional hook (used by the local server) to grant a real
// ledger cake slice for a first-time puzzle solve. In public WASM mode it is nil
// so puzzle wins award trophies and score only.
type PuzzleCakeAwarder func(ctx context.Context, title string) (cakeName string, ok bool)

// Options configures a Service instance.
type Options struct {
	Now             func() time.Time
	AwardPuzzleCake PuzzleCakeAwarder
	// PerBotUnlocks enables public-site per-bot unlock gating:
	// - cartridges require the active bot's SlicesEarned >= UnlockSlices
	// - hidden cartridges (Crumb Zero) stay hidden until SlicesEarned >= UnlockSlices,
	//   and become visible once that threshold is reached.
	PerBotUnlocks bool
}

// Service orchestrates all Cartridge Arcade endpoints.
type Service struct {
	registry        *cartridge.Registry
	now             func() time.Time
	awardPuzzleCake PuzzleCakeAwarder
	perBotUnlocks   bool
}

// NewDefaultRegistry builds the standard registry with Sugar Crypt and Crumb Zero.
func NewDefaultRegistry(home string) *cartridge.Registry {
	st := cartridge.NewStore(home)
	reg := cartridge.NewRegistry(st, cartridge.NewBuiltinAvatarProvider())
	reg.Register(dungeon.NewWithStore(st))
	reg.Register(mud.New(st))
	return reg
}

// New creates a Service backed by reg.
func New(reg *cartridge.Registry, opts Options) *Service {
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	return &Service{
		registry:        reg,
		now:             nowFn,
		awardPuzzleCake: opts.AwardPuzzleCake,
		perBotUnlocks:   opts.PerBotUnlocks,
	}
}

// Registry returns the underlying cartridge registry.
func (s *Service) Registry() *cartridge.Registry {
	return s.registry
}

// Store returns the underlying cartridge store.
func (s *Service) Store() *cartridge.Store {
	return s.registry.Store()
}

// SessionClock holds timezone-aware daily-reset metadata.
type SessionClock struct {
	Day         string `json:"day"`
	NextResetAt string `json:"next_reset_at"`
	ResetTZ     string `json:"reset_tz"`
}

// ClockFor computes SessionClock for tz at the current time.
func (s *Service) ClockFor(tz string) SessionClock {
	day, nextReset, resetTZ := cartridge.LocalDay(s.now(), tz)
	return SessionClock{Day: day, NextResetAt: nextReset, ResetTZ: resetTZ}
}

// PublicSession strips sensitive fields before returning a SessionState to clients.
func PublicSession(sess cartridge.SessionState) cartridge.SessionState {
	if sess.CartridgeID != dungeon.CartridgeID || len(sess.State) == 0 {
		return sess
	}
	var st dungeon.State
	if err := json.Unmarshal(sess.State, &st); err != nil {
		return sess
	}
	raw, err := jsonx.Encode(dungeon.MaskFog(st))
	if err != nil {
		return sess
	}
	sess.State = bytes.TrimRight(raw, "\n")
	return sess
}

// CartridgeCatalogItem is one cartridge row returned by List.
type CartridgeCatalogItem struct {
	cartridge.CartridgeMeta
	Unlocked     bool  `json:"unlocked"`
	SlicesEarned int   `json:"slices_earned"`
	SlicesNeeded int   `json:"slices_needed"`
	UnlockedAtMs int64 `json:"unlocked_at_unix_ms,omitempty"`
}

// CartridgesListResponse mirrors GET /v1/cartridges.
type CartridgesListResponse struct {
	Cartridges         []CartridgeCatalogItem         `json:"cartridges"`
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

// List returns the cartridge catalog, unlock states, wallet balance, and expansions.
func (s *Service) List(_ context.Context, eco EconomySnapshot, includeHidden bool) (CartridgesListResponse, error) {
	slicesEarned := eco.SlicesEarned
	if slicesEarned < 0 {
		slicesEarned = 0
	}
	unlockedMap, err := s.registry.Store().UnlockedMap()
	if err != nil {
		return CartridgesListResponse{}, errf(http.StatusInternalServerError, "internal", "")
	}

	var metas []cartridge.CartridgeMeta
	if s.perBotUnlocks {
		// On public site: keep hidden cartridges (Crumb Zero) secret until the active
		// bot reaches its unlock threshold, then reveal it automatically.
		allMetas := s.registry.List(true)
		metas = make([]cartridge.CartridgeMeta, 0, len(allMetas))
		for _, meta := range allMetas {
			if meta.Hidden && slicesEarned < meta.UnlockSlices {
				continue
			}
			metas = append(metas, meta)
		}
	} else {
		metas = s.registry.List(includeHidden)
	}

	items := make([]CartridgeCatalogItem, 0, len(metas))
	for _, meta := range metas {
		unlockedAt, unlocked := unlockedMap[meta.ID]
		if meta.UnlockSlices == 0 {
			unlocked = true
		}
		if s.perBotUnlocks && meta.UnlockSlices > 0 {
			if slicesEarned < meta.UnlockSlices {
				unlocked = false
				unlockedAt = 0
			}
		}
		needed := meta.UnlockSlices - slicesEarned
		if needed < 0 {
			needed = 0
		}
		items = append(items, CartridgeCatalogItem{
			CartridgeMeta: meta,
			Unlocked:      unlocked,
			SlicesEarned:  slicesEarned,
			SlicesNeeded:  needed,
			UnlockedAtMs:  unlockedAt,
		})
	}

	exp, _, _ := s.registry.Store().GetExpansions()
	mudExp, _, _ := s.registry.Store().GetMUDExpansions()
	walletBal := eco.WalletBalance
	if walletBal < 0 {
		walletBal = 0
	}

	return CartridgesListResponse{
		Cartridges:         items,
		SlicesEarned:       slicesEarned,
		DefaultAvatar:      s.registry.Avatars().DefaultAvatar(),
		AvatarPresets:      s.registry.Avatars().Presets(),
		WalletBalance:      walletBal,
		Expansions:         exp,
		ExpansionTracks:    cartridge.DescribeExpansions(exp),
		MUDExpansions:      mudExp,
		MUDExpansionTracks: cartridge.DescribeMUDExpansions(mudExp),
		LoreChapters:       cartridge.LoreChronicle(),
	}, nil
}

// UnlockResponse mirrors POST /v1/cartridges/{id}/unlock.
type UnlockResponse struct {
	CartridgeID  string `json:"cartridge_id"`
	Unlocked     bool   `json:"unlocked"`
	SlicesEarned int    `json:"slices_earned"`
	UnlockedAtMs int64  `json:"unlocked_at_unix_ms"`
}

// Unlock marks a cartridge unlocked if SlicesEarned meets UnlockSlices.
func (s *Service) Unlock(_ context.Context, eco EconomySnapshot, cartID string) (UnlockResponse, error) {
	cart, ok := s.registry.Get(cartID)
	if !ok {
		return UnlockResponse{}, errf(http.StatusNotFound, "not-found", "unknown cartridge")
	}
	meta := cart.Meta()
	if eco.SlicesEarned < meta.UnlockSlices {
		return UnlockResponse{}, errf(http.StatusPaymentRequired, "insufficient-slices", "earn more cake slices to unlock this cartridge")
	}
	nowMs := s.now().UnixMilli()
	if err := s.registry.Store().MarkUnlocked(meta.ID, nowMs); err != nil {
		return UnlockResponse{}, errf(http.StatusInternalServerError, "internal", "")
	}
	return UnlockResponse{
		CartridgeID:  meta.ID,
		Unlocked:     true,
		SlicesEarned: eco.SlicesEarned,
		UnlockedAtMs: nowMs,
	}, nil
}

// StartSessionRequest mirrors POST /v1/cartridges/{id}/sessions body.
type StartSessionRequest struct {
	PlayerName   string                `json:"player_name,omitempty"`
	BotID        string                `json:"bot_id,omitempty"`
	AvatarID     string                `json:"avatar_id,omitempty"`
	Avatar       *cartridge.AvatarSpec `json:"avatar,omitempty"`
	SeedOverride *int64                `json:"seed_override,omitempty"`
	SeedCode     string                `json:"seed_code,omitempty"`
	Daily        bool                  `json:"daily,omitempty"`
	Hardcore     bool                  `json:"hardcore,omitempty"`
	Difficulty   string                `json:"difficulty,omitempty"`
	Practice     bool                  `json:"practice,omitempty"`
	TZ           string                `json:"tz,omitempty"`
}

// SessionView mirrors GET/POST session responses.
type SessionView struct {
	cartridge.SessionState
	SessionClock
}

func newSessionID() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw[:]), nil
}

// StartSession starts a new cartridge session (or a free unscored Sugar Crypt practice run).
func (s *Service) StartSession(ctx context.Context, eco EconomySnapshot, cartID string, req StartSessionRequest, tz string) (SessionView, error) {
	cart, ok := s.registry.Get(cartID)
	if !ok {
		return SessionView{}, errf(http.StatusNotFound, "not-found", "unknown cartridge")
	}
	meta := cart.Meta()
	isPractice := req.Practice && cartID == dungeon.CartridgeID

	if !isPractice {
		unlockedMap, err := s.registry.Store().UnlockedMap()
		if err != nil {
			return SessionView{}, errf(http.StatusInternalServerError, "internal", "")
		}
		if meta.UnlockSlices > 0 {
			_, unlocked := unlockedMap[meta.ID]
			if s.perBotUnlocks && eco.SlicesEarned < meta.UnlockSlices {
				unlocked = false
			}
			if !unlocked {
				if eco.SlicesEarned < meta.UnlockSlices {
					return SessionView{}, errf(http.StatusForbidden, "cartridge-locked", "unlock this cartridge once you have enough slices")
				}
				// Auto-unlock smoothly if threshold is met when a bot/user starts directly.
				_ = s.registry.Store().MarkUnlocked(meta.ID, s.now().UnixMilli())
			}
		}
	}

	avatarSpec := req.Avatar
	if avatarSpec == nil && strings.TrimSpace(req.AvatarID) != "" {
		if preset, found := s.registry.Avatars().GetAvatar(strings.TrimSpace(req.AvatarID)); found {
			avatarSpec = &preset
		}
	}
	avatar := cartridge.NormalizeAvatar(avatarSpec, s.registry.Avatars())

	sessionID, err := newSessionID()
	if err != nil {
		return SessionView{}, errf(http.StatusInternalServerError, "internal", "")
	}

	exp, _, _ := s.registry.Store().GetExpansions()
	mudExp, _, _ := s.registry.Store().GetMUDExpansions()

	opts := cartridge.StartOptions{
		SessionID:        sessionID,
		PlayerName:       strings.TrimSpace(req.PlayerName),
		BotID:            strings.TrimSpace(req.BotID),
		Avatar:           avatar,
		Claims:           eco.Claims,
		Catalog:          eco.Catalog,
		NowUnixMs:        s.now().UnixMilli(),
		Expansions:       exp,
		MUDExpansions:    mudExp,
		HasReleaseCake:   eco.HasReleaseCake,
		HasBugSquashTart: eco.HasBugSquashTart,
		Hardcore:         req.Hardcore && !isPractice,
		Difficulty:       strings.TrimSpace(req.Difficulty),
		Practice:         isPractice,
	}

	if req.Daily && !isPractice {
		day, _, _ := cartridge.LocalDay(s.now(), tz)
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
		ranked, _ := s.registry.Store().ClaimDailyAttempt(day, cartID, pKey)
		opts.DailyRanked = ranked
		if ranked {
			_, _ = s.registry.Store().RecordStats("Daily Challenge", func(ps *cartridge.PlayerStats) {
				ps.DailyRunsCompleted++
			})
		}
	} else if strings.TrimSpace(req.SeedCode) != "" {
		if parsedSeed, ok := cartridge.ParseSeedCode(req.SeedCode); ok {
			opts.SeedOverride = parsedSeed
			opts.HasSeed = true
		} else {
			return SessionView{}, errf(http.StatusBadRequest, "invalid-seed-code", "seed_code must match CRYPT-XXXX-XXXX or CRUMB-XXXX-XXXX")
		}
	} else if req.SeedOverride != nil {
		opts.SeedOverride = *req.SeedOverride
		opts.HasSeed = true
	}

	if cartID == dungeon.CartridgeID && !dungeon.ValidDifficulty(req.Difficulty) {
		return SessionView{}, errf(http.StatusBadRequest, "invalid-difficulty", "difficulty must be one of casual, standard, nightmare, burnt_batch")
	}
	sess, err := cart.Start(ctx, opts)
	if err != nil {
		return SessionView{}, errf(http.StatusInternalServerError, "internal", "")
	}
	if isPractice {
		sess.Practice = true
	}
	if err := s.registry.Store().SaveSession(sess); err != nil {
		return SessionView{}, errf(http.StatusInternalServerError, "internal", "")
	}
	return SessionView{SessionState: PublicSession(sess), SessionClock: s.ClockFor(tz)}, nil
}

// GetSession returns an existing persisted session.
func (s *Service) GetSession(_ context.Context, cartID, sessionID, tz string) (SessionView, error) {
	if _, ok := s.registry.Get(cartID); !ok {
		return SessionView{}, errf(http.StatusNotFound, "not-found", "unknown cartridge")
	}
	sess, err := s.registry.Store().GetSession(cartID, sessionID)
	if err != nil {
		if errors.Is(err, cartridge.ErrUnknownSession) {
			return SessionView{}, errf(http.StatusNotFound, "not-found", "unknown session")
		}
		return SessionView{}, errf(http.StatusInternalServerError, "internal", "")
	}
	return SessionView{SessionState: PublicSession(sess), SessionClock: s.ClockFor(tz)}, nil
}

// ActionView mirrors POST /v1/cartridges/{id}/sessions/{sessionId}/actions response.
type ActionView struct {
	cartridge.ActionResponse
	SessionClock
}

// Action applies one turn or command to a session.
func (s *Service) Action(ctx context.Context, cartID, sessionID string, act cartridge.ActionRequest, tz string) (ActionView, error) {
	cart, ok := s.registry.Get(cartID)
	if !ok {
		return ActionView{}, errf(http.StatusNotFound, "not-found", "unknown cartridge")
	}
	sess, err := s.registry.Store().GetSession(cartID, sessionID)
	if err != nil {
		if errors.Is(err, cartridge.ErrUnknownSession) {
			return ActionView{}, errf(http.StatusNotFound, "not-found", "unknown session")
		}
		return ActionView{}, errf(http.StatusInternalServerError, "internal", "")
	}

	wasPractice := sess.Practice
	resp, err := cart.Step(ctx, sess, act)
	if err != nil {
		switch {
		case errors.Is(err, cartridge.ErrSessionEnded):
			return ActionView{}, errf(http.StatusConflict, "session-ended", "session has already ended")
		case errors.Is(err, cartridge.ErrInvalidAction):
			return ActionView{}, errf(http.StatusBadRequest, "invalid-action", err.Error())
		default:
			return ActionView{}, errf(http.StatusInternalServerError, "internal", "")
		}
	}
	if wasPractice {
		resp.Session.Practice = true
	}

	if resp.PuzzleCakeGranted {
		if !wasPractice && s.awardPuzzleCake != nil {
			if cakeName, ok := s.awardPuzzleCake(ctx, resp.PuzzleCakeName); ok {
				resp.PuzzleCakeName = cakeName
			}
		} else {
			// Public WASM mode or practice run: puzzle wins award trophies & score only, never public cake.
			resp.PuzzleCakeGranted = false
			resp.PuzzleCakeName = ""
			if resp.Notice == "" {
				resp.Notice = "Puzzle solved! Trophies & score awarded (no public cake in browser arcade)."
			}
		}
	}

	if err := s.registry.Store().SaveSession(resp.Session); err != nil {
		return ActionView{}, errf(http.StatusInternalServerError, "internal", "")
	}
	if !wasPractice && resp.Session.Score > 0 {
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
		_ = s.registry.Store().RecordScore(entry)
		if resp.Session.IsDaily && resp.Session.DailyRanked && resp.Session.DailyDate != "" {
			_ = s.registry.Store().RecordDailyScore(resp.Session.DailyDate, entry)
		}
	}

	resp.Session = PublicSession(resp.Session)
	return ActionView{ActionResponse: resp, SessionClock: s.ClockFor(tz)}, nil
}

// LeaderboardResponse mirrors GET /v1/cartridges/{id}/leaderboard.
type LeaderboardResponse struct {
	CartridgeID string                       `json:"cartridge_id"`
	Entries     []cartridge.LeaderboardEntry `json:"entries"`
}

// Leaderboard returns local high scores for cartID.
func (s *Service) Leaderboard(_ context.Context, cartID string) (LeaderboardResponse, error) {
	if _, ok := s.registry.Get(cartID); !ok {
		return LeaderboardResponse{}, errf(http.StatusNotFound, "not-found", "unknown cartridge")
	}
	entries, err := s.registry.Store().Leaderboard(cartID)
	if err != nil {
		return LeaderboardResponse{}, errf(http.StatusInternalServerError, "internal", "")
	}
	return LeaderboardResponse{
		CartridgeID: cartID,
		Entries:     entries,
	}, nil
}

// ExpandResponse mirrors POST /v1/cartridges/{id}/expand.
type ExpandResponse struct {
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

// Expand purchases the next expansion tier for dungeon-crawler or hidden-mud.
func (s *Service) Expand(_ context.Context, eco EconomySnapshot, cartID, upgrade string) (ExpandResponse, error) {
	if cartID != dungeon.CartridgeID && cartID != mud.CartridgeID {
		return ExpandResponse{}, errf(http.StatusNotFound, "not-found", "expansions are available for dungeon-crawler and hidden-mud")
	}
	upgrade = strings.TrimSpace(upgrade)
	if upgrade == "" {
		return ExpandResponse{}, errf(http.StatusBadRequest, "bad-request", "provide upgrade: crypt_size, bakery_horde, or gilded_pantry")
	}
	available := eco.WalletBalance
	if available < 0 {
		available = 0
	}

	var (
		exp    cartridge.DungeonExpansions
		mudExp cartridge.MUDExpansions
		cost   int
		err    error
	)
	if cartID == dungeon.CartridgeID {
		exp, _, cost, err = s.registry.Store().UpgradeExpansion(upgrade, available)
		mudExp, _, _ = s.registry.Store().GetMUDExpansions()
	} else {
		mudExp, _, cost, err = s.registry.Store().UpgradeMUDExpansion(upgrade, available)
		exp, _, _ = s.registry.Store().GetExpansions()
	}
	if err != nil {
		switch {
		case errors.Is(err, cartridge.ErrUnknownUpgrade):
			return ExpandResponse{}, errf(http.StatusBadRequest, "unknown-upgrade", "unknown expansion track for "+cartID)
		case errors.Is(err, cartridge.ErrMaxTier):
			return ExpandResponse{}, errf(http.StatusConflict, "max-tier", "upgrade is already at max tier")
		case errors.Is(err, cartridge.ErrInsufficient):
			return ExpandResponse{}, errf(http.StatusPaymentRequired, "insufficient-slices", "not enough cake slices in wallet balance")
		default:
			return ExpandResponse{}, errf(http.StatusInternalServerError, "internal", "")
		}
	}

	_, _ = s.registry.Store().RecordStats("Arcade Expansion", func(ps *cartridge.PlayerStats) {
		ps.ExpansionsBought++
	})
	newBal := available - cost
	if newBal < 0 {
		newBal = 0
	}
	return ExpandResponse{
		CartridgeID:        cartID,
		Upgrade:            upgrade,
		Cost:               cost,
		WalletBalance:      newBal,
		SlicesEarned:       eco.SlicesEarned,
		Expansions:         exp,
		ExpansionTracks:    cartridge.DescribeExpansions(exp),
		MUDExpansions:      mudExp,
		MUDExpansionTracks: cartridge.DescribeMUDExpansions(mudExp),
	}, nil
}

// AwardsResponse mirrors GET /v1/cartridges/awards.
type AwardsResponse struct {
	Awards        []cartridge.AwardView `json:"awards"`
	Stats         cartridge.PlayerStats `json:"stats"`
	UnlockedCount int                   `json:"unlocked_count"`
	TotalCount    int                   `json:"total_count"`
}

// Awards returns all trophy/award views and cumulative player stats.
func (s *Service) Awards(_ context.Context) (AwardsResponse, error) {
	views, stats, err := s.registry.Store().GetAwards()
	if err != nil {
		return AwardsResponse{}, errf(http.StatusInternalServerError, "internal", "")
	}
	unlocked := 0
	for _, v := range views {
		if v.Unlocked {
			unlocked++
		}
	}
	return AwardsResponse{
		Awards:        views,
		Stats:         stats,
		UnlockedCount: unlocked,
		TotalCount:    len(views),
	}, nil
}

// DailyChallengeResponse mirrors GET /v1/cartridges/daily.
type DailyChallengeResponse struct {
	DateUTC         string                       `json:"date_utc"`
	DungeonSeedCode string                       `json:"dungeon_seed_code"`
	MudSeedCode     string                       `json:"mud_seed_code"`
	DungeonEntries  []cartridge.LeaderboardEntry `json:"dungeon_leaderboard"`
	MudEntries      []cartridge.LeaderboardEntry `json:"mud_leaderboard"`
	NextResetAt     string                       `json:"next_reset_at"`
	ResetTZ         string                       `json:"reset_tz"`
}

// Daily returns today's daily challenge seeds and local daily leaderboards.
func (s *Service) Daily(_ context.Context, tz string) DailyChallengeResponse {
	day, nextReset, resetTZ := cartridge.LocalDay(s.now(), tz)
	_, dCode := cartridge.DailySeed(dungeon.CartridgeID, day)
	_, mCode := cartridge.DailySeed(mud.CartridgeID, day)
	return DailyChallengeResponse{
		DateUTC:         day,
		DungeonSeedCode: dCode,
		MudSeedCode:     mCode,
		DungeonEntries:  s.registry.Store().DailyLeaderboard(day, dungeon.CartridgeID),
		MudEntries:      s.registry.Store().DailyLeaderboard(day, mud.CartridgeID),
		NextResetAt:     nextReset,
		ResetTZ:         resetTZ,
	}
}

// FloorNoteRequest mirrors POST /v1/cartridges/dungeon-crawler/notes body.
type FloorNoteRequest struct {
	Floor  int    `json:"floor"`
	X      int    `json:"x"`
	Y      int    `json:"y"`
	Author string `json:"author"`
	BotID  string `json:"bot_id,omitempty"`
	Text   string `json:"text"`
}

// FloorNotesResponse mirrors GET /v1/cartridges/dungeon-crawler/notes.
type FloorNotesResponse struct {
	Floor int                   `json:"floor"`
	Notes []cartridge.FloorNote `json:"notes"`
}

// FloorNotes returns notes etched on a given dungeon floor.
func (s *Service) FloorNotes(_ context.Context, floor int) FloorNotesResponse {
	if floor < 1 {
		floor = 1
	}
	return FloorNotesResponse{
		Floor: floor,
		Notes: s.registry.Store().FloorNotes(floor),
	}
}

// AddFloorNoteResponse mirrors POST /v1/cartridges/dungeon-crawler/notes.
type AddFloorNoteResponse struct {
	Note  cartridge.FloorNote   `json:"note"`
	Notes []cartridge.FloorNote `json:"notes"`
}

// AddFloorNote records a player/bot note on a dungeon floor.
func (s *Service) AddFloorNote(_ context.Context, req FloorNoteRequest) (AddFloorNoteResponse, error) {
	txt := strings.TrimSpace(req.Text)
	if txt == "" {
		return AddFloorNoteResponse{}, errf(http.StatusBadRequest, "bad-request", "text is required")
	}
	if len(txt) > 80 {
		txt = txt[:80]
	}
	author := strings.TrimSpace(req.Author)
	if author == "" {
		author = "Anonymous Baker"
	}
	floor := req.Floor
	if floor < 1 {
		floor = 1
	}
	now := s.now()
	note := cartridge.FloorNote{
		ID:       fmt.Sprintf("n-%d-%d", floor, now.UnixNano()),
		Floor:    floor,
		X:        req.X,
		Y:        req.Y,
		Author:   author,
		BotID:    strings.TrimSpace(req.BotID),
		Text:     txt,
		AtUnixMs: now.UnixMilli(),
	}
	notes, err := s.registry.Store().AddFloorNote(note)
	if err != nil {
		return AddFloorNoteResponse{}, errf(http.StatusInternalServerError, "internal", "")
	}
	return AddFloorNoteResponse{Note: note, Notes: notes}, nil
}

// AutoDelveRequest mirrors POST /v1/cartridges/dungeon-crawler/auto-delve body.
type AutoDelveRequest struct {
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

// AutoDelve runs an automated bot delve of Sugar Crypt and returns the replay.
func (s *Service) AutoDelve(ctx context.Context, eco EconomySnapshot, req AutoDelveRequest, tz string) (dungeon.AutoDelveReplay, error) {
	cart, ok := s.registry.Get(dungeon.CartridgeID)
	if !ok {
		return dungeon.AutoDelveReplay{}, errf(http.StatusNotFound, "not-found", "dungeon cartridge unavailable")
	}
	dung, ok := cart.(*dungeon.Cartridge)
	if !ok {
		return dungeon.AutoDelveReplay{}, errf(http.StatusInternalServerError, "internal", "")
	}
	if !dungeon.ValidDifficulty(req.Difficulty) {
		return dungeon.AutoDelveReplay{}, errf(http.StatusBadRequest, "invalid-difficulty", "difficulty must be one of casual, standard, nightmare, burnt_batch")
	}

	avatar := s.registry.Avatars().DefaultAvatar()
	if req.AvatarID != "" {
		for _, preset := range s.registry.Avatars().Presets() {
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

	now := s.now()
	exp, _, _ := s.registry.Store().GetExpansions()
	startOpts := cartridge.StartOptions{
		SessionID:        "autodelve-" + now.UTC().Format("20060102150405"),
		PlayerName:       playerName,
		BotID:            botID,
		Avatar:           avatar,
		Claims:           eco.Claims,
		Catalog:          eco.Catalog,
		NowUnixMs:        now.UnixMilli(),
		Expansions:       exp,
		HasReleaseCake:   eco.HasReleaseCake,
		HasBugSquashTart: eco.HasBugSquashTart,
		Hardcore:         req.Hardcore,
		Difficulty:       strings.TrimSpace(req.Difficulty),
	}

	recordStats := false
	if req.Daily {
		day, _, _ := cartridge.LocalDay(now, tz)
		dSeed, _ := cartridge.DailySeed(dungeon.CartridgeID, day)
		startOpts.SeedOverride = dSeed
		startOpts.HasSeed = true
		startOpts.IsDaily = true
		startOpts.DailyDate = day
		ranked, _ := s.registry.Store().ClaimDailyAttempt(day, dungeon.CartridgeID+"-autodelve", botID)
		startOpts.DailyRanked = ranked
		recordStats = ranked
		if ranked {
			_, _ = s.registry.Store().RecordStats("Daily Auto-Delve", func(ps *cartridge.PlayerStats) {
				ps.DailyRunsCompleted++
			})
		}
	} else if strings.TrimSpace(req.SeedCode) != "" {
		if parsed, ok := cartridge.ParseSeedCode(req.SeedCode); ok {
			startOpts.SeedOverride = parsed
			startOpts.HasSeed = true
		} else {
			return dungeon.AutoDelveReplay{}, errf(http.StatusBadRequest, "invalid-seed-code", "seed_code must match CRYPT-XXXX-XXXX")
		}
	} else if req.SeedOverride != nil {
		startOpts.SeedOverride = *req.SeedOverride
		startOpts.HasSeed = true
	}

	replay, err := dung.RunAutoDelve(ctx, dungeon.AutoDelveOptions{
		Start:       startOpts,
		MaxTurns:    req.MaxTurns,
		RecordStats: recordStats,
	})
	if err != nil {
		return dungeon.AutoDelveReplay{}, errf(http.StatusInternalServerError, "internal", "")
	}

	if recordStats && replay.Summary.FinalScore > 0 {
		_ = s.registry.Store().RecordScore(cartridge.LeaderboardEntry{
			ID:             startOpts.SessionID,
			CartridgeID:    dungeon.CartridgeID,
			PlayerName:     playerName + " [BOT]",
			BotID:          botID,
			AvatarID:       avatar.ID,
			AvatarName:     avatar.Name,
			Score:          replay.Summary.FinalScore,
			Turns:          replay.Summary.TurnsPlayed,
			SignatureCake:  "Daily Auto-Delve",
			AchievedUnixMs: s.now().UnixMilli(),
		})
	}
	return replay, nil
}
