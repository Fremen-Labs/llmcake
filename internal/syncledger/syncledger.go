// Package syncledger implements the shared, $0 grow-only receipt set (G-Set)
// and cross-ledger deduplication logic used by both the local Go server and
// the public WebAssembly bakery.
//
// Design choice:
//   - Slices (praise receipts) are immutable facts merged as a grow-only set.
//   - Wardrobe purchases, room layouts, and arcade scores remain origin-local
//     so syncing never double-spends or silently clobbers outfits across devices.
package syncledger

import (
	"bytes"
	"compress/flate"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	"llmcake/internal/botident"
	"llmcake/internal/catalog"
	"llmcake/internal/clean"
	"llmcake/internal/id"
	"llmcake/internal/jsonx"
	"llmcake/internal/ledger"
	"llmcake/internal/pick"
	"llmcake/internal/positive"
)

const (
	// BundleVersion is the current canonical sync bundle version.
	BundleVersion = 2
	// PrefixV2 is the uncompressed v2 bundle prefix.
	PrefixV2 = "LLMCAKE2:"
	// PrefixV2Z is the deflate-raw compressed v2 bundle prefix.
	PrefixV2Z = "LLMCAKE2Z:"
	// PrefixV1 is the legacy v1 export code prefix (read-only backward compat).
	PrefixV1 = "LLMCAKE1:"
	// CrossLedgerWindowMs is the 15-minute window for cross-ledger dedupe.
	CrossLedgerWindowMs int64 = 15 * 60 * 1000
	// maxDecodedBytes caps decompressed bundle size to prevent zip bombs.
	maxDecodedBytes = 4 << 20 // 4 MiB
)

// Receipt is one immutable praise slice in the canonical sync format.
type Receipt struct {
	ID            string   `json:"id"`
	BotID         string   `json:"bot_id"`
	BotName       string   `json:"bot_name"`
	Praise        string   `json:"praise"`
	Ts            int64    `json:"ts"`
	CakeID        string   `json:"cake_id"`
	CakeName      string   `json:"cake_name,omitempty"`
	Size          string   `json:"size"`
	Origin        string   `json:"origin"`
	Aliases       []string `json:"aliases,omitempty"`
	InstallID     string   `json:"install_id,omitempty"`
	Seq           uint64   `json:"seq,omitempty"`
	CatalogSHA256 string   `json:"catalog_sha256,omitempty"`
}

// Bundle is a versioned, portable set of slice receipts.
type Bundle struct {
	V         int               `json:"v"`
	Origin    string            `json:"origin"`
	Exported  int64             `json:"exported"`
	Receipts  []Receipt         `json:"receipts"`
	OwnerKeys map[string]string `json:"owner_keys,omitempty"`
}

// RejectedReceipt explains why an incoming receipt was skipped during merge.
type RejectedReceipt struct {
	ID     string `json:"id,omitempty"`
	Praise string `json:"praise,omitempty"`
	Reason string `json:"reason"`
}

// MergeResult is the deterministic outcome of merging two receipt sets.
type MergeResult struct {
	Merged           []Receipt         `json:"merged"`
	Added            []Receipt         `json:"added"`
	Updated          []Receipt         `json:"updated"`
	MissingForCaller []Receipt         `json:"missing_for_caller"`
	Rejected         []RejectedReceipt `json:"rejected,omitempty"`
	AddedCount       int               `json:"added_count"`
	MergedCount      int               `json:"merged_count"`
	RejectedCount    int               `json:"rejected_count"`
	TotalCount       int               `json:"total_count"`
}

// NormalizeOrigin canonicalizes an origin string to "local", "public", or "both".
func NormalizeOrigin(origin, fallback string) string {
	switch strings.ToLower(strings.TrimSpace(origin)) {
	case "local":
		return "local"
	case "public":
		return "public"
	case "both":
		return "both"
	default:
		if fallback != "" {
			return NormalizeOrigin(fallback, "")
		}
		return "local"
	}
}

// CombineOrigin merges two receipt origins.
func CombineOrigin(a, b string) string {
	na := NormalizeOrigin(a, "local")
	nb := NormalizeOrigin(b, "local")
	if na == nb {
		return na
	}
	return "both"
}

