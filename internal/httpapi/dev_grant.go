package httpapi

import (
	"context"
	"net/http"
	"os"

	"llmcake/internal/engine"
)

type devGrantJSON struct {
	Slices   int `json:"slices"`
	Lifetime int `json:"lifetime"`
}

func devGrantEnabled() bool {
	return os.Getenv("LLMCAKE_DEV") == "1"
}

func (s *Server) devGrant(w http.ResponseWriter, r *http.Request) {
	if !devGrantEnabled() {
		s.missingV1(w, r)
		return
	}
	if r.Method != http.MethodPost {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	if !s.checkWriteCSRF(w, r) {
		return
	}
	granter, ok := s.backend.(interface {
		AwardDevGrant(ctx context.Context) (int, error)
	})
	if !ok {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	lifetime, err := granter.AwardDevGrant(r.Context())
	if err != nil {
		s.claimErr(w, err)
		return
	}
	s.broker.publish(liveEvent{Kind: "claim"})
	s.writeJSON(w, http.StatusCreated, devGrantJSON{Slices: engine.DevGrantSlices, Lifetime: lifetime}, "")
}
