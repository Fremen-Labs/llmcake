package cartridge

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"sort"
	"sync"
	"time"

	"llmcake/internal/jsonx"
)

const (
	storeFileName      = "cartridges.json"
	storeTempFileName  = "cartridges.json.tmp"
	maxStoredSessions  = 40
	maxLeaderboardRows = 25
	maxRoomGraffiti    = 12
	maxRoomChat        = 20
	maxSharedPresence  = 24
)

// MUDGraffiti is a persistent note left on a room wall in the Hidden MUD.
type MUDGraffiti struct {
	Author   string `json:"author"`
	Text     string `json:"text"`
	AtUnixMs int64  `json:"at_unix_ms"`
}

// MUDChatLine is a shared say/emote message visible across players in the same room.
type MUDChatLine struct {
	Author   string `json:"author"`
	Kind     string `json:"kind"`
	Text     string `json:"text"`
	AtUnixMs int64  `json:"at_unix_ms"`
}

// MUDPresence tracks an active human or bot explorer in the shared MUD world.
type MUDPresence struct {
	SessionID  string `json:"session_id"`
	PlayerName string `json:"player_name"`
	AvatarName string `json:"avatar_name"`
	RoomID     string `json:"room_id"`
	SeenUnixMs int64  `json:"seen_unix_ms"`
}

// MUDSafehouse tracks a player-claimed & fortified building shared across all Crumb Zero explorers.
type MUDSafehouse struct {
	RoomID      string   `json:"room_id"`
	Owner       string   `json:"owner"`
	BotID       string   `json:"bot_id,omitempty"`
	DefenseHP   int      `json:"defense_hp"`
	MaxDefense  int      `json:"max_defense"`
	Structures  []string `json:"structures,omitempty"`
	ClaimedAtMs int64    `json:"claimed_at_unix_ms"`
}

// MUDWorldState holds shared persistent world data for THE BAKERY BELOW.
type MUDWorldState struct {
	Graffiti   map[string][]MUDGraffiti `json:"graffiti,omitempty"`
	Chat       map[string][]MUDChatLine `json:"chat,omitempty"`
	Presence   map[string]MUDPresence   `json:"presence,omitempty"`
	Safehouses map[string]MUDSafehouse  `json:"safehouses,omitempty"`
}

type storeDoc struct {
	V                int                           `json:"v"`
	Unlocked         map[string]int64              `json:"unlocked"`
	Sessions         map[string]SessionState       `json:"sessions"`
	Leaderboard      map[string][]LeaderboardEntry `json:"leaderboard"`
	MUDWorld         MUDWorldState                 `json:"mud_world"`
	Expansions       DungeonExpansions             `json:"expansions"`
	MUDExpansions    MUDExpansions                 `json:"mud_expansions"`
	ExpansionSpent   int                           `json:"expansion_spent"`
	Stats            PlayerStats                   `json:"stats"`
	UnlockedAwards   map[string]AwardRecord        `json:"unlocked_awards,omitempty"`
	SolvedPuzzles    map[string]int64              `json:"solved_puzzles,omitempty"`
	PuzzleCakeDay    string                        `json:"puzzle_cake_day,omitempty"`
	PuzzleCakesToday int                           `json:"puzzle_cakes_today,omitempty"`
	FloorNotes       map[int][]FloorNote           `json:"floor_notes,omitempty"`
	DailyAttempts    map[string]bool               `json:"daily_attempts,omitempty"`
	DailyLeaderboard map[string][]LeaderboardEntry `json:"daily_leaderboard,omitempty"`
}

// Store persists cartridge unlocks, sessions, leaderboards, and shared MUD state
// under <home>/cartridges.json with 0600 permissions.
type Store struct {
	home string
	mu   sync.Mutex
	mem  *storeDoc
}

// NewStore creates a cartridge store rooted at home.
// If home is empty, state is kept in memory only.
func NewStore(home string) *Store {
	return &Store{home: home}
}

