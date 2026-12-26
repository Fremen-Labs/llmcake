package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"llmcake/internal/catalog"
	"llmcake/internal/clean"
	"llmcake/internal/svg"
)

func (s *Server) postCake(w http.ResponseWriter, r *http.Request) {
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
	if s.backend.Home() == "" {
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
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	var cake catalog.Cake
	if err := dec.Decode(&cake); err != nil || dec.More() {
		s.writeErr(w, http.StatusBadRequest, "bad-request", "")
		return
	}
	if err := catalog.Validate(&cake); err != nil {
		s.writeErr(w, http.StatusUnprocessableEntity, "invalid", "schema")
		return
	}
	if unkindCake(cake) {
		s.writeErr(w, http.StatusUnprocessableEntity, "invalid", clean.Reason)
		return
	}
	if cat := s.backend.Catalog(); cat != nil {
		if _, ok := cat.Get(cake.ID); ok {
			s.writeErr(w, http.StatusConflict, "exists", "")
			return
		}
	}
	if _, ok, err := catalog.FindCustom(s.backend.Home(), cake.ID); err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	} else if ok {
		s.writeErr(w, http.StatusConflict, "exists", "")
		return
	}
	picture, err := svg.Render(cake)
	if err != nil {
		s.writeErr(w, http.StatusUnprocessableEntity, "invalid", "schema")
		return
	}
	if err := catalog.SaveCustom(s.backend.Home(), cake); err != nil {
		if errors.Is(err, catalog.ErrExists) {
			s.writeErr(w, http.StatusConflict, "exists", "")
			return
		}
		if errors.Is(err, catalog.ErrLimit) {
			s.writeErr(w, http.StatusConflict, "limit-reached", "")
			return
		}
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	if err := catalog.WriteCustomSVG(s.backend.Home(), cake.ID, picture); err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	w.Header().Set("Location", "/v1/cakes/"+cake.ID)
	s.writeJSON(w, http.StatusCreated, cake, "")
}

func unkindCake(cake catalog.Cake) bool {
	for _, field := range []string{cake.ID, cake.Name, cake.Origin, cake.Description, cake.Source} {
		if clean.Bad(field) {
			return true
		}
	}
	return false
}

func (s *Server) cakeSVG(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	id := r.PathValue("id")
	cake, ok := s.lookupCake(id)
	if !ok {
		s.writeErr(w, http.StatusNotFound, "not-found", "")
		return
	}
	body, err := svg.Render(cake)
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Content-Security-Policy", "default-src 'none'")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(body) // #nosec G705 -- SVG is built from enums and validated hex colors, with no cake text
	}
}

func (s *Server) lookupCake(id string) (catalog.Cake, bool) {
	if !catalog.ValidID(id) {
		return catalog.Cake{}, false
	}
	if cat := s.backend.Catalog(); cat != nil {
		if cake, ok := cat.Get(id); ok {
			return cake, true
		}
	}
	cake, ok, err := catalog.FindCustom(s.backend.Home(), id)
	if err != nil || !ok {
		return catalog.Cake{}, false
	}
	return cake, true
}
