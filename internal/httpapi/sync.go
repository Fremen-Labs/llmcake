package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"

	"llmcake/data"
	"llmcake/internal/ledger"
	"llmcake/internal/positive"
	"llmcake/internal/syncledger"
)

const (
	publicPagesOrigin = "https://fremen-labs.github.io"
	maxSyncBodyBytes  = 2 << 20 // 2 MiB
)

func allowedSyncCORSOrigin(origin string) bool {
	if origin == "" {
		return false
	}
	if origin == publicPagesOrigin {
		return true
	}
	return allowedLoopbackOrigin(origin)
}

// applySyncCORS handles strict CORS and Chrome Private Network Access (PNA)
// preflights for /v1/sync, /v1/sync/export, and /v1/health.
// Only https://fremen-labs.github.io and loopback origins are permitted.
func (s *Server) applySyncCORS(w http.ResponseWriter, r *http.Request) (handled bool, ok bool) {
	w.Header().Add("Vary", "Origin")
	w.Header().Add("Vary", "Access-Control-Request-Private-Network")

	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin != "" {
		if !allowedSyncCORSOrigin(origin) {
			s.writeErr(w, http.StatusForbidden, "forbidden", "cors-origin-denied")
			return true, false
		}
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if strings.EqualFold(strings.TrimSpace(r.Header.Get("Access-Control-Request-Private-Network")), "true") {
			w.Header().Set("Access-Control-Allow-Private-Network", "true")
		}
	}

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return true, true
	}
	return false, true
}

type syncRequestJSON struct {
	Code   string             `json:"code,omitempty"`
	Bundle *syncledger.Bundle `json:"bundle,omitempty"`
}

type syncExportJSON struct {
	OK             bool              `json:"ok"`
	ReceiptCount   int               `json:"receipt_count"`
	Bundle         syncledger.Bundle `json:"bundle"`
	Code           string            `json:"code"`
	CompressedCode string            `json:"compressed_code"`
}

type syncResponseJSON struct {
	OK             bool                         `json:"ok"`
	Added          int                          `json:"added"`
	Merged         int                          `json:"merged"`
	Rejected       int                          `json:"rejected"`
	RejectedItems  []syncledger.RejectedReceipt `json:"rejected_items,omitempty"`
	Total          int                          `json:"total"`
	Bundle         syncledger.Bundle            `json:"bundle"`
	Code           string                       `json:"code"`
	CompressedCode string                       `json:"compressed_code"`
	MissingBundle  syncledger.Bundle            `json:"missing_bundle"`
	MissingCode    string                       `json:"missing_code"`
}

func (s *Server) syncLexicon() (*positive.Lexicon, error) {
	return positive.Load(data.Phrases())
}

func (s *Server) localReceipts(r *http.Request) ([]syncledger.Receipt, ledger.SyncMeta, error) {
	list, err := s.backend.List(r.Context())
	if err != nil {
		return nil, ledger.SyncMeta{}, err
	}
	meta, err := ledger.ReadSyncMeta(s.backend.Home())
	if err != nil {
		return nil, ledger.SyncMeta{}, err
	}
	receipts := make([]syncledger.Receipt, 0, len(list.Records))
	for _, rec := range list.Records {
		entry := meta.Entries[rec.ID]
		origin := entry.Origin
		if origin == "" {
			origin = "local"
		}
		receipts = append(receipts, syncledger.FromLedgerRecord(rec, origin, entry.Aliases))
	}
	return receipts, meta, nil
}

