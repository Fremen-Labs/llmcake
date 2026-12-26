// Package bowl tracks verified-work ingredients in the agent's Mixing Bowl
// and bakes them into Daily Slices once enough verified work accumulates.
package bowl

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"

	"llmcake/internal/jsonx"
)

const (
	// BakeThreshold is the minimum ingredient points needed to bake a Daily Slice.
	BakeThreshold = 3
	// GoldPointsThreshold is the point count that upgrades a slice to gold-frosted.
	GoldPointsThreshold = 5
	// MaxIngredients caps persisted bowl history so bowl.json stays bounded.
	MaxIngredients = 32
	maxGateLen     = 48
	maxNoteLen     = 120
)

// Sentinel errors returned by bowl operations.
var (
	ErrUnverified  = errors.New("bowl: unverified")
	ErrRunawayLoop = errors.New("bowl: runaway loop")
	ErrInvalidTier = errors.New("bowl: invalid tier")
	ErrInvalidGate = errors.New("bowl: invalid gate")
	ErrNotReady    = errors.New("bowl: not ready")
	ErrBusy        = errors.New("bowl: busy")
)

var bowlMu sync.Mutex

// AddRequest describes one verified-work ingredient drop.
type AddRequest struct {
	Tier      string
	Gate      string
	Verified  bool
	Efficient bool
	Looped    bool
	Note      string
}

// Ingredient is one persisted verified-work drop in the Mixing Bowl.
type Ingredient struct {
	ID            string `json:"id"`
	Tier          string `json:"tier"`
	Ingredient    string `json:"ingredient"`
	Points        int    `json:"points"`
	Gate          string `json:"gate"`
	Efficient     bool   `json:"efficient"`
	Note          string `json:"note,omitempty"`
	CreatedUnixMs int64  `json:"created_unix_ms"`
}

// Counts tallies ingredient drops by type.
type Counts struct {
	Flour     int `json:"flour"`
	SugarEggs int `json:"sugar_eggs"`
	Frosting  int `json:"frosting"`
}

// State is the collapsed Mixing Bowl snapshot.
type State struct {
	Ingredients   []Ingredient `json:"ingredients"`
	Counts        Counts       `json:"counts"`
	Points        int          `json:"points"`
	BakeThreshold int          `json:"bake_threshold"`
	ReadyToBake   bool         `json:"ready_to_bake"`
	GoldenCandle  bool         `json:"golden_candle"`
	SliceQuality  string       `json:"slice_quality"`
}

type fileDoc struct {
	V           int          `json:"v"`
	Seq         uint64       `json:"seq"`
	Ingredients []Ingredient `json:"ingredients"`
}

// Load reads bowl.json. A missing file returns an empty Mixing Bowl.
func Load(home string) (State, error) {
	if home == "" {
		return collapse(fileDoc{V: 1}), nil
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return collapse(fileDoc{V: 1}), nil
		}
		return State{}, fmt.Errorf("bowl: home: %w", err)
	}
	defer root.Close()
	doc, err := readDoc(root)
	if err != nil {
		return State{}, err
	}
	return collapse(doc), nil
}

// AddIngredient validates verification and anti-looping rules, then appends
// one ingredient drop to bowl.json atomically.
func AddIngredient(ctx context.Context, home string, req AddRequest, now time.Time) (State, error) {
	if err := ctx.Err(); err != nil {
		return State{}, fmt.Errorf("bowl: %w", err)
	}
	if req.Looped {
		return State{}, fmt.Errorf("%w", ErrRunawayLoop)
	}
	if !req.Verified {
		return State{}, fmt.Errorf("%w", ErrUnverified)
	}
	tier := strings.ToLower(strings.TrimSpace(req.Tier))
	ingName, pts, ok := tierSpec(tier)
	if !ok {
		return State{}, fmt.Errorf("%w", ErrInvalidTier)
	}
	gate, err := sanitizeText(req.Gate, maxGateLen)
	if err != nil {
		return State{}, fmt.Errorf("%w", ErrInvalidGate)
	}
	if gate == "" {
		gate = "tests-green"
	}
	note, err := sanitizeText(req.Note, maxNoteLen)
	if err != nil {
		note = ""
	}
	if home == "" {
		return State{}, fmt.Errorf("bowl: empty home")
	}
	if now.IsZero() {
		now = time.Now()
	}
	ms := now.UnixMilli()
	if ms < 0 {
		ms = 0
	}

	return withLockedDoc(ctx, home, func(doc *fileDoc) error {
		doc.Seq++
		entry := Ingredient{
			ID:            "ing-" + strconv.FormatUint(doc.Seq, 10),
			Tier:          tier,
			Ingredient:    ingName,
			Points:        pts,
			Gate:          gate,
			Efficient:     req.Efficient,
			Note:          note,
			CreatedUnixMs: ms,
		}
		doc.Ingredients = append(doc.Ingredients, entry)
		if len(doc.Ingredients) > MaxIngredients {
			doc.Ingredients = doc.Ingredients[len(doc.Ingredients)-MaxIngredients:]
		}
		return nil
	})
}

// Bake checks that the bowl has reached BakeThreshold, invokes awardFn inside
// the exclusive lock, and resets the bowl only if awardFn succeeds.
func Bake(ctx context.Context, home string, awardFn func(quality string, points int, golden bool) error) (baked State, after State, err error) {
	if err := ctx.Err(); err != nil {
		return State{}, State{}, fmt.Errorf("bowl: %w", err)
	}
	if home == "" {
		return State{}, State{}, fmt.Errorf("bowl: empty home")
	}
	if awardFn == nil {
		return State{}, State{}, fmt.Errorf("bowl: nil award function")
	}

	var pre State
	post, err := withLockedDoc(ctx, home, func(doc *fileDoc) error {
		st := collapse(*doc)
		if !st.ReadyToBake {
			return fmt.Errorf("%w", ErrNotReady)
		}
		if err := awardFn(st.SliceQuality, st.Points, st.GoldenCandle); err != nil {
			return err
		}
		pre = st
		doc.Ingredients = []Ingredient{}
		return nil
	})
	if err != nil {
		return State{}, State{}, err
	}
	return pre, post, nil
}