// CanonicalBotID normalizes a bot ID, mapping empty to "default".
func CanonicalBotID(botID, botName string) (string, string) {
	ident := botident.Normalize(botID, botName)
	idVal := ident.ID
	if idVal == "" {
		idVal = "default"
	}
	nameVal := ident.Name
	if nameVal == "" {
		if idVal == "default" {
			nameVal = "Primary Baker"
		} else {
			nameVal = idVal
		}
	}
	return idVal, nameVal
}

// FromLedgerRecord converts a local ledger.Record + optional origin/aliases to a Receipt.
func FromLedgerRecord(rec ledger.Record, origin string, aliases []string) Receipt {
	botID, botName := CanonicalBotID(rec.BotID, rec.BotName)
	return Receipt{
		ID:            rec.ID,
		BotID:         botID,
		BotName:       botName,
		Praise:        rec.Feedback,
		Ts:            rec.CreatedUnixMs,
		CakeID:        rec.CakeID,
		CakeName:      rec.CakeName,
		Size:          rec.Size,
		Origin:        NormalizeOrigin(origin, "local"),
		Aliases:       dedupeStrings(aliases, rec.ID),
		InstallID:     rec.InstallID,
		Seq:           rec.Seq,
		CatalogSHA256: rec.CatalogSHA256,
	}
}

// EncodeBundle encodes a Bundle as LLMCAKE2:<base64url>.
func EncodeBundle(b Bundle) (string, error) {
	b.V = BundleVersion
	if b.Receipts == nil {
		b.Receipts = []Receipt{}
	}
	raw, err := jsonx.Encode(b)
	if err != nil {
		return "", fmt.Errorf("sync: encode bundle: %w", err)
	}
	raw = bytes.TrimRight(raw, "\n")
	return PrefixV2 + base64.RawURLEncoding.EncodeToString(raw), nil
}

// EncodeBundleCompressed encodes a Bundle as LLMCAKE2Z:<base64url(deflate-raw)>.
func EncodeBundleCompressed(b Bundle) (string, error) {
	b.V = BundleVersion
	if b.Receipts == nil {
		b.Receipts = []Receipt{}
	}
	raw, err := jsonx.Encode(b)
	if err != nil {
		return "", fmt.Errorf("sync: encode bundle: %w", err)
	}
	raw = bytes.TrimRight(raw, "\n")
	var buf bytes.Buffer
	zw, err := flate.NewWriter(&buf, flate.BestCompression)
	if err != nil {
		return "", fmt.Errorf("sync: compress bundle: %w", err)
	}
	if _, err := zw.Write(raw); err != nil {
		_ = zw.Close()
		return "", fmt.Errorf("sync: compress write: %w", err)
	}
	if err := zw.Close(); err != nil {
		return "", fmt.Errorf("sync: compress close: %w", err)
	}
	return PrefixV2Z + base64.RawURLEncoding.EncodeToString(buf.Bytes()), nil
}

// DecodeBundle decodes LLMCAKE2Z:, LLMCAKE2:, LLMCAKE1:, or raw JSON into a v2 Bundle.
func DecodeBundle(input string) (Bundle, error) {
	s := strings.TrimSpace(input)
	if s == "" {
		return Bundle{}, errors.New("sync: empty bundle")
	}

	switch {
	case strings.HasPrefix(s, PrefixV2Z):
		payload := strings.TrimSpace(strings.TrimPrefix(s, PrefixV2Z))
		compressed, err := decodeBase64URL(payload)
		if err != nil {
			return Bundle{}, fmt.Errorf("sync: invalid base64url: %w", err)
		}
		zr := flate.NewReader(bytes.NewReader(compressed))
		defer zr.Close()
		raw, err := io.ReadAll(io.LimitReader(zr, maxDecodedBytes+1))
		if err != nil {
			return Bundle{}, fmt.Errorf("sync: decompress failed: %w", err)
		}
		if len(raw) > maxDecodedBytes {
			return Bundle{}, errors.New("sync: bundle too large")
		}
		return parseBundleJSON(raw)

	case strings.HasPrefix(s, PrefixV2):
		payload := strings.TrimSpace(strings.TrimPrefix(s, PrefixV2))
		raw, err := decodeBase64URL(payload)
		if err != nil {
			return Bundle{}, fmt.Errorf("sync: invalid base64url: %w", err)
		}
		if len(raw) > maxDecodedBytes {
			return Bundle{}, errors.New("sync: bundle too large")
		}
		return parseBundleJSON(raw)

	case strings.HasPrefix(s, PrefixV1):
		payload := strings.TrimSpace(strings.TrimPrefix(s, PrefixV1))
		raw, err := decodeBase64URL(payload)
		if err != nil {
			return Bundle{}, fmt.Errorf("sync: invalid v1 base64url: %w", err)
		}
		if len(raw) > maxDecodedBytes {
			return Bundle{}, errors.New("sync: v1 bundle too large")
		}
		return parseV1JSON(raw)

	case strings.HasPrefix(s, "{"):
		return parseBundleJSON([]byte(s))

	default:
		return Bundle{}, errors.New("sync: unrecognized bundle prefix (expected LLMCAKE2:, LLMCAKE2Z:, or LLMCAKE1:)")
	}
}

