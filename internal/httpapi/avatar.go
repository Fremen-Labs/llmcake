package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"llmcake/data"
	"llmcake/internal/gear"
	"llmcake/internal/svg"
)

// Overridable so tests can force the missing-portrait SVG fallback.
var avatarPortrait = data.AvatarPortrait
var avatarSpriteBytes = data.AvatarSprite

func (s *Server) gearCatalog(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	s.writeJSON(w, http.StatusOK, gear.CatalogMeta(), "")
}

func (s *Server) avatarOptions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	botID, explicitName := requestBotIdentity(r, nil)
	st, slices, botName, err := s.gearStateAndSlicesForBot(r, botID, explicitName)
	if err != nil {
		s.claimErr(w, err)
		return
	}
	opts := gear.OptionsForBot(s.backend.Home(), botID, st, slices)
	opts.BotID = botID
	opts.BotName = botName
	s.writeJSON(w, http.StatusOK, opts, "")
}

func (s *Server) avatarSVG(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	s.writeAvatarSVG(w, r)
}

func (s *Server) avatarPNG(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	botID, _ := requestBotIdentity(r, nil)
	st, err := gear.LoadForBot(s.backend.Home(), botID)
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	av := gear.ResolveAvatarForBot(s.backend.Home(), botID, st)
	body := avatarPortrait(av.Character)
	if len(body) == 0 {
		s.writeAvatarSVG(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Content-Security-Policy", "default-src 'none'")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(body)
	}
}

func (s *Server) avatarSprite(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	id := data.CanonicalAvatarID(r.PathValue("id"))
	clip := strings.TrimSuffix(r.PathValue("clip"), ".png")
	if !knownAvatarClip(clip) {
		s.writeErr(w, http.StatusBadRequest, "bad-request", "")
		return
	}
	if !knownPortrait(id) {
		s.writeErr(w, http.StatusNotFound, "not-found", "")
		return
	}
	s.writeAvatarSprite(w, r, id, clip)
}

func (s *Server) avatarPortraitByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	id := data.CanonicalAvatarID(strings.TrimSuffix(r.PathValue("id"), ".png"))
	if !knownPortrait(id) {
		s.writeErr(w, http.StatusNotFound, "not-found", "")
		return
	}
	body := avatarPortrait(id)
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
		_, _ = w.Write(body)
	}
}

func knownAvatarClip(clip string) bool {
	switch clip {
	case "idle", "celebrate", "floss", "shuffle", "victory", "wave":
		return true
	default:
		return false
	}
}

func spriteBytesWithFallback(id, clip string) []byte {
	if body := avatarSpriteBytes(id, clip); len(body) > 0 {
		return body
	}
	if clip != "celebrate" {
		if body := avatarSpriteBytes(id, "celebrate"); len(body) > 0 {
			return body
		}
	}
	return avatarSpriteBytes(id, "idle")
}

func (s *Server) writeAvatarSprite(w http.ResponseWriter, r *http.Request, id, clip string) {
	body := spriteBytesWithFallback(id, clip)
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
		_, _ = w.Write(body) // #nosec G705 -- PNG bytes come from the embedded CC0 catalog
	}
}

func knownPortrait(id string) bool {
	id = data.CanonicalAvatarID(id)
	if id == "" {
		return false
	}
	for _, have := range gear.CharacterIDs() {
		if have == id {
			return true
		}
	}
	return false
}

func (s *Server) writeAvatarSVG(w http.ResponseWriter, r *http.Request) {
	botID, _ := requestBotIdentity(r, nil)
	st, err := gear.LoadForBot(s.backend.Home(), botID)
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	body, err := svg.RenderAvatar(gear.ResolveAvatarForBot(s.backend.Home(), botID, st))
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
		_, _ = w.Write(body) // #nosec G705 -- SVG is built from enums and validated hex colors
	}
}

func (s *Server) avatarPatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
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
		gear.AvatarPatch
		BotID   string `json:"bot_id"`
		BotName string `json:"bot_name"`
	}
	if err := dec.Decode(&req); err != nil || dec.More() {
		s.writeErr(w, http.StatusBadRequest, "bad-request", "")
		return
	}
	botID, _ := requestBotIdentity(r, body)
	saved, err := gear.ApplyAvatarPatchForBot(r.Context(), s.backend.Home(), botID, req.AvatarPatch, func() (int, error) {
		list, err := s.backend.List(r.Context())
		if err != nil {
			return 0, err
		}
		return len(recordsForBot(list.Records, botID)), nil
	})
	if err != nil {
		s.avatarErr(w, err)
		return
	}
	s.broker.publish(liveEvent{Kind: "gear", BotID: botID})
	s.writeJSON(w, http.StatusOK, saved, "")
}

func (s *Server) gearStateAndSlicesForBot(r *http.Request, botID, explicitName string) (gear.State, int, string, error) {
	botID = gear.NormalizeBotID(botID)
	st, err := gear.LoadForBot(s.backend.Home(), botID)
	if err != nil {
		return gear.State{}, 0, "", err
	}
	list, err := s.backend.List(r.Context())
	if err != nil {
		return gear.State{}, 0, "", err
	}
	botRecs := recordsForBot(list.Records, botID)
	return st, len(botRecs), s.botDisplayName(list.Records, botID, explicitName), nil
}

func (s *Server) avatarErr(w http.ResponseWriter, err error) {
	var rl *gear.RankLockedError
	switch {
	case errors.As(err, &rl):
		s.writeErr(w, http.StatusConflict, "rank-locked", rl.Error())
	case errors.Is(err, gear.ErrUnknownCharacter):
		s.writeErr(w, http.StatusBadRequest, "bad-request", "")
	case errors.Is(err, gear.ErrUnknown):
		s.writeErr(w, http.StatusNotFound, "not-found", "")
	case errors.Is(err, gear.ErrInvalid):
		s.writeErr(w, http.StatusUnprocessableEntity, "invalid", "")
	case errors.Is(err, gear.ErrBusy):
		s.writeErr(w, http.StatusServiceUnavailable, "busy", "")
	default:
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
	}
}
