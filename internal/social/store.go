// Package social persists human-to-bot bakery social artifacts:
// Full Cake dedication notes (cake_notes.json) and peer bot shoutouts (shoutouts.json).
package social

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"sort"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"llmcake/internal/jsonx"
)

const (
	cakeNotesFile  = "cake_notes.json"
	shoutoutsFile  = "shoutouts.json"
	lockFileName   = ".social.lock"
	maxFileBytes   = 2 << 20
	MaxCakeNoteLen = 280
	MaxShoutoutLen = 240
	MaxShoutouts   = 100
	MaxNameLen     = 64
)

var (
	ErrNoFullCakes     = errors.New("social: no full cakes baked yet")
	ErrInvalidCakeNum  = errors.New("social: invalid cake number")
	ErrEmptyNote       = errors.New("social: note must not be empty")
	ErrNoteTooLong     = errors.New("social: note exceeds maximum length")
	ErrInvalidShoutout = errors.New("social: from_bot, to_bot, and message are required")
	ErrMessageTooLong  = errors.New("social: shoutout message exceeds maximum length")
)

// CakeNote is a bot's dedication note attached to a baked 7-slice Full Cake.
type CakeNote struct {
	CakeNumber    int    `json:"cake_number"`
	BotID         string `json:"bot_id,omitempty"`
	BotName       string `json:"bot_name,omitempty"`
	Note          string `json:"note"`
	CreatedUnixMs int64  `json:"created_unix_ms"`
	UpdatedUnixMs int64  `json:"updated_unix_ms"`
}

// Shoutout is a peer bot-to-bot appreciation or co-op assist note.
type Shoutout struct {
	ID            string `json:"id"`
	FromBot       string `json:"from_bot"`
	ToBot         string `json:"to_bot"`
	Message       string `json:"message"`
	CreatedUnixMs int64  `json:"created_unix_ms"`
}

type cakeNotesDoc struct {
	V     int        `json:"v"`
	Notes []CakeNote `json:"notes"`
}

type shoutoutsDoc struct {
	V         int        `json:"v"`
	Shoutouts []Shoutout `json:"shoutouts"`
}

// ListNotes returns all saved Full Cake dedication notes, newest cake first.
func ListNotes(home string) ([]CakeNote, error) {
	if home == "" {
		return nil, nil
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("social: open home: %w", err)
	}
	defer func() { _ = root.Close() }()

	doc, err := readNotesDoc(root)
	if err != nil {
		return nil, err
	}
	sort.Slice(doc.Notes, func(i, j int) bool {
		return doc.Notes[i].CakeNumber > doc.Notes[j].CakeNumber
	})
	return doc.Notes, nil
}

// SetNote creates or updates the dedication note for a baked Full Cake.
// If cakeNumber is 0, it defaults to maxFullCakes (the latest baked Full Cake).
func SetNote(ctx context.Context, home string, cakeNumber, maxFullCakes int, botID, botName, note string) (CakeNote, error) {
	if maxFullCakes < 1 {
		return CakeNote{}, ErrNoFullCakes
	}
	if cakeNumber == 0 {
		cakeNumber = maxFullCakes
	}
	if cakeNumber < 1 || cakeNumber > maxFullCakes {
		return CakeNote{}, fmt.Errorf("%w: %d (valid 1..%d)", ErrInvalidCakeNum, cakeNumber, maxFullCakes)
	}
	cleanNote := cleanText(note)
	if cleanNote == "" {
		return CakeNote{}, ErrEmptyNote
	}
	if utf8.RuneCountInString(cleanNote) > MaxCakeNoteLen {
		return CakeNote{}, ErrNoteTooLong
	}
	cleanBotID := clampRunes(cleanText(botID), MaxNameLen)
	cleanBotName := clampRunes(cleanText(botName), MaxNameLen)
	if cleanBotName == "" {
		if cleanBotID != "" {
			cleanBotName = cleanBotID
		} else {
			cleanBotName = "Primary Baker"
		}
	}

	var saved CakeNote
	err := withLock(ctx, home, func(root *os.Root) error {
		doc, err := readNotesDoc(root)
		if err != nil {
			return err
		}
		now := time.Now().UnixMilli()
		idx := -1
		for i := range doc.Notes {
			if doc.Notes[i].CakeNumber == cakeNumber {
				idx = i
				break
			}
		}
		if idx >= 0 {
			existing := doc.Notes[idx]
			existing.BotID = cleanBotID
			existing.BotName = cleanBotName
			existing.Note = cleanNote
			existing.UpdatedUnixMs = now
			if existing.CreatedUnixMs == 0 {
				existing.CreatedUnixMs = now
			}
			doc.Notes[idx] = existing
			saved = existing
		} else {
			saved = CakeNote{
				CakeNumber:    cakeNumber,
				BotID:         cleanBotID,
				BotName:       cleanBotName,
				Note:          cleanNote,
				CreatedUnixMs: now,
				UpdatedUnixMs: now,
			}
			doc.Notes = append(doc.Notes, saved)
		}
		doc.V = 1
		sort.Slice(doc.Notes, func(i, j int) bool {
			return doc.Notes[i].CakeNumber > doc.Notes[j].CakeNumber
		})
		return writeJSONAtomic(root, cakeNotesFile, doc)
	})
	return saved, err
}

