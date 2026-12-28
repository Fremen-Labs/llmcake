package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"llmcake/internal/bowl"
	"llmcake/internal/engine"
	"llmcake/internal/gear"
)

type verifiedBakeBackend interface {
	AwardVerifiedBake(ctx context.Context, quality string, points int, golden bool) (engine.Result, error)
}

var _ verifiedBakeBackend = (*engine.Engine)(nil)

type bakeResultJSON struct {
	Claim        ClaimJSON   `json:"claim"`
	SliceQuality string      `json:"slice_quality"`
	Points       int         `json:"points"`
	GoldenCandle bool        `json:"golden_candle"`
	Balance      balanceJSON `json:"balance"`
	Bowl         bowl.State  `json:"bowl"`
}

func (s *Server) bowlGet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	st, err := bowl.Load(s.backend.Home())
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	s.writeJSON(w, http.StatusOK, st, "")
}

func (s *Server) bowlAddIngredient(w http.ResponseWriter, r *http.Request) {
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
		Tier      string `json:"tier"`
		Gate      string `json:"gate"`
		Verified  bool   `json:"verified"`
		Efficient bool   `json:"efficient"`
		Looped    bool   `json:"looped"`
		Note      string `json:"note"`
	}
	if err := dec.Decode(&req); err != nil || dec.More() {
		s.writeErr(w, http.StatusBadRequest, "bad-request", "")
		return
	}
	st, err := bowl.AddIngredient(r.Context(), s.backend.Home(), bowl.AddRequest{
		Tier:      req.Tier,
		Gate:      req.Gate,
		Verified:  req.Verified,
		Efficient: req.Efficient,
		Looped:    req.Looped,
		Note:      req.Note,
	}, time.Now())
	if err != nil {
		switch {
		case errors.Is(err, bowl.ErrRunawayLoop):
			s.writeErr(w, http.StatusUnprocessableEntity, "runaway-loop", "Runaway loop detected — reward cut off to keep agents lean.")
		case errors.Is(err, bowl.ErrUnverified):
			s.writeErr(w, http.StatusUnprocessableEntity, "unverified", "Verification gate must pass before adding ingredients.")
		case errors.Is(err, bowl.ErrInvalidTier), errors.Is(err, bowl.ErrInvalidGate):
			s.writeErr(w, http.StatusBadRequest, "bad-request", "")
		case errors.Is(err, bowl.ErrBusy):
			s.writeErr(w, http.StatusServiceUnavailable, "busy", "")
		default:
			s.writeErr(w, http.StatusInternalServerError, "internal", "")
		}
		return
	}
	s.broker.publish(liveEvent{Kind: "bowl"})
	s.writeJSON(w, http.StatusCreated, st, "")
}

func (s *Server) bowlBake(w http.ResponseWriter, r *http.Request) {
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
	baker, ok := s.backend.(verifiedBakeBackend)
	if !ok {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	var res engine.Result
	baked, after, err := bowl.Bake(r.Context(), s.backend.Home(), func(quality string, points int, golden bool) error {
		var aerr error
		res, aerr = baker.AwardVerifiedBake(r.Context(), quality, points, golden)
		return aerr
	})
	if err != nil {
		if errors.Is(err, bowl.ErrNotReady) {
			s.writeErr(w, http.StatusConflict, "bowl-not-ready", "Add at least 3 verified ingredient points before baking.")
			return
		}
		if errors.Is(err, bowl.ErrBusy) {
			s.writeErr(w, http.StatusServiceUnavailable, "busy", "")
			return
		}
		s.claimErr(w, err)
		return
	}
	list, err := s.backend.List(r.Context())
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	gst, err := gear.Load(s.backend.Home())
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	cartSpent, err := s.cartridges.Store().ExpansionSpent()
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	s.noteLedgerSeq(res.Seq)
	s.broker.publish(liveEvent{Kind: "bowl", CakeName: res.CakeName})
	s.writeJSON(w, http.StatusCreated, bakeResultJSON{
		Claim:        claimFromResult(res),
		SliceQuality: baked.SliceQuality,
		Points:       baked.Points,
		GoldenCandle: baked.GoldenCandle,
		Balance:      buildBalance(list.Records, gst.Spent+cartSpent, time.Now()),
		Bowl:         after,
	}, "")
}