func decodeBase64URL(s string) ([]byte, error) {
	s = strings.TrimRight(s, "=")
	s = strings.ReplaceAll(s, "+", "-")
	s = strings.ReplaceAll(s, "/", "_")
	return base64.RawURLEncoding.DecodeString(s)
}

func parseBundleJSON(raw []byte) (Bundle, error) {
	var b Bundle
	if err := json.Unmarshal(raw, &b); err != nil {
		return Bundle{}, fmt.Errorf("sync: invalid bundle JSON: %w", err)
	}
	if b.V == 1 && len(b.Receipts) == 0 {
		return parseV1JSON(raw)
	}
	if b.V == 0 {
		b.V = BundleVersion
	}
	if b.V != BundleVersion {
		return Bundle{}, fmt.Errorf("sync: unsupported bundle version %d", b.V)
	}
	b.Origin = NormalizeOrigin(b.Origin, "public")
	if b.Receipts == nil {
		b.Receipts = []Receipt{}
	}
	for i := range b.Receipts {
		b.Receipts[i].Origin = NormalizeOrigin(b.Receipts[i].Origin, b.Origin)
		b.Receipts[i].BotID, b.Receipts[i].BotName = CanonicalBotID(b.Receipts[i].BotID, b.Receipts[i].BotName)
		b.Receipts[i].Aliases = dedupeStrings(b.Receipts[i].Aliases, b.Receipts[i].ID)
	}
	return b, nil
}

type legacyV1Payload struct {
	V         int             `json:"v"`
	InstallID string          `json:"install_id"`
	Exported  int64           `json:"exported_at"`
	Claims    []legacyV1Claim `json:"claims"`
}

type legacyV1Claim struct {
	ID            string `json:"id"`
	Seq           uint64 `json:"seq"`
	CreatedUnixMs int64  `json:"created_unix_ms"`
	Feedback      string `json:"feedback"`
	CakeID        string `json:"cake_id"`
	CakeName      string `json:"cake_name"`
	Size          string `json:"size"`
	CatalogSHA256 string `json:"catalog_sha256"`
	BotID         string `json:"bot_id"`
	BotName       string `json:"bot_name"`
}

func parseV1JSON(raw []byte) (Bundle, error) {
	var v1 legacyV1Payload
	if err := json.Unmarshal(raw, &v1); err != nil {
		return Bundle{}, fmt.Errorf("sync: invalid v1 JSON: %w", err)
	}
	out := Bundle{
		V:        BundleVersion,
		Origin:   "public",
		Exported: v1.Exported,
		Receipts: make([]Receipt, 0, len(v1.Claims)),
	}
	for _, c := range v1.Claims {
		if strings.TrimSpace(c.ID) == "" || strings.TrimSpace(c.Feedback) == "" {
			continue
		}
		botID, botName := CanonicalBotID(c.BotID, c.BotName)
		out.Receipts = append(out.Receipts, Receipt{
			ID:            c.ID,
			BotID:         botID,
			BotName:       botName,
			Praise:        c.Feedback,
			Ts:            c.CreatedUnixMs,
			CakeID:        c.CakeID,
			CakeName:      c.CakeName,
			Size:          c.Size,
			Origin:        "public",
			InstallID:     v1.InstallID,
			Seq:           c.Seq,
			CatalogSHA256: c.CatalogSHA256,
		})
	}
	return out, nil
}

