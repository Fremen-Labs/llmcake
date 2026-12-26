package httpapi

import (
	"net/http"
	"strings"

	"llmcake/data"
)

type gearManifestJSON struct {
	Version int               `json:"version"`
	Items   []data.GearPublic `json:"items"`
}

func (s *Server) gearManifest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	items, err := data.GearCatalog()
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	if items == nil {
		items = []data.GearPublic{}
	}
	s.writeJSON(w, http.StatusOK, gearManifestJSON{Version: 1, Items: items}, "")
}

func (s *Server) gearPNG(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	slot := r.PathValue("slot")
	filename := r.PathValue("filename")
	if unsafeGearPath(slot) || unsafeGearPath(filename) || !data.OverlaySlotOK(slot) || !strings.HasSuffix(filename, ".png") {
		s.writeErr(w, http.StatusBadRequest, "bad-request", "")
		return
	}
	if !data.GearFileNameOK(filename) {
		s.writeErr(w, http.StatusBadRequest, "bad-request", "")
		return
	}
	body := data.GearPNG(slot, filename)
	if len(body) == 0 {
		s.writeErr(w, http.StatusNotFound, "not-found", "")
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Content-Security-Policy", "default-src 'none'")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(body) // #nosec G705 -- PNG bytes come from the embedded CC0 gear catalog
	}
}

func unsafeGearPath(v string) bool {
	if v == "" {
		return true
	}
	if strings.Contains(v, "..") || strings.ContainsAny(v, `/\`) {
		return true
	}
	return false
}
