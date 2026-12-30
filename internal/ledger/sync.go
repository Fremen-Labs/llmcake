package ledger

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"sort"

	"llmcake/internal/id"
	"llmcake/internal/jsonx"
)

const syncMetaFile = "sync-meta.json"

// SyncMetaEntry records the origin ("local" | "public" | "both") and merged
// receipt aliases for one ledger record ID. Keeping this in a companion file
// lets sync merge dual-claimed slices without rewriting existing ledger.jsonl lines.
type SyncMetaEntry struct {
	Origin  string   `json:"origin"`
	Aliases []string `json:"aliases,omitempty"`
}

// SyncMeta maps canonical ledger Record.ID -> SyncMetaEntry.
type SyncMeta struct {
	V       int                      `json:"v"`
	Entries map[string]SyncMetaEntry `json:"entries"`
}

// ImportedRecord describes a validated receipt to append during sync.
type ImportedRecord struct {
	ID            string
	InstallID     string
	Seq           uint64
	CreatedUnixMs int64
	Feedback      string
	CakeID        string
	CakeName      string
	Size          string
	CatalogSHA256 string
	BotID         string
	BotName       string
	Origin        string
	Aliases       []string
}

// ReadSyncMeta loads sync-meta.json if present. Missing file returns an empty map.
func ReadSyncMeta(home string) (SyncMeta, error) {
	empty := SyncMeta{V: 1, Entries: map[string]SyncMetaEntry{}}
	if home == "" {
		return empty, nil
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return empty, nil
		}
		return empty, err
	}
	defer root.Close()
	return readSyncMetaRoot(root)
}

func readSyncMetaRoot(root *os.Root) (SyncMeta, error) {
	empty := SyncMeta{V: 1, Entries: map[string]SyncMetaEntry{}}
	f, err := root.Open(syncMetaFile)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return empty, nil
		}
		return empty, fmt.Errorf("sync meta: %w", err)
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, 8<<20))
	if err != nil {
		return empty, fmt.Errorf("sync meta: %w", err)
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return empty, nil
	}
	var m SyncMeta
	if err := json.Unmarshal(raw, &m); err != nil {
		return empty, fmt.Errorf("sync meta: decode: %w", err)
	}
	if m.Entries == nil {
		m.Entries = map[string]SyncMetaEntry{}
	}
	m.V = 1
	return m, nil
}

