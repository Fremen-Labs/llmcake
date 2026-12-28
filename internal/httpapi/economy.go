package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"sort"

	"llmcake/internal/gear"
	"llmcake/internal/ledger"
)

type balanceJSON struct {
	Slices         int    `json:"slices"`
	Spent          int    `json:"spent"`
	Balance        int    `json:"balance"`
	SlicesPerCake  int    `json:"slices_per_cake"`
	FullCakes      int    `json:"full_cakes"`
	CakeProgress   int    `json:"cake_progress"`
	BakerRank      int    `json:"baker_rank"`
	BakerRankTitle string `json:"baker_rank_title"`
	NextRankSlices int    `json:"next_rank_slices"`
	StreakDays     int    `json:"streak_days"`
	BestStreakDays int    `json:"best_streak_days"`
}

type gearListJSON struct {
	Items      []gear.Item  `json:"items"`
	WishlistID string       `json:"wishlist_id"`
	Treats     []gear.Treat `json:"treats"`
}

type wishlistJSON struct {
	WishlistID string `json:"wishlist_id"`
}

func (s *Server) balance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	b, err := s.computeBalance(r)
	if err != nil {
		s.claimErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, b, "")
}

func (s *Server) computeBalance(r *http.Request) (balanceJSON, error) {
	list, err := s.backend.List(r.Context())
	if err != nil {
		return balanceJSON{}, err
	}
	st, err := gear.Load(s.backend.Home())
	if err != nil {
		return balanceJSON{}, err
	}
	cartSpent, err := s.cartridges.Store().ExpansionSpent()
	if err != nil {
		return balanceJSON{}, err
	}
	return buildBalance(list.Records, st.Spent+cartSpent, time.Now()), nil
}

func (s *Server) gear(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	st, err := gear.Load(s.backend.Home())
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	s.writeJSON(w, http.StatusOK, gearListJSON{
		Items:      gear.Decorate(st),
		WishlistID: st.WishlistID,
		Treats:     gear.DecorateTreats(st, time.Now()),
	}, "")
}

