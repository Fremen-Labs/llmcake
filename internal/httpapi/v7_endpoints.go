package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	cartridgesvc "llmcake/internal/cartridge/service"
)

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
	var req cartridgesvc.AutoDelveRequest
	if len(strings.TrimSpace(string(body))) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			s.writeErr(w, http.StatusBadRequest, "bad-request", "invalid JSON")
			return
		}
	}
	eco, err := s.cartridgeEconomy(r.Context())
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	replay, err := s.cartridgeSvc.AutoDelve(r.Context(), eco, req, requestTZ(r, req.TZ))
	if err != nil {
		s.writeCartridgeErr(w, err)
		return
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