func emptyDoc() storeDoc {
	return storeDoc{
		V:                1,
		Unlocked:         make(map[string]int64),
		Sessions:         make(map[string]SessionState),
		Leaderboard:      make(map[string][]LeaderboardEntry),
		UnlockedAwards:   make(map[string]AwardRecord),
		SolvedPuzzles:    make(map[string]int64),
		FloorNotes:       make(map[int][]FloorNote),
		DailyAttempts:    make(map[string]bool),
		DailyLeaderboard: make(map[string][]LeaderboardEntry),
		MUDWorld: MUDWorldState{
			Graffiti:   make(map[string][]MUDGraffiti),
			Chat:       make(map[string][]MUDChatLine),
			Presence:   make(map[string]MUDPresence),
			Safehouses: make(map[string]MUDSafehouse),
		},
	}
}

func (s *Store) loadLocked() (storeDoc, error) {
	if s.home == "" {
		if s.mem == nil {
			d := emptyDoc()
			s.mem = &d
		}
		return *s.mem, nil
	}
	doc := emptyDoc()
	root, err := os.OpenRoot(s.home)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return doc, nil
		}
		return doc, fmt.Errorf("cartridge store: open home: %w", err)
	}
	defer func() { _ = root.Close() }()

	f, err := root.Open(storeFileName)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return doc, nil
		}
		return doc, fmt.Errorf("cartridge store: open: %w", err)
	}
	defer func() { _ = f.Close() }()

	raw, err := io.ReadAll(io.LimitReader(f, 8<<20))
	if err != nil {
		return doc, fmt.Errorf("cartridge store: read: %w", err)
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return doc, nil
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return emptyDoc(), fmt.Errorf("cartridge store: decode: %w", err)
	}
	if doc.Unlocked == nil {
		doc.Unlocked = make(map[string]int64)
	}
	if doc.Sessions == nil {
		doc.Sessions = make(map[string]SessionState)
	}
	if doc.Leaderboard == nil {
		doc.Leaderboard = make(map[string][]LeaderboardEntry)
	}
	if doc.MUDWorld.Graffiti == nil {
		doc.MUDWorld.Graffiti = make(map[string][]MUDGraffiti)
	}
	if doc.MUDWorld.Chat == nil {
		doc.MUDWorld.Chat = make(map[string][]MUDChatLine)
	}
	if doc.MUDWorld.Presence == nil {
		doc.MUDWorld.Presence = make(map[string]MUDPresence)
	}
	if doc.MUDWorld.Safehouses == nil {
		doc.MUDWorld.Safehouses = make(map[string]MUDSafehouse)
	}
	if doc.UnlockedAwards == nil {
		doc.UnlockedAwards = make(map[string]AwardRecord)
	}
	return doc, nil
}