func tierSpec(tier string) (ingredient string, points int, ok bool) {
	switch tier {
	case "light":
		return "flour", 1, true
	case "medium":
		return "sugar_eggs", 2, true
	case "complex":
		return "frosting", 3, true
	default:
		return "", 0, false
	}
}

func sanitizeText(raw string, maxLen int) (string, error) {
	s := strings.TrimSpace(raw)
	if len(s) > maxLen {
		return "", errors.New("too long")
	}
	for _, r := range s {
		if unicode.IsControl(r) {
			return "", errors.New("control char")
		}
	}
	return s, nil
}

func collapse(doc fileDoc) State {
	ings := make([]Ingredient, 0, len(doc.Ingredients))
	var counts Counts
	points := 0
	golden := false
	for _, ing := range doc.Ingredients {
		name, pts, ok := tierSpec(ing.Tier)
		if !ok {
			continue
		}
		ing.Ingredient = name
		ing.Points = pts
		ings = append(ings, ing)
		points += pts
		switch name {
		case "flour":
			counts.Flour++
		case "sugar_eggs":
			counts.SugarEggs++
		case "frosting":
			counts.Frosting++
			golden = true
		}
		if ing.Efficient {
			golden = true
		}
	}
	if points >= GoldPointsThreshold {
		golden = true
	}
	quality := "light"
	if golden {
		quality = "gold-frosted"
	} else if points >= BakeThreshold {
		quality = "solid"
	}
	return State{
		Ingredients:   ings,
		Counts:        counts,
		Points:        points,
		BakeThreshold: BakeThreshold,
		ReadyToBake:   points >= BakeThreshold,
		GoldenCandle:  golden,
		SliceQuality:  quality,
	}
}

func withLockedDoc(ctx context.Context, home string, mutate func(doc *fileDoc) error) (State, error) {
	bowlMu.Lock()
	defer bowlMu.Unlock()

	if err := os.MkdirAll(home, 0o700); err != nil {
		return State{}, fmt.Errorf("bowl: home: %w", err)
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		return State{}, fmt.Errorf("bowl: home: %w", err)
	}
	defer root.Close()
	lf, err := root.OpenFile("bowl.lock", os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return State{}, fmt.Errorf("bowl: lock: %w", err)
	}
	defer lf.Close()
	if err := lf.Chmod(0o600); err != nil {
		return State{}, fmt.Errorf("bowl: lock chmod: %w", err)
	}
	if err := lockExclusive(ctx, lf); err != nil {
		return State{}, err
	}
	defer func() { _ = flockUnlock(int(lf.Fd())) }()

	doc, err := readDoc(root)
	if err != nil {
		return State{}, err
	}
	if err := mutate(&doc); err != nil {
		return State{}, err
	}
	doc.V = 1
	body, err := jsonx.Encode(doc)
	if err != nil {
		return State{}, err
	}
	tmp, err := root.OpenFile("bowl.json.tmp", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return State{}, fmt.Errorf("bowl: write: %w", err)
	}
	_, werr := tmp.Write(body)
	cerr := tmp.Close()
	if werr != nil || cerr != nil {
		_ = root.Remove("bowl.json.tmp")
		return State{}, fmt.Errorf("bowl: write: %w", errors.Join(werr, cerr))
	}
	if err := root.Rename("bowl.json.tmp", "bowl.json"); err != nil {
		return State{}, fmt.Errorf("bowl: write: %w", err)
	}
	return collapse(doc), nil
}

func readDoc(root *os.Root) (fileDoc, error) {
	f, err := root.Open("bowl.json")
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return fileDoc{V: 1}, nil
		}
		return fileDoc{}, fmt.Errorf("bowl: read: %w", err)
	}
	defer f.Close()
	body, err := io.ReadAll(io.LimitReader(f, 1<<20))
	if err != nil {
		return fileDoc{}, fmt.Errorf("bowl: read: %w", err)
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return fileDoc{V: 1}, nil
	}
	var doc fileDoc
	if err := json.Unmarshal(body, &doc); err != nil {
		return fileDoc{}, fmt.Errorf("bowl: decode: %w", err)
	}
	return doc, nil
}

func lockExclusive(ctx context.Context, f *os.File) error {
	sleeps := [...]time.Duration{20 * time.Millisecond, 40 * time.Millisecond, 80 * time.Millisecond, 160 * time.Millisecond, 200 * time.Millisecond}
	for attempt := 0; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("bowl: lock: %w", err)
		}
		err := flockExclusiveNB(int(f.Fd()))
		if err == nil {
			return nil
		}
		if !errors.Is(err, syscall.EAGAIN) && !errors.Is(err, syscall.EWOULDBLOCK) {
			return fmt.Errorf("bowl: lock: %w", err)
		}
		if attempt >= len(sleeps) {
			return fmt.Errorf("%w", ErrBusy)
		}
		timer := time.NewTimer(sleeps[attempt])
		select {
		case <-ctx.Done():
			timer.Stop()
			return fmt.Errorf("bowl: lock: %w", ctx.Err())
		case <-timer.C:
		}
	}
}
