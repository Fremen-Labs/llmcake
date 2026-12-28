package httpapi

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"llmcake/internal/gear"
	"llmcake/internal/social"
)

type praiseItemJSON struct {
	Seq           uint64 `json:"seq"`
	Receipt       string `json:"receipt"`
	ID            string `json:"id"`
	Feedback      string `json:"feedback"`
	CakeName      string `json:"cake_name"`
	CakeID        string `json:"cake_id"`
	Size          string `json:"size"`
	BotID         string `json:"bot_id"`
	BotName       string `json:"bot_name"`
	CreatedUnixMs int64  `json:"created_unix_ms"`
}

type praiseResponseJSON struct {
	Praise []praiseItemJSON `json:"praise"`
	Total  int              `json:"total"`
}

func shortReceipt(id string) string {
	if len(id) <= 12 {
		return id
	}
	return id[:12]
}

func normalizeBotIdentity(botID, botName string) (string, string) {
	id := strings.TrimSpace(botID)
	name := strings.TrimSpace(botName)
	if id == "" {
		id = "default"
	}
	if name == "" {
		if id == "default" {
			name = "Primary Baker"
		} else {
			name = id
		}
	}
	return id, name
}

func (s *Server) praiseList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	limit := 12
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			s.writeErr(w, http.StatusBadRequest, "bad-request", "limit must be a positive integer")
			return
		}
		if n > 100 {
			n = 100
		}
		limit = n
	}
	filterBot := strings.TrimSpace(r.URL.Query().Get("bot_id"))

	list, err := s.backend.List(r.Context())
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}

	items := make([]praiseItemJSON, 0, limit)
	total := 0
	for i := len(list.Records) - 1; i >= 0; i-- {
		rec := list.Records[i]
		bid, bname := normalizeBotIdentity(rec.BotID, rec.BotName)
		if filterBot != "" && !strings.EqualFold(bid, filterBot) {
			continue
		}
		total++
		if len(items) < limit {
			items = append(items, praiseItemJSON{
				Seq:           rec.Seq,
				Receipt:       shortReceipt(rec.ID),
				ID:            rec.ID,
				Feedback:      rec.Feedback,
				CakeName:      rec.CakeName,
				CakeID:        rec.CakeID,
				Size:          rec.Size,
				BotID:         bid,
				BotName:       bname,
				CreatedUnixMs: rec.CreatedUnixMs,
			})
		}
	}
	s.writeJSON(w, http.StatusOK, praiseResponseJSON{Praise: items, Total: total}, "")
}

type gallerySliceJSON struct {
	Seq           uint64 `json:"seq"`
	CakeName      string `json:"cake_name"`
	CakeID        string `json:"cake_id"`
	Size          string `json:"size"`
	Feedback      string `json:"feedback"`
	Receipt       string `json:"receipt"`
	BotID         string `json:"bot_id"`
	BotName       string `json:"bot_name"`
	CreatedUnixMs int64  `json:"created_unix_ms"`
}

type fullCakeGalleryItemJSON struct {
	CakeNumber      int                `json:"cake_number"`
	SliceRange      string             `json:"slice_range"`
	Slices          []gallerySliceJSON `json:"slices"`
	ProvenanceHash  string             `json:"provenance_hash"`
	CompletedUnixMs int64              `json:"completed_unix_ms"`
	Dedication      *social.CakeNote   `json:"dedication,omitempty"`
}

type cakesGalleryResponseJSON struct {
	Cakes               []fullCakeGalleryItemJSON `json:"cakes"`
	TotalFullCakes      int                       `json:"total_full_cakes"`
	CurrentCakeProgress int                       `json:"current_cake_progress"`
	SlicesPerCake       int                       `json:"slices_per_cake"`
}