func (s *Store) saveLocked(doc storeDoc) error {
	if s.home == "" {
		cp := doc
		s.mem = &cp
		return nil
	}
	if err := os.MkdirAll(s.home, 0o700); err != nil {
		return fmt.Errorf("cartridge store: mkdir: %w", err)
	}
	root, err := os.OpenRoot(s.home)
	if err != nil {
		return fmt.Errorf("cartridge store: open home: %w", err)
	}
	defer func() { _ = root.Close() }()

	encoded, err := jsonx.Encode(doc)
	if err != nil {
		return fmt.Errorf("cartridge store: encode: %w", err)
	}
	f, err := root.OpenFile(storeTempFileName, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("cartridge store: create tmp: %w", err)
	}
	if _, err := f.Write(encoded); err != nil {
		_ = f.Close()
		return fmt.Errorf("cartridge store: write tmp: %w", err)
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return fmt.Errorf("cartridge store: sync tmp: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("cartridge store: close tmp: %w", err)
	}
	if err := root.Rename(storeTempFileName, storeFileName); err != nil {
		return fmt.Errorf("cartridge store: rename: %w", err)
	}
	return nil
}

// UnlockedMap returns a copy of unlocked cartridge IDs -> unlock unix ms.
func (s *Store) UnlockedMap() (map[string]int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadLocked()
	if err != nil {
		return nil, err
	}
	out := make(map[string]int64, len(doc.Unlocked))
	for k, v := range doc.Unlocked {
		out[k] = v
	}
	return out, nil
}

// MarkUnlocked records a cartridge as unlocked.
func (s *Store) MarkUnlocked(cartridgeID string, nowUnixMs int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadLocked()
	if err != nil {
		return err
	}
	if _, exists := doc.Unlocked[cartridgeID]; !exists {
		doc.Unlocked[cartridgeID] = nowUnixMs
	}
	return s.saveLocked(doc)
}

// SaveSession upserts a session and prunes old sessions beyond maxStoredSessions.
func (s *Store) SaveSession(sess SessionState) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadLocked()
	if err != nil {
		return err
	}
	doc.Sessions[sess.ID] = sess
	if len(doc.Sessions) > maxStoredSessions {
		type item struct {
			id string
			ts int64
		}
		items := make([]item, 0, len(doc.Sessions))
		for id, st := range doc.Sessions {
			items = append(items, item{id: id, ts: st.UpdatedUnixMs})
		}
		sort.Slice(items, func(i, j int) bool { return items[i].ts > items[j].ts })
		for i := maxStoredSessions; i < len(items); i++ {
			delete(doc.Sessions, items[i].id)
		}
	}
	return s.saveLocked(doc)
}

// GetSession retrieves a session by ID and verifies its cartridge ID matches.
func (s *Store) GetSession(cartridgeID, sessionID string) (SessionState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadLocked()
	if err != nil {
		return SessionState{}, err
	}
	sess, ok := doc.Sessions[sessionID]
	if !ok || sess.CartridgeID != cartridgeID {
		return SessionState{}, ErrUnknownSession
	}
	return sess, nil
}

// RecordScore inserts or updates a session's leaderboard entry (kept sorted descending).
func (s *Store) RecordScore(entry LeaderboardEntry) error {
	if entry.Score <= 0 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadLocked()
	if err != nil {
		return err
	}
	rows := doc.Leaderboard[entry.CartridgeID]
	updated := false
	for i := range rows {
		if rows[i].ID == entry.ID {
			if entry.Score >= rows[i].Score {
				rows[i] = entry
			}
			updated = true
			break
		}
	}
	if !updated {
		rows = append(rows, entry)
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Score != rows[j].Score {
			return rows[i].Score > rows[j].Score
		}
		return rows[i].AchievedUnixMs < rows[j].AchievedUnixMs
	})
	if len(rows) > maxLeaderboardRows {
		rows = rows[:maxLeaderboardRows]
	}
	doc.Leaderboard[entry.CartridgeID] = rows
	return s.saveLocked(doc)
}

// Leaderboard returns top entries for a cartridge.
func (s *Store) Leaderboard(cartridgeID string) ([]LeaderboardEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadLocked()
	if err != nil {
		return nil, err
	}
	rows := doc.Leaderboard[cartridgeID]
	out := make([]LeaderboardEntry, len(rows))
	copy(out, rows)
	return out, nil
}

// UpdateMUDWorld mutates the shared MUD world under lock and persists it.
func (s *Store) UpdateMUDWorld(fn func(w *MUDWorldState)) (MUDWorldState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadLocked()
	if err != nil {
		return MUDWorldState{}, err
	}
	fn(&doc.MUDWorld)
	for roomID, list := range doc.MUDWorld.Graffiti {
		if len(list) > maxRoomGraffiti {
			doc.MUDWorld.Graffiti[roomID] = list[len(list)-maxRoomGraffiti:]
		}
	}
	for roomID, list := range doc.MUDWorld.Chat {
		if len(list) > maxRoomChat {
			doc.MUDWorld.Chat[roomID] = list[len(list)-maxRoomChat:]
		}
	}
	if len(doc.MUDWorld.Presence) > maxSharedPresence {
		type pItem struct {
			id string
			ts int64
		}
		all := make([]pItem, 0, len(doc.MUDWorld.Presence))
		for id, p := range doc.MUDWorld.Presence {
			all = append(all, pItem{id: id, ts: p.SeenUnixMs})
		}
		sort.Slice(all, func(i, j int) bool { return all[i].ts > all[j].ts })
		for i := maxSharedPresence; i < len(all); i++ {
			delete(doc.MUDWorld.Presence, all[i].id)
		}
	}
	if err := s.saveLocked(doc); err != nil {
		return MUDWorldState{}, err
	}
	return doc.MUDWorld, nil
}