func (s *Server) gearBuy(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	if !s.checkWriteCSRF(w, r) {
		return
	}
	select {
	case s.sem <- struct{}{}:
		defer func() { <-s.sem }()
	default:
		s.writeErr(w, http.StatusTooManyRequests, "busy", "")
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
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	var req struct {
		ItemID string `json:"item_id"`
		ID     string `json:"id"`
	}
	if err := dec.Decode(&req); err != nil || dec.More() {
		s.writeErr(w, http.StatusBadRequest, "bad-request", "")
		return
	}
	id := req.ItemID
	if id == "" {
		id = req.ID
	}
	if id == "" {
		s.writeErr(w, http.StatusBadRequest, "bad-request", "")
		return
	}
	s.applyGearAction(w, r, id, true)
}

func (s *Server) gearByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	if !s.checkWriteCSRF(w, r) {
		return
	}
	select {
	case s.sem <- struct{}{}:
		defer func() { <-s.sem }()
	default:
		s.writeErr(w, http.StatusTooManyRequests, "busy", "")
		return
	}
	id := r.PathValue("id")
	if _, err := gear.Lookup(id); err != nil {
		s.writeErr(w, http.StatusNotFound, "not-found", "")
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
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	var req struct {
		Equip *bool `json:"equip"`
	}
	if err := dec.Decode(&req); err != nil || dec.More() || req.Equip == nil {
		s.writeErr(w, http.StatusBadRequest, "bad-request", "")
		return
	}
	s.applyGearAction(w, r, id, *req.Equip)
}

func (s *Server) applyGearAction(w http.ResponseWriter, r *http.Request, id string, equip bool) {
	if _, err := gear.Lookup(id); err != nil {
		s.writeErr(w, http.StatusNotFound, "not-found", "")
		return
	}
	st, err := gear.ApplyWithWalletCounter(r.Context(), s.backend.Home(), id, equip, func() (int, error) {
		list, err := s.backend.List(r.Context())
		if err != nil {
			return 0, err
		}
		return len(list.Records), nil
	}, s.cartridges.Store().ExpansionSpent)
	if err != nil {
		if errors.Is(err, gear.ErrUnknown) {
			s.writeErr(w, http.StatusNotFound, "not-found", "")
			return
		}
		var rl *gear.RankLockedError
		if errors.As(err, &rl) {
			s.writeErr(w, http.StatusConflict, "rank-locked", rl.Error())
			return
		}
		if errors.Is(err, gear.ErrInsufficient) {
			s.writeErr(w, http.StatusUnprocessableEntity, "insufficient", "")
			return
		}
		if errors.Is(err, gear.ErrInvalid) {
			s.writeErr(w, http.StatusUnprocessableEntity, "invalid", "")
			return
		}
		if errors.Is(err, gear.ErrBusy) {
			s.writeErr(w, http.StatusServiceUnavailable, "busy", "")
			return
		}
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	items := gear.Decorate(st)
	var one gear.Item
	for _, it := range items {
		if it.ID == id {
			one = it
			break
		}
	}
	s.broker.publish(liveEvent{Kind: "gear"})
	s.writeJSON(w, http.StatusCreated, one, "")
}

func (s *Server) gearWishlist(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	if !s.checkWriteCSRF(w, r) {
		return
	}
	select {
	case s.sem <- struct{}{}:
		defer func() { <-s.sem }()
	default:
		s.writeErr(w, http.StatusTooManyRequests, "busy", "")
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
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	var req struct {
		ItemID *string `json:"item_id"`
	}
	if err := dec.Decode(&req); err != nil || dec.More() || req.ItemID == nil {
		s.writeErr(w, http.StatusBadRequest, "bad-request", "")
		return
	}
	st, err := gear.SetWishlist(r.Context(), s.backend.Home(), *req.ItemID)
	if err != nil {
		if errors.Is(err, gear.ErrUnknown) {
			s.writeErr(w, http.StatusNotFound, "not-found", "")
			return
		}
		if errors.Is(err, gear.ErrBusy) {
			s.writeErr(w, http.StatusServiceUnavailable, "busy", "")
			return
		}
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	s.broker.publish(liveEvent{Kind: "gear"})
	s.writeJSON(w, http.StatusOK, wishlistJSON{WishlistID: st.WishlistID}, "")
}

func (s *Server) feed(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	s.listClaims(w, r)
}

func (s *Server) gearTreat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	if !s.checkWriteCSRF(w, r) {
		return
	}
	select {
	case s.sem <- struct{}{}:
		defer func() { <-s.sem }()
	default:
		s.writeErr(w, http.StatusTooManyRequests, "busy", "")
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
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	var req struct {
		TreatID string `json:"treat_id"`
	}
	if err := dec.Decode(&req); err != nil || dec.More() || req.TreatID == "" {
		s.writeErr(w, http.StatusBadRequest, "bad-request", "")
		return
	}
	_, tr, err := gear.ApplyTreatWithWalletCounter(r.Context(), s.backend.Home(), req.TreatID, time.Now(), func() (int, error) {
		list, lerr := s.backend.List(r.Context())
		if lerr != nil {
			return 0, lerr
		}
		return len(list.Records), nil
	}, s.cartridges.Store().ExpansionSpent)
	if err != nil {
		if errors.Is(err, gear.ErrUnknown) {
			s.writeErr(w, http.StatusNotFound, "not-found", "")
			return
		}
		if errors.Is(err, gear.ErrInsufficient) {
			s.writeErr(w, http.StatusPaymentRequired, "insufficient-slices", "")
			return
		}
		if errors.Is(err, gear.ErrBusy) {
			s.writeErr(w, http.StatusServiceUnavailable, "busy", "")
			return
		}
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	s.broker.publish(liveEvent{Kind: "treat"})
	s.writeJSON(w, http.StatusCreated, tr, "")
}

func buildBalance(records []ledger.Record, spent int, now time.Time) balanceJSON {
	slices := len(records)
	bal := slices - spent
	if bal < 0 {
		bal = 0
	}
	rank, title, nextRank := gear.BakerRankFor(slices)
	streak, best := computeStreaks(records, now)
	return balanceJSON{
		Slices:         slices,
		Spent:          spent,
		Balance:        bal,
		SlicesPerCake:  gear.SlicesPerCake,
		FullCakes:      slices / gear.SlicesPerCake,
		CakeProgress:   slices % gear.SlicesPerCake,
		BakerRank:      rank,
		BakerRankTitle: title,
		NextRankSlices: nextRank,
		StreakDays:     streak,
		BestStreakDays: best,
	}
}

func dayIndex(t time.Time, loc *time.Location) int64 {
	y, m, d := t.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix() / 86400
}

// computeStreaks calculates the current forgiving daily streak (ending today or
// yesterday) and the all-time best streak purely from ledger claim timestamps.
func computeStreaks(records []ledger.Record, now time.Time) (current, best int) {
	if len(records) == 0 {
		return 0, 0
	}
	loc := now.Location()
	seen := make(map[int64]struct{}, len(records))
	days := make([]int64, 0, len(records))
	for _, rec := range records {
		if rec.CreatedUnixMs <= 0 {
			continue
		}
		d := dayIndex(time.UnixMilli(rec.CreatedUnixMs), loc)
		if _, ok := seen[d]; !ok {
			seen[d] = struct{}{}
			days = append(days, d)
		}
	}
	if len(days) == 0 {
		return 0, 0
	}
	sort.Slice(days, func(i, j int) bool { return days[i] < days[j] })

	run := 1
	best = 1
	for i := 1; i < len(days); i++ {
		if days[i] == days[i-1]+1 {
			run++
		} else {
			run = 1
		}
		if run > best {
			best = run
		}
	}

	today := dayIndex(now, loc)
	last := days[len(days)-1]
	if last < today-1 {
		return 0, best
	}
	current = 1
	for i := len(days) - 2; i >= 0; i-- {
		if days[i] == days[i+1]-1 {
			current++
		} else {
			break
		}
	}
	return current, best
}