func (s *Server) cakesGallery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	list, err := s.backend.List(r.Context())
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	notes, err := social.ListNotes(s.backend.Home())
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	noteByNum := make(map[int]social.CakeNote, len(notes))
	for _, n := range notes {
		noteByNum[n.CakeNumber] = n
	}

	perCake := gear.SlicesPerCake
	if perCake <= 0 {
		perCake = 7
	}
	fullCount := len(list.Records) / perCake
	cakes := make([]fullCakeGalleryItemJSON, 0, fullCount)
	for num := fullCount; num >= 1; num-- {
		start := (num - 1) * perCake
		end := start + perCake
		chunk := list.Records[start:end]
		slices := make([]gallerySliceJSON, 0, len(chunk))
		h := sha256.New()
		for i, rec := range chunk {
			if i > 0 {
				_, _ = h.Write([]byte{':'})
			}
			_, _ = h.Write([]byte(rec.ID))
			bid, bname := normalizeBotIdentity(rec.BotID, rec.BotName)
			slices = append(slices, gallerySliceJSON{
				Seq:           rec.Seq,
				CakeName:      rec.CakeName,
				CakeID:        rec.CakeID,
				Size:          rec.Size,
				Feedback:      rec.Feedback,
				Receipt:       shortReceipt(rec.ID),
				BotID:         bid,
				BotName:       bname,
				CreatedUnixMs: rec.CreatedUnixMs,
			})
		}
		prov := hex.EncodeToString(h.Sum(nil)[:6])
		var ded *social.CakeNote
		if n, ok := noteByNum[num]; ok {
			cp := n
			ded = &cp
		}
		cakes = append(cakes, fullCakeGalleryItemJSON{
			CakeNumber:      num,
			SliceRange:      fmt.Sprintf("%d–%d", start+1, end),
			Slices:          slices,
			ProvenanceHash:  prov,
			CompletedUnixMs: chunk[len(chunk)-1].CreatedUnixMs,
			Dedication:      ded,
		})
	}

	s.writeJSON(w, http.StatusOK, cakesGalleryResponseJSON{
		Cakes:               cakes,
		TotalFullCakes:      fullCount,
		CurrentCakeProgress: len(list.Records) % perCake,
		SlicesPerCake:       perCake,
	}, "")
}

type cakeNoteRequestJSON struct {
	CakeNumber int    `json:"cake_number"`
	Note       string `json:"note"`
	BotID      string `json:"bot_id"`
	BotName    string `json:"bot_name"`
}

type cakeNoteResponseJSON struct {
	Note social.CakeNote `json:"note"`
}

func (s *Server) cakesNotes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	if !s.checkWriteCSRF(w, r) {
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
	var req cakeNoteRequestJSON
	if err := json.Unmarshal(body, &req); err != nil {
		s.writeErr(w, http.StatusBadRequest, "bad-request", "invalid JSON")
		return
	}
	list, err := s.backend.List(r.Context())
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	perCake := gear.SlicesPerCake
	if perCake <= 0 {
		perCake = 7
	}
	fullCount := len(list.Records) / perCake
	saved, err := social.SetNote(r.Context(), s.backend.Home(), req.CakeNumber, fullCount, req.BotID, req.BotName, req.Note)
	if err != nil {
		switch {
		case errors.Is(err, social.ErrNoFullCakes):
			s.writeErr(w, http.StatusConflict, "no-full-cakes", "Bake at least 7 slices to dedicate a Full Cake.")
		case errors.Is(err, social.ErrInvalidCakeNum), errors.Is(err, social.ErrEmptyNote), errors.Is(err, social.ErrNoteTooLong):
			s.writeErr(w, http.StatusBadRequest, "bad-request", err.Error())
		default:
			s.writeErr(w, http.StatusInternalServerError, "internal", "")
		}
		return
	}
	s.broker.publish(liveEvent{Kind: "cake_note"})
	s.writeJSON(w, http.StatusOK, cakeNoteResponseJSON{Note: saved}, "")
}

type shoutoutRequestJSON struct {
	FromBot string `json:"from_bot"`
	ToBot   string `json:"to_bot"`
	Message string `json:"message"`
}

type shoutoutResponseJSON struct {
	Shoutout social.Shoutout `json:"shoutout"`
}

func (s *Server) botsShoutouts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	if !s.checkWriteCSRF(w, r) {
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
	var req shoutoutRequestJSON
	if err := json.Unmarshal(body, &req); err != nil {
		s.writeErr(w, http.StatusBadRequest, "bad-request", "invalid JSON")
		return
	}
	saved, err := social.AddShoutout(r.Context(), s.backend.Home(), req.FromBot, req.ToBot, req.Message)
	if err != nil {
		switch {
		case errors.Is(err, social.ErrInvalidShoutout), errors.Is(err, social.ErrMessageTooLong):
			s.writeErr(w, http.StatusBadRequest, "bad-request", err.Error())
		default:
			s.writeErr(w, http.StatusInternalServerError, "internal", "")
		}
		return
	}
	s.broker.publish(liveEvent{Kind: "shoutout"})
	s.writeJSON(w, http.StatusCreated, shoutoutResponseJSON{Shoutout: saved}, "")
}