func writeSyncMetaRoot(root *os.Root, m SyncMeta) error {
	m.V = 1
	if m.Entries == nil {
		m.Entries = map[string]SyncMetaEntry{}
	}
	b, err := jsonx.Encode(m)
	if err != nil {
		return fmt.Errorf("sync meta: encode: %w", err)
	}
	tmpName := syncMetaFile + ".tmp"
	f, err := openRootFile(root, tmpName, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("sync meta: open tmp: %w", err)
	}
	if _, err := f.Write(b); err != nil {
		_ = f.Close()
		return fmt.Errorf("sync meta: write tmp: %w", err)
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return fmt.Errorf("sync meta: sync tmp: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("sync meta: close tmp: %w", err)
	}
	if err := root.Rename(tmpName, syncMetaFile); err != nil {
		return fmt.Errorf("sync meta: rename: %w", err)
	}
	return nil
}

// ImportSynced appends newly synced receipts to ledger.jsonl and updates
// sync-meta.json under the exclusive ledger lock. Existing ledger lines are
// never rewritten.
func ImportSynced(
	ctx context.Context,
	home string,
	toAppend []ImportedRecord,
	metaUpdates map[string]SyncMetaEntry,
) (appended []Record, err error) {
	if err = ctx.Err(); err != nil {
		return nil, fmt.Errorf("sync import: %w", err)
	}
	if len(toAppend) == 0 && len(metaUpdates) == 0 {
		return nil, nil
	}
	if err = os.MkdirAll(home, 0o700); err != nil {
		return nil, fmt.Errorf("sync import: home: %w", err)
	}
	if err = os.Chmod(home, 0o700); err != nil { // #nosec G302 -- directory mode
		return nil, fmt.Errorf("sync import: home chmod: %w", err)
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		return nil, fmt.Errorf("sync import: home: %w", err)
	}
	defer root.Close()
	lf, err := openRootFile(root, "ledger.lock", os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, fmt.Errorf("sync import: lock: %w", err)
	}
	defer lf.Close()
	if err = lf.Chmod(0o600); err != nil {
		return nil, fmt.Errorf("sync import: lock chmod: %w", err)
	}
	if err = lockExclusive(ctx, lf); err != nil {
		return nil, err
	}
	defer func() {
		if uerr := unlock(lf); uerr != nil && err == nil {
			err = fmt.Errorf("sync import: unlock: %w", uerr)
		}
	}()

	install, err := loadInstallID(root, home)
	if err != nil {
		return nil, err
	}
	f, err := openLedger(root)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if err = repairTorn(f); err != nil {
		return nil, err
	}
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("sync import: seek: %w", err)
	}
	body, err := io.ReadAll(f)
	if err != nil {
		return nil, fmt.Errorf("sync import: read: %w", err)
	}
	sc := parseLedger(body)
	existingIDs := make(map[string]struct{}, len(sc.Records))
	for _, r := range sc.Records {
		existingIDs[r.ID] = struct{}{}
	}
	max, err := maxSeq(body, install)
	if err != nil {
		return nil, err
	}

	meta, err := readSyncMetaRoot(root)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	appended = make([]Record, 0, len(toAppend))
	for _, item := range toAppend {
		if _, exists := existingIDs[item.ID]; exists {
			continue
		}
		rec := Record{
			V:             1,
			ID:            item.ID,
			InstallID:     item.InstallID,
			Seq:           item.Seq,
			CreatedUnixMs: item.CreatedUnixMs,
			Feedback:      item.Feedback,
			CakeID:        item.CakeID,
			CakeName:      item.CakeName,
			Size:          item.Size,
			CatalogSHA256: item.CatalogSHA256,
			BotID:         item.BotID,
			BotName:       item.BotName,
		}
		if rec.CreatedUnixMs < 0 {
			rec.CreatedUnixMs = 0
		}

		// If the incoming receipt already carries a valid self-consistent
		// (install_id, seq, id) triple, preserve it verbatim. Otherwise mint a
		// valid local (install_id, seq, id) and record the incoming ID as an alias.
		aliases := append([]string{}, item.Aliases...)
		if verify(rec) != nil {
			if max == ^uint64(0) {
				return nil, fmt.Errorf("sync import: seq overflow")
			}
			max++
			createdMs := rec.CreatedUnixMs
			if createdMs < 0 {
				createdMs = 0
			}
			_, hexID, err := id.Compute(install, max, uint64(createdMs), rec.Feedback) // #nosec G115 -- guarded non-negative above
			if err != nil {
				return nil, fmt.Errorf("sync import: compute id: %w", err)
			}
			if item.ID != "" && item.ID != hexID {
				aliases = append(aliases, item.ID)
			}
			rec.InstallID = hex.EncodeToString(install)
			rec.Seq = max
			rec.ID = hexID
		}

		line, err := jsonx.Encode(rec)
		if err != nil {
			return nil, fmt.Errorf("sync import: encode: %w", err)
		}
		if !bytes.HasSuffix(line, []byte("\n")) || bytes.HasSuffix(line, []byte("\n\n")) {
			return nil, fmt.Errorf("sync import: newline")
		}
		if _, kind := classify(line[:len(line)-1]); kind != lineValid {
			return nil, fmt.Errorf("sync import: record failed verification")
		}
		buf.Write(line)
		existingIDs[rec.ID] = struct{}{}
		appended = append(appended, rec)

		origin := item.Origin
		if origin == "" {
			origin = "public"
		}
		meta.Entries[rec.ID] = SyncMetaEntry{
			Origin:  origin,
			Aliases: cleanAliases(aliases, rec.ID),
		}
	}

	if buf.Len() > 0 {
		if _, err = f.Seek(0, io.SeekEnd); err != nil {
			return nil, fmt.Errorf("sync import: seek end: %w", err)
		}
		if _, err = f.Write(buf.Bytes()); err != nil {
			return nil, fmt.Errorf("sync import: write: %w", err)
		}
		if err = f.Sync(); err != nil {
			return nil, fmt.Errorf("sync import: sync: %w", err)
		}
	}

	for recID, upd := range metaUpdates {
		if recID == "" {
			continue
		}
		prev := meta.Entries[recID]
		combinedAliases := append(append([]string{}, prev.Aliases...), upd.Aliases...)
		origin := upd.Origin
		if origin == "" {
			origin = prev.Origin
		}
		if origin == "" {
			origin = "local"
		}
		meta.Entries[recID] = SyncMetaEntry{
			Origin:  origin,
			Aliases: cleanAliases(combinedAliases, recID),
		}
	}

	if err := writeSyncMetaRoot(root, meta); err != nil {
		return nil, err
	}
	return appended, nil
}

func cleanAliases(in []string, exclude string) []string {
	if len(in) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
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