func (s *Server) syncExport(w http.ResponseWriter, r *http.Request) {
	if handled, ok := s.applySyncCORS(w, r); handled || !ok {
		return
	}
	if r.Method != http.MethodGet {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	receipts, _, err := s.localReceipts(r)
	if err != nil {
		s.claimErr(w, err)
		return
	}
	bundle := syncledger.Bundle{
		V:        syncledger.BundleVersion,
		Origin:   "local",
		Exported: time.Now().UnixMilli(),
		Receipts: receipts,
	}
	code, err := syncledger.EncodeBundle(bundle)
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	zcode, err := syncledger.EncodeBundleCompressed(bundle)
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	s.writeJSON(w, http.StatusOK, syncExportJSON{
		OK:             true,
		ReceiptCount:   len(receipts),
		Bundle:         bundle,
		Code:           code,
		CompressedCode: zcode,
	}, "")
}

func (s *Server) syncPost(w http.ResponseWriter, r *http.Request) {
	if handled, ok := s.applySyncCORS(w, r); handled || !ok {
		return
	}
	if r.Method != http.MethodPost {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}

	// Enforce JSON Content-Type even for allowlisted cross-origin sync requests.
	ct := strings.TrimSpace(r.Header.Get("Content-Type"))
	mediaType, _, err := mime.ParseMediaType(ct)
	if err != nil || mediaType != "application/json" {
		s.writeErr(w, http.StatusUnsupportedMediaType, "unsupported-media-type", "")
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, maxSyncBodyBytes+1))
	if err != nil {
		s.writeErr(w, http.StatusBadRequest, "bad-request", "")
		return
	}
	if len(body) > maxSyncBodyBytes {
		s.writeErr(w, http.StatusRequestEntityTooLarge, "payload-too-large", "")
		return
	}

	var req syncRequestJSON
	if err := json.Unmarshal(body, &req); err != nil {
		s.writeErr(w, http.StatusBadRequest, "bad-request", "invalid-json")
		return
	}

	var incoming syncledger.Bundle
	switch {
	case strings.TrimSpace(req.Code) != "":
		incoming, err = syncledger.DecodeBundle(req.Code)
		if err != nil {
			s.writeErr(w, http.StatusBadRequest, "bad-request", "invalid-bundle")
			return
		}
	case req.Bundle != nil:
		incoming = *req.Bundle
		if incoming.Origin == "" {
			incoming.Origin = "public"
		}
	default:
		s.writeErr(w, http.StatusBadRequest, "bad-request", "missing-bundle")
		return
	}

	existing, _, err := s.localReceipts(r)
	if err != nil {
		s.claimErr(w, err)
		return
	}
	lex, err := s.syncLexicon()
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	cat := s.backend.Catalog()

	res, err := syncledger.Merge(existing, incoming.Receipts, cat, lex)
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}

	toAppend := make([]ledger.ImportedRecord, 0, len(res.Added))
	for _, rcp := range res.Added {
		sha := rcp.CatalogSHA256
		if sha == "" && cat != nil {
			sha = cat.SHA256
		}
		toAppend = append(toAppend, ledger.ImportedRecord{
			ID:            rcp.ID,
			InstallID:     rcp.InstallID,
			Seq:           rcp.Seq,
			CreatedUnixMs: rcp.Ts,
			Feedback:      rcp.Praise,
			CakeID:        rcp.CakeID,
			CakeName:      rcp.CakeName,
			Size:          rcp.Size,
			CatalogSHA256: sha,
			BotID:         rcp.BotID,
			BotName:       rcp.BotName,
			Origin:        rcp.Origin,
			Aliases:       rcp.Aliases,
		})
	}

	metaUpdates := make(map[string]ledger.SyncMetaEntry, len(res.Updated))
	for _, upd := range res.Updated {
		metaUpdates[upd.ID] = ledger.SyncMetaEntry{
			Origin:  upd.Origin,
			Aliases: upd.Aliases,
		}
	}

	if len(toAppend) > 0 || len(metaUpdates) > 0 {
		if _, err := ledger.ImportSynced(r.Context(), s.backend.Home(), toAppend, metaUpdates); err != nil {
			if errors.Is(err, ledger.ErrBusy) {
				s.writeErr(w, http.StatusServiceUnavailable, "busy", "")
				return
			}
			s.writeErr(w, http.StatusInternalServerError, "internal", "")
			return
		}
		if s.broker != nil {
			s.broker.publish(liveEvent{Kind: "claim"})
		}
	}

	// Re-read canonical receipts after persistence so returned IDs/aliases match disk.
	finalReceipts, _, err := s.localReceipts(r)
	if err != nil {
		finalReceipts = res.Merged
	}
	nowMs := time.Now().UnixMilli()
	mergedBundle := syncledger.Bundle{
		V:        syncledger.BundleVersion,
		Origin:   "local",
		Exported: nowMs,
		Receipts: finalReceipts,
	}
	missingBundle := syncledger.Bundle{
		V:        syncledger.BundleVersion,
		Origin:   "local",
		Exported: nowMs,
		Receipts: res.MissingForCaller,
	}
	code, _ := syncledger.EncodeBundle(mergedBundle)
	zcode, _ := syncledger.EncodeBundleCompressed(mergedBundle)
	missingCode, _ := syncledger.EncodeBundleCompressed(missingBundle)

	s.writeJSON(w, http.StatusOK, syncResponseJSON{
		OK:             true,
		Added:          res.AddedCount,
		Merged:         res.MergedCount,
		Rejected:       res.RejectedCount,
		RejectedItems:  res.Rejected,
		Total:          len(finalReceipts),
		Bundle:         mergedBundle,
		Code:           code,
		CompressedCode: zcode,
		MissingBundle:  missingBundle,
		MissingCode:    missingCode,
	}, "")
}
