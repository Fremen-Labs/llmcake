package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"llmcake/internal/gear"
)

type balanceJSON struct {
	Slices  int `json:"slices"`
	Spent   int `json:"spent"`
	Balance int `json:"balance"`
}

type gearListJSON struct {
	Items []gear.Item `json:"items"`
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
	slices := len(list.Records)
	bal := slices - st.Spent
	if bal < 0 {
		bal = 0
	}
	return balanceJSON{Slices: slices, Spent: st.Spent, Balance: bal}, nil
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
	s.writeJSON(w, http.StatusOK, gearListJSON{Items: gear.Decorate(st)}, "")
}

func (s *Server) gearByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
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
	bal, err := s.computeBalance(r)
	if err != nil {
		s.claimErr(w, err)
		return
	}
	st, err := gear.Apply(r.Context(), s.backend.Home(), id, *req.Equip, bal.Slices)
	if err != nil {
		if errors.Is(err, gear.ErrUnknown) {
			s.writeErr(w, http.StatusNotFound, "not-found", "")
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
	s.writeJSON(w, http.StatusCreated, one, "")
}

func (s *Server) feed(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	s.listClaims(w, r)
}