// ReadMUDWorld returns a snapshot of the shared MUD world state.
func (s *Store) ReadMUDWorld() (MUDWorldState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadLocked()
	if err != nil {
		return MUDWorldState{}, err
	}
	return doc.MUDWorld, nil
}

// GetExpansions returns the current dungeon expansion tiers and total slices spent on expansions.
func (s *Store) GetExpansions() (DungeonExpansions, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadLocked()
	if err != nil {
		return DungeonExpansions{}, 0, err
	}
	return doc.Expansions, doc.ExpansionSpent, nil
}

// ExpansionSpent returns total slices spent on cartridge expansions.
func (s *Store) ExpansionSpent() (int, error) {
	_, spent, err := s.GetExpansions()
	return spent, err
}

// UpgradeExpansion atomically purchases the next tier of a dungeon expansion track
// using availableBalance (wallet balance = lifetime slices - gear spent - expansion spent).
func (s *Store) UpgradeExpansion(track string, availableBalance int) (DungeonExpansions, int, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadLocked()
	if err != nil {
		return DungeonExpansions{}, 0, 0, err
	}

	var curTier *int
	switch track {
	case "crypt_size":
		curTier = &doc.Expansions.CryptSize
	case "bakery_horde":
		curTier = &doc.Expansions.BakeryHorde
	case "gilded_pantry":
		curTier = &doc.Expansions.GildedPantry
	case "arcane_vault":
		curTier = &doc.Expansions.ArcaneVault
	default:
		return doc.Expansions, doc.ExpansionSpent, 0, ErrUnknownUpgrade
	}

	cost, ok := ExpansionTierCost(*curTier)
	if !ok {
		return doc.Expansions, doc.ExpansionSpent, 0, ErrMaxTier
	}
	if availableBalance < cost {
		return doc.Expansions, doc.ExpansionSpent, cost, ErrInsufficient
	}

	*curTier++
	doc.ExpansionSpent += cost
	if err := s.saveLocked(doc); err != nil {
		return DungeonExpansions{}, 0, 0, err
	}
	return doc.Expansions, doc.ExpansionSpent, cost, nil
}

// GetMUDExpansions returns Crumb Zero expansion tiers and total slices spent on expansions.
func (s *Store) GetMUDExpansions() (MUDExpansions, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadLocked()
	if err != nil {
		return MUDExpansions{}, 0, err
	}
	return doc.MUDExpansions, doc.ExpansionSpent, nil
}

// UpgradeMUDExpansion atomically purchases the next tier of a Crumb Zero expansion track.
func (s *Store) UpgradeMUDExpansion(track string, availableBalance int) (MUDExpansions, int, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadLocked()
	if err != nil {
		return MUDExpansions{}, 0, 0, err
	}

	var curTier *int
	switch track {
	case "outer_districts":
		curTier = &doc.MUDExpansions.OuterDistricts
	case "fortress_blueprints":
		curTier = &doc.MUDExpansions.FortressBlueprints
	case "survivor_network":
		curTier = &doc.MUDExpansions.SurvivorNetwork
	case "underground_tunnels":
		curTier = &doc.MUDExpansions.UndergroundTunnels
	default:
		return doc.MUDExpansions, doc.ExpansionSpent, 0, ErrUnknownUpgrade
	}

	cost, ok := ExpansionTierCost(*curTier)
	if !ok {
		return doc.MUDExpansions, doc.ExpansionSpent, 0, ErrMaxTier
	}
	if availableBalance < cost {
		return doc.MUDExpansions, doc.ExpansionSpent, cost, ErrInsufficient
	}

	*curTier++
	doc.ExpansionSpent += cost
	if err := s.saveLocked(doc); err != nil {
		return MUDExpansions{}, 0, 0, err
	}
	return doc.MUDExpansions, doc.ExpansionSpent, cost, nil
}

