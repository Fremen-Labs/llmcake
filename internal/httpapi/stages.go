package httpapi

import (
	"net/http"
	"strings"

	"llmcake/data"
)

type stageManifestJSON struct {
	Version   int                         `json:"version"`
	Stages    []data.StagePublic          `json:"stages"`
	Furniture []data.FurniturePublic      `json:"furniture"`
	Layouts   map[string]data.StageLayout `json:"layouts,omitempty"`
}

func (s *Server) stageManifest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	stages, err := data.StageCatalog()
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	if stages == nil {
		stages = []data.StagePublic{}
	}
	furniture, err := data.FurnitureCatalog()
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	if furniture == nil {
		furniture = []data.FurniturePublic{}
	}
	layouts, err := data.StageLayouts()
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	s.writeJSON(w, http.StatusOK, stageManifestJSON{Version: 1, Stages: stages, Furniture: furniture, Layouts: layouts}, "")
}

func (s *Server) furniturePNG(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	id := strings.TrimSuffix(r.PathValue("id"), ".png")
	if unsafeGearPath(id) || !data.FurnitureOK(id) {
		s.writeErr(w, http.StatusBadRequest, "bad-request", "")
		return
	}
	body := data.FurniturePNG(id)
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
		_, _ = w.Write(body) // #nosec G705 -- PNG bytes come from the embedded furniture sprites
	}
}

func (s *Server) stagePNG(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	id := strings.TrimSuffix(r.PathValue("id"), ".png")
	if unsafeGearPath(id) || !data.StageOK(id) {
		s.writeErr(w, http.StatusBadRequest, "bad-request", "")
		return
	}
	body := data.StagePNG(id)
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
		_, _ = w.Write(body) // #nosec G705 -- PNG bytes come from the embedded stage plates
	}
}