// Merge combines existing receipts with incoming receipts as a grow-only set.
// Incoming receipts must pass the praise matcher (clean.Bad + positive.Normalize +
// lex.Match), while intentionally bypassing cooldown, rate-limit, and duplicate-window
// anti-gaming rules.
//
// Two receipts are treated as the same slice if:
//  1. Any of their IDs or Aliases overlap, OR
//  2. They have the same normalized bot_id, the same normalized praise, and
//     |tsA - tsB| <= 15 minutes (CrossLedgerWindowMs).
func Merge(
	existing []Receipt,
	incoming []Receipt,
	cat *catalog.Catalog,
	lex *positive.Lexicon,
) (MergeResult, error) {
	if cat == nil || len(cat.Cakes) == 0 {
		return MergeResult{}, errors.New("sync: empty catalog")
	}
	if lex == nil {
		return MergeResult{}, errors.New("sync: empty lexicon")
	}

	merged := make([]Receipt, 0, len(existing)+len(incoming))
	normPraises := make([]string, 0, len(existing)+len(incoming))
	idToIdx := make(map[string]int, len(existing)*2)

	indexReceipt := func(idx int, r Receipt) {
		if r.ID != "" {
			idToIdx[r.ID] = idx
		}
		for _, al := range r.Aliases {
			if al != "" {
				idToIdx[al] = idx
			}
		}
	}

	// Seed with existing receipts (already persisted on this side).
	for _, raw := range existing {
		r := normalizeExisting(raw, cat)
		normP, _ := positive.Normalize(r.Praise)
		idx := len(merged)
		merged = append(merged, r)
		normPraises = append(normPraises, normP)
		indexReceipt(idx, r)
	}

	// Track which merged indices were already present in incoming (with identical origin/aliases).
	callerHadIdx := make(map[int]bool, len(incoming))
	added := make([]Receipt, 0)
	updatedIdx := make(map[int]bool)
	rejected := make([]RejectedReceipt, 0)

	for _, inc := range incoming {
		if clean.Bad(inc.Praise) {
			rejected = append(rejected, RejectedReceipt{ID: inc.ID, Praise: inc.Praise, Reason: clean.Reason})
			continue
		}
		normP, reason := positive.Normalize(inc.Praise)
		if reason != "" {
			rejected = append(rejected, RejectedReceipt{ID: inc.ID, Praise: inc.Praise, Reason: string(reason)})
			continue
		}
		if reason = lex.Match(normP); reason != "" {
			rejected = append(rejected, RejectedReceipt{ID: inc.ID, Praise: inc.Praise, Reason: string(reason)})
			continue
		}

		incBotID, incBotName := CanonicalBotID(inc.BotID, inc.BotName)
		incOrigin := NormalizeOrigin(inc.Origin, "public")
		incID := strings.TrimSpace(inc.ID)
		if incID == "" {
			// Synthesize a deterministic ID if the incoming receipt lacked one.
			installBytes := make([]byte, 16)
			copy(installBytes, []byte("llmcakesync00000"))
			_, genID, err := id.Compute(installBytes, 1, nonNegUint64(inc.Ts), normP)
			if err != nil {
				rejected = append(rejected, RejectedReceipt{ID: inc.ID, Praise: inc.Praise, Reason: "invalid-id"})
				continue
			}
			incID = genID
		}

		// 1. Check exact ID or alias match.
		matchIdx := -1
		if idx, ok := idToIdx[incID]; ok {
			matchIdx = idx
		} else {
			for _, al := range inc.Aliases {
				if idx, ok := idToIdx[al]; ok {
					matchIdx = idx
					break
				}
			}
		}

		// 2. Check cross-ledger dedupe: same bot_id, same normalized praise, within 15 minutes.
		if matchIdx == -1 {
			for i, ex := range merged {
				if ex.BotID != incBotID {
					continue
				}
				if normPraises[i] != normP {
					continue
				}
				if absDiff(ex.Ts, inc.Ts) <= CrossLedgerWindowMs {
					matchIdx = i
					break
				}
			}
		}

		if matchIdx >= 0 {
			ex := merged[matchIdx]
			newOrigin := CombineOrigin(ex.Origin, incOrigin)
			allAliases := append([]string{}, ex.Aliases...)
			if incID != ex.ID {
				allAliases = append(allAliases, incID)
			}
			allAliases = append(allAliases, inc.Aliases...)
			newAliases := dedupeStrings(allAliases, ex.ID)

			changed := newOrigin != ex.Origin || !equalStringSlices(newAliases, ex.Aliases)
			if changed {
				ex.Origin = newOrigin
				ex.Aliases = newAliases
				merged[matchIdx] = ex
				indexReceipt(matchIdx, ex)
				updatedIdx[matchIdx] = true
			} else if incOrigin == ex.Origin && equalStringSlices(dedupeStrings(inc.Aliases, inc.ID), ex.Aliases) {
				callerHadIdx[matchIdx] = true
			}
			continue
		}

		// 3. Brand-new receipt.
		cakeID, cakeName, size := resolveCakeAndSize(inc, normP, cat)
		newRec := Receipt{
			ID:            incID,
			BotID:         incBotID,
			BotName:       incBotName,
			Praise:        normP,
			Ts:            maxInt64(inc.Ts, 0),
			CakeID:        cakeID,
			CakeName:      cakeName,
			Size:          size,
			Origin:        incOrigin,
			Aliases:       dedupeStrings(inc.Aliases, incID),
			InstallID:     inc.InstallID,
			Seq:           inc.Seq,
			CatalogSHA256: inc.CatalogSHA256,
		}
		idx := len(merged)
		merged = append(merged, newRec)
		normPraises = append(normPraises, normP)
		indexReceipt(idx, newRec)
		added = append(added, newRec)
		callerHadIdx[idx] = true
	}

	updated := make([]Receipt, 0, len(updatedIdx))
	for i := range merged {
		if updatedIdx[i] {
			updated = append(updated, merged[i])
		}
	}

	missing := make([]Receipt, 0)
	for i, r := range merged {
		if !callerHadIdx[i] {
			missing = append(missing, r)
		}
	}

	sortReceipts(merged)
	sortReceipts(missing)

	return MergeResult{
		Merged:           merged,
		Added:            added,
		Updated:          updated,
		MissingForCaller: missing,
		Rejected:         rejected,
		AddedCount:       len(added),
		MergedCount:      len(updated),
		RejectedCount:    len(rejected),
		TotalCount:       len(merged),
	}, nil
}