// RecordStats mutates cumulative PlayerStats under lock, evaluates any newly unlocked
// awards, persists them, and returns the newly unlocked AwardViews.
func (s *Store) RecordStats(attributedCake string, fn func(st *PlayerStats)) ([]AwardView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadLocked()
	if err != nil {
		return nil, err
	}
	fn(&doc.Stats)
	newly := EvaluateAndUnlock(doc.Stats, doc.UnlockedAwards, attributedCake)
	if err := s.saveLocked(doc); err != nil {
		return nil, err
	}
	return newly, nil
}

// TryClaimPuzzleReward atomically marks puzzleID as solved and returns true if
// this is the first time this unique puzzle was solved AND the player is within
// the daily puzzle-cake cap (preventing infinite puzzle cake farming).
func (s *Store) TryClaimPuzzleReward(puzzleID string, maxPerDay int) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadLocked()
	if err != nil {
		return false, err
	}
	if doc.SolvedPuzzles == nil {
		doc.SolvedPuzzles = make(map[string]int64)
	}
	if _, already := doc.SolvedPuzzles[puzzleID]; already {
		return false, nil
	}
	now := time.Now()
	day := now.UTC().Format("2006-01-02")
	if doc.PuzzleCakeDay != day {
		doc.PuzzleCakeDay = day
		doc.PuzzleCakesToday = 0
	}
	doc.SolvedPuzzles[puzzleID] = now.UnixMilli()
	grant := maxPerDay <= 0 || doc.PuzzleCakesToday < maxPerDay
	if grant {
		doc.PuzzleCakesToday++
	}
	if err := s.saveLocked(doc); err != nil {
		return false, err
	}
	return grant, nil
}

// GetAwards returns the full Trophy Case view and cumulative stats.
func (s *Store) GetAwards() ([]AwardView, PlayerStats, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadLocked()
	if err != nil {
		return nil, PlayerStats{}, err
	}
	return BuildAwardViews(doc.Stats, doc.UnlockedAwards), doc.Stats, nil
}

// AddFloorNote persists a sanitized Dark Souls-style note on a Sugar Crypt floor (max 12/floor).
func (s *Store) AddFloorNote(note FloorNote) ([]FloorNote, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadLocked()
	if err != nil {
		return nil, err
	}
	if doc.FloorNotes == nil {
		doc.FloorNotes = make(map[int][]FloorNote)
	}
	if note.Floor < 1 {
		note.Floor = 1
	}
	list := append(doc.FloorNotes[note.Floor], note)
	if len(list) > 12 {
		list = list[len(list)-12:]
	}
	doc.FloorNotes[note.Floor] = list
	if err := s.saveLocked(doc); err != nil {
		return nil, err
	}
	out := make([]FloorNote, len(list))
	copy(out, list)
	return out, nil
}

// FloorNotes returns all persisted floor notes for a Sugar Crypt floor.
func (s *Store) FloorNotes(floor int) []FloorNote {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadLocked()
	if err != nil || doc.FloorNotes == nil {
		return nil
	}
	list := doc.FloorNotes[floor]
	out := make([]FloorNote, len(list))
	copy(out, list)
	return out
}

// ClaimDailyAttempt enforces 1 official ranked attempt per UTC day per player/bot.
// Returns true if this run is the official ranked attempt, false if practice-only.
func (s *Store) ClaimDailyAttempt(dayUTC, cartridgeID, playerKey string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadLocked()
	if err != nil {
		return false, err
	}
	if doc.DailyAttempts == nil {
		doc.DailyAttempts = make(map[string]bool)
	}
	key := dayUTC + ":" + cartridgeID + ":" + playerKey
	if doc.DailyAttempts[key] {
		return false, nil
	}
	doc.DailyAttempts[key] = true
	if err := s.saveLocked(doc); err != nil {
		return false, err
	}
	return true, nil
}

