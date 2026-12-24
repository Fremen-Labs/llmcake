package gear

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"syscall"
	"time"

	"llmcake/internal/jsonx"
)

// ErrUnknown is an id not in the catalog.
var ErrUnknown = errors.New("gear: unknown")

// ErrInsufficient means the install does not have enough awarded slices.
var ErrInsufficient = errors.New("gear: insufficient")

// ErrInvalid is a request that cannot be applied.
var ErrInvalid = errors.New("gear: invalid")

// ErrBusy is a lock that was not acquired.
var ErrBusy = errors.New("gear busy")

type fileDoc struct {
	V    int   `json:"v"`
	Buys []buy `json:"buys"`
}

type buy struct {
	ID       string `json:"id"`
	Price    int    `json:"price"`
	Equipped bool   `json:"equipped"`
}

// State is the collapsed shop for one install.
type State struct {
	Owned    map[string]bool
	Equipped map[string]bool
	Spent    int
}

// Load reads gear.json. A missing file is an empty shop.
func Load(home string) (State, error) {
	st := emptyState()
	if home == "" {
		return st, nil
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return st, nil
		}
		return State{}, fmt.Errorf("gear: home: %w", err)
	}
	defer root.Close()
	doc, err := readDoc(root)
	if err != nil {
		return State{}, err
	}
	return collapse(doc), nil
}

// Apply purchases or toggles equip. slices is the award count. The catalog price is used.
func Apply(ctx context.Context, home, id string, equip bool, slices int) (State, error) {
	if err := ctx.Err(); err != nil {
		return State{}, fmt.Errorf("gear: %w", err)
	}
	item, err := Lookup(id)
	if err != nil {
		return State{}, fmt.Errorf("%w", ErrUnknown)
	}
	if home == "" {
		return State{}, fmt.Errorf("gear: empty home")
	}
	if err := os.MkdirAll(home, 0o700); err != nil {
		return State{}, fmt.Errorf("gear: home: %w", err)
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		return State{}, fmt.Errorf("gear: home: %w", err)
	}
	defer root.Close()
	lf, err := root.OpenFile("gear.lock", os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return State{}, fmt.Errorf("gear: lock: %w", err)
	}
	defer lf.Close()
	if err := lf.Chmod(0o600); err != nil {
		return State{}, fmt.Errorf("gear: lock chmod: %w", err)
	}
	if err := lockExclusive(ctx, lf); err != nil {
		return State{}, err
	}
	defer func() { _ = flockUnlock(int(lf.Fd())) }()

	doc, err := readDoc(root)
	if err != nil {
		return State{}, err
	}
	st := collapse(doc)
	owned := st.Owned[id]
	if !owned {
		if !equip {
			return State{}, fmt.Errorf("%w", ErrInvalid)
		}
		if slices-st.Spent < item.Price {
			return State{}, fmt.Errorf("%w", ErrInsufficient)
		}
		doc.Buys = append(doc.Buys, buy{ID: id, Price: item.Price, Equipped: true})
	} else {
		doc.Buys = append(doc.Buys, buy{ID: id, Price: 0, Equipped: equip})
	}
	doc.V = 1
	body, err := jsonx.Encode(doc)
	if err != nil {
		return State{}, err
	}
	tmp, err := root.OpenFile("gear.json.tmp", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return State{}, fmt.Errorf("gear: write: %w", err)
	}
	_, werr := tmp.Write(body)
	cerr := tmp.Close()
	if werr != nil || cerr != nil {
		_ = root.Remove("gear.json.tmp")
		return State{}, fmt.Errorf("gear: write: %w", errors.Join(werr, cerr))
	}
	if err := root.Rename("gear.json.tmp", "gear.json"); err != nil {
		return State{}, fmt.Errorf("gear: write: %w", err)
	}
	return collapse(doc), nil
}

func emptyState() State {
	return State{Owned: map[string]bool{}, Equipped: map[string]bool{}}
}

func readDoc(root *os.Root) (fileDoc, error) {
	f, err := root.Open("gear.json")
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return fileDoc{V: 1}, nil
		}
		return fileDoc{}, fmt.Errorf("gear: read: %w", err)
	}
	defer f.Close()
	body, err := io.ReadAll(io.LimitReader(f, 1<<20))
	if err != nil {
		return fileDoc{}, fmt.Errorf("gear: read: %w", err)
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return fileDoc{V: 1}, nil
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	var doc fileDoc
	if err := dec.Decode(&doc); err != nil {
		return fileDoc{}, fmt.Errorf("gear: decode: %w", err)
	}
	return doc, nil
}

func collapse(doc fileDoc) State {
	st := emptyState()
	first := map[string]int{}
	for _, b := range doc.Buys {
		if _, err := Lookup(b.ID); err != nil {
			continue
		}
		if _, ok := first[b.ID]; !ok {
			first[b.ID] = b.Price
			st.Spent += b.Price
		}
		st.Owned[b.ID] = true
		st.Equipped[b.ID] = b.Equipped
	}
	return st
}

func lockExclusive(ctx context.Context, f *os.File) error {
	sleeps := [...]time.Duration{20 * time.Millisecond, 40 * time.Millisecond, 80 * time.Millisecond, 160 * time.Millisecond, 200 * time.Millisecond}
	for attempt := 0; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("gear: lock: %w", err)
		}
		err := flockExclusiveNB(int(f.Fd()))
		if err == nil {
			return nil
		}
		if !errors.Is(err, syscall.EAGAIN) && !errors.Is(err, syscall.EWOULDBLOCK) {
			return fmt.Errorf("gear: lock: %w", err)
		}
		if attempt >= len(sleeps) {
			return fmt.Errorf("%w", ErrBusy)
		}
		timer := time.NewTimer(sleeps[attempt])
		select {
		case <-ctx.Done():
			timer.Stop()
			return fmt.Errorf("gear: lock: %w", ctx.Err())
		case <-timer.C:
		}
	}
}