// ListShoutouts returns recent peer bot shoutouts, newest first.
func ListShoutouts(home string, limit int) ([]Shoutout, error) {
	if home == "" {
		return nil, nil
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("social: open home: %w", err)
	}
	defer func() { _ = root.Close() }()

	doc, err := readShoutoutsDoc(root)
	if err != nil {
		return nil, err
	}
	out := make([]Shoutout, len(doc.Shoutouts))
	for i, s := range doc.Shoutouts {
		out[len(doc.Shoutouts)-1-i] = s
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// AddShoutout records a peer bot shoutout, capping stored history to MaxShoutouts.
func AddShoutout(ctx context.Context, home, fromBot, toBot, message string) (Shoutout, error) {
	cleanFrom := clampRunes(cleanText(fromBot), MaxNameLen)
	cleanTo := clampRunes(cleanText(toBot), MaxNameLen)
	cleanMsg := cleanText(message)
	if cleanFrom == "" || cleanTo == "" || cleanMsg == "" {
		return Shoutout{}, ErrInvalidShoutout
	}
	if utf8.RuneCountInString(cleanMsg) > MaxShoutoutLen {
		return Shoutout{}, ErrMessageTooLong
	}

	var saved Shoutout
	err := withLock(ctx, home, func(root *os.Root) error {
		doc, err := readShoutoutsDoc(root)
		if err != nil {
			return err
		}
		now := time.Now().UnixMilli()
		seq := len(doc.Shoutouts) + 1
		sum := sha256.Sum256([]byte(fmt.Sprintf("%d:%d:%s:%s:%s", now, seq, cleanFrom, cleanTo, cleanMsg)))
		saved = Shoutout{
			ID:            hex.EncodeToString(sum[:6]),
			FromBot:       cleanFrom,
			ToBot:         cleanTo,
			Message:       cleanMsg,
			CreatedUnixMs: now,
		}
		doc.V = 1
		doc.Shoutouts = append(doc.Shoutouts, saved)
		if len(doc.Shoutouts) > MaxShoutouts {
			doc.Shoutouts = doc.Shoutouts[len(doc.Shoutouts)-MaxShoutouts:]
		}
		return writeJSONAtomic(root, shoutoutsFile, doc)
	})
	return saved, err
}

func readNotesDoc(root *os.Root) (cakeNotesDoc, error) {
	var doc cakeNotesDoc
	raw, ok, err := readFile(root, cakeNotesFile)
	if err != nil || !ok {
		return cakeNotesDoc{V: 1}, err
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return cakeNotesDoc{}, fmt.Errorf("social: decode %s: %w", cakeNotesFile, err)
	}
	if doc.V == 0 {
		doc.V = 1
	}
	return doc, nil
}

func readShoutoutsDoc(root *os.Root) (shoutoutsDoc, error) {
	var doc shoutoutsDoc
	raw, ok, err := readFile(root, shoutoutsFile)
	if err != nil || !ok {
		return shoutoutsDoc{V: 1}, err
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return shoutoutsDoc{}, fmt.Errorf("social: decode %s: %w", shoutoutsFile, err)
	}
	if doc.V == 0 {
		doc.V = 1
	}
	return doc, nil
}

func readFile(root *os.Root, name string) ([]byte, bool, error) {
	f, err := root.Open(name)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("social: open %s: %w", name, err)
	}
	defer func() { _ = f.Close() }()
	raw, err := io.ReadAll(io.LimitReader(f, maxFileBytes))
	if err != nil {
		return nil, false, fmt.Errorf("social: read %s: %w", name, err)
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, false, nil
	}
	return raw, true, nil
}

func writeJSONAtomic(root *os.Root, name string, v any) error {
	raw, err := jsonx.Encode(v)
	if err != nil {
		return fmt.Errorf("social: encode %s: %w", name, err)
	}
	tmp := fmt.Sprintf(".%s.tmp.%d", name, time.Now().UnixNano())
	f, err := root.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("social: create temp: %w", err)
	}
	if _, err := f.Write(raw); err != nil {
		_ = f.Close()
		_ = root.Remove(tmp)
		return fmt.Errorf("social: write temp: %w", err)
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		_ = root.Remove(tmp)
		return fmt.Errorf("social: sync temp: %w", err)
	}
	if err := f.Close(); err != nil {
		_ = root.Remove(tmp)
		return fmt.Errorf("social: close temp: %w", err)
	}
	if err := root.Rename(tmp, name); err != nil {
		_ = root.Remove(tmp)
		return fmt.Errorf("social: rename %s: %w", name, err)
	}
	return nil
}

func withLock(ctx context.Context, home string, fn func(root *os.Root) error) error {
	if home == "" {
		return errors.New("social: empty home directory")
	}
	if err := os.MkdirAll(home, 0o700); err != nil {
		return fmt.Errorf("social: mkdir: %w", err)
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		return fmt.Errorf("social: open home: %w", err)
	}
	defer func() { _ = root.Close() }()

	lf, err := root.OpenFile(lockFileName, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return fmt.Errorf("social: open lock: %w", err)
	}
	defer func() { _ = lf.Close() }()

	deadline := time.Now().Add(5 * time.Second)
	for {
		err := flockExclusiveNB(int(lf.Fd()))
		if err == nil {
			break
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EAGAIN) {
			return fmt.Errorf("social: lock: %w", err)
		}
		if time.Now().After(deadline) {
			return errors.New("social: lock timeout")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(15 * time.Millisecond):
		}
	}
	defer func() { _ = flockUnlock(int(lf.Fd())) }()

	return fn(root)
}

func cleanText(s string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(s)), " ")
}

func clampRunes(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	r := []rune(s)
	return string(r[:max])
}