// RecordDailyScore updates the official Daily Challenge leaderboard for dayUTC + cartridgeID.
func (s *Store) RecordDailyScore(dayUTC string, entry LeaderboardEntry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadLocked()
	if err != nil {
		return err
	}
	if doc.DailyLeaderboard == nil {
		doc.DailyLeaderboard = make(map[string][]LeaderboardEntry)
	}
	key := dayUTC + ":" + entry.CartridgeID
	list := doc.DailyLeaderboard[key]
	replaced := false
	for i := range list {
		if list[i].ID == entry.ID {
			if entry.Score > list[i].Score {
				list[i] = entry
			}
			replaced = true
			break
		}
	}
	if !replaced {
		list = append(list, entry)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Score > list[j].Score })
	if len(list) > 20 {
		list = list[:20]
	}
	doc.DailyLeaderboard[key] = list
	return s.saveLocked(doc)
}

// DailyLeaderboard returns today's ranked Daily Challenge leaderboard for cartridgeID.
func (s *Store) DailyLeaderboard(dayUTC, cartridgeID string) []LeaderboardEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadLocked()
	if err != nil || doc.DailyLeaderboard == nil {
		return []LeaderboardEntry{}
	}
	list := doc.DailyLeaderboard[dayUTC+":"+cartridgeID]
	out := make([]LeaderboardEntry, len(list))
	copy(out, list)
	return out
}

// AllLeaderboardEntries returns a flat snapshot of all recorded cartridge leaderboard rows.
func (s *Store) AllLeaderboardEntries() []LeaderboardEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadLocked()
	if err != nil {
		return nil
	}
	var out []LeaderboardEntry
	for _, list := range doc.Leaderboard {
		out = append(out, list...)
	}
	return out
}

// ExportJSON serializes the current store state for browser persistence (WASM).
func (s *Store) ExportJSON() ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadLocked()
	if err != nil {
		return nil, err
	}
	b, err := jsonx.Encode(doc)
	if err != nil {
		return nil, err
	}
	return bytes.TrimRight(b, "\n"), nil
}

// ImportJSON hydrates the store from a JSON snapshot (WASM localStorage restore).
func (s *Store) ImportJSON(raw []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc := emptyDoc()
	if len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, &doc); err != nil {
			return err
		}
	}
	if doc.V == 0 {
		doc.V = 1
	}
	if doc.Unlocked == nil {
		doc.Unlocked = make(map[string]int64)
	}
	if doc.Sessions == nil {
		doc.Sessions = make(map[string]SessionState)
	}
	if doc.Leaderboard == nil {
		doc.Leaderboard = make(map[string][]LeaderboardEntry)
	}
	if doc.UnlockedAwards == nil {
		doc.UnlockedAwards = make(map[string]AwardRecord)
	}
	if doc.SolvedPuzzles == nil {
		doc.SolvedPuzzles = make(map[string]int64)
	}
	if doc.FloorNotes == nil {
		doc.FloorNotes = make(map[int][]FloorNote)
	}
	if doc.DailyAttempts == nil {
		doc.DailyAttempts = make(map[string]bool)
	}
	if doc.DailyLeaderboard == nil {
		doc.DailyLeaderboard = make(map[string][]LeaderboardEntry)
	}
	if doc.MUDWorld.Graffiti == nil {
		doc.MUDWorld.Graffiti = make(map[string][]MUDGraffiti)
	}
	if doc.MUDWorld.Chat == nil {
		doc.MUDWorld.Chat = make(map[string][]MUDChatLine)
	}
	if doc.MUDWorld.Presence == nil {
		doc.MUDWorld.Presence = make(map[string]MUDPresence)
	}
	if doc.MUDWorld.Safehouses == nil {
		doc.MUDWorld.Safehouses = make(map[string]MUDSafehouse)
	}
	return s.saveLocked(doc)
}