func normalizeExisting(r Receipt, cat *catalog.Catalog) Receipt {
	botID, botName := CanonicalBotID(r.BotID, r.BotName)
	r.BotID = botID
	r.BotName = botName
	r.Origin = NormalizeOrigin(r.Origin, "local")
	r.Aliases = dedupeStrings(r.Aliases, r.ID)
	if r.CakeName == "" && cat != nil {
		if c, ok := cat.Get(r.CakeID); ok {
			r.CakeName = c.Name
		}
	}
	return r
}

func resolveCakeAndSize(inc Receipt, normP string, cat *catalog.Catalog) (cakeID, cakeName, size string) {
	if catalog.ValidID(inc.CakeID) {
		if c, ok := cat.Get(inc.CakeID); ok {
			cakeID = c.ID
			cakeName = c.Name
		}
	}
	switch inc.Size {
	case "sliver", "slice", "wedge", "slab":
		size = inc.Size
	}
	if cakeID != "" && size != "" {
		return cakeID, cakeName, size
	}
	installBytes := make([]byte, 16)
	copy(installBytes, []byte("llmcakesync00000"))
	digest, _, err := id.Compute(installBytes, 1, nonNegUint64(inc.Ts), normP)
	if err == nil {
		if cakeID == "" {
			if idx, perr := pick.CakeIndex(digest, len(cat.Cakes)); perr == nil {
				cakeID = cat.Cakes[idx].ID
				cakeName = cat.Cakes[idx].Name
			}
		}
		if size == "" {
			size = pick.Size(digest)
		}
	}
	if cakeID == "" {
		cakeID = cat.Cakes[0].ID
		cakeName = cat.Cakes[0].Name
	}
	if size == "" {
		size = "slice"
	}
	return cakeID, cakeName, size
}

func sortReceipts(list []Receipt) {
	sort.Slice(list, func(i, j int) bool {
		if list[i].Ts != list[j].Ts {
			return list[i].Ts < list[j].Ts
		}
		return list[i].ID < list[j].ID
	})
}

func dedupeStrings(items []string, exclude string) []string {
	if len(items) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, s := range items {
		s = strings.TrimSpace(s)
		if s == "" || s == exclude {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	if len(out) == 0 {
		return nil
	}
	sort.Strings(out)
	return out
}

func equalStringSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func absDiff(a, b int64) int64 {
	if a > b {
		return a - b
	}
	return b - a
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func nonNegUint64(v int64) uint64 {
	if v <= 0 {
		return 0
	}
	return uint64(v) // #nosec G115 -- guarded non-negative above
}
