package catalog

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"

	"llmcake/internal/jsonx"
)

// ErrExists means this install already has that cake id.
var ErrExists = errors.New("catalog: exists")

// ErrLimit means this install has reached MaxCustomCakes.
var ErrLimit = errors.New("catalog: limit reached")

// MaxCustomCakes caps custom cakes stored per install.
const MaxCustomCakes = 128

const customDir = "custom-cakes"

// SaveCustom writes one cake under home. The id must be new in that directory.
func SaveCustom(home string, c Cake) error {
	if err := Validate(&c); err != nil {
		return err
	}
	if err := os.MkdirAll(home, 0o700); err != nil {
		return fmt.Errorf("catalog: home: %w", err)
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		return fmt.Errorf("catalog: home: %w", err)
	}
	defer root.Close()
	if err := root.Mkdir(customDir, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("catalog: custom dir: %w", err)
	}
	count, err := countCustom(root)
	if err != nil {
		return err
	}
	if count >= MaxCustomCakes {
		return fmt.Errorf("catalog: limit %d: %w", MaxCustomCakes, ErrLimit)
	}
	body, err := jsonx.Encode(c)
	if err != nil {
		return fmt.Errorf("catalog: encode cake: %w", err)
	}
	name := customDir + "/" + c.ID + ".json"
	f, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("catalog: cake %q: %w", c.ID, ErrExists)
		}
		return fmt.Errorf("catalog: cake %q: %w", c.ID, err)
	}
	_, werr := f.Write(body)
	cerr := f.Close()
	if werr != nil || cerr != nil {
		_ = root.Remove(name)
		return fmt.Errorf("catalog: cake %q: %w", c.ID, errors.Join(werr, cerr))
	}
	return nil
}

func countCustom(root *os.Root) (int, error) {
	dir, err := root.Open(customDir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return 0, nil
		}
		return 0, fmt.Errorf("catalog: custom dir: %w", err)
	}
	defer dir.Close()
	entries, err := dir.ReadDir(0)
	if err != nil {
		return 0, fmt.Errorf("catalog: custom dir: %w", err)
	}
	n := 0
	for _, ent := range entries {
		if !ent.IsDir() && strings.HasSuffix(ent.Name(), ".json") {
			n++
		}
	}
	return n, nil
}

// WriteCustomSVG stores the rendered sticker next to the cake record.
func WriteCustomSVG(home, id string, body []byte) error {
	if !ValidID(id) {
		return fmt.Errorf("catalog: id %q", id)
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		return fmt.Errorf("catalog: home: %w", err)
	}
	defer root.Close()
	name := customDir + "/" + id + ".svg"
	f, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("catalog: svg %q: %w", id, err)
	}
	_, werr := f.Write(body)
	cerr := f.Close()
	if werr != nil || cerr != nil {
		return fmt.Errorf("catalog: svg %q: %w", id, errors.Join(werr, cerr))
	}
	return nil
}

// LoadCustom reads cakes this install added. A missing directory is an empty list.
func LoadCustom(home string) ([]Cake, error) {
	if home == "" {
		return nil, nil
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("catalog: home: %w", err)
	}
	defer root.Close()
	dir, err := root.Open(customDir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("catalog: custom dir: %w", err)
	}
	defer dir.Close()
	entries, err := dir.ReadDir(0)
	if err != nil {
		return nil, fmt.Errorf("catalog: custom dir: %w", err)
	}
	var out []Cake
	for _, ent := range entries {
		if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".json") {
			continue
		}
		f, err := root.Open(customDir + "/" + ent.Name())
		if err != nil {
			return nil, fmt.Errorf("catalog: custom cake: %w", err)
		}
		body, rerr := io.ReadAll(io.LimitReader(f, 8192))
		cerr := f.Close()
		if rerr != nil || cerr != nil {
			return nil, fmt.Errorf("catalog: custom cake: %w", errors.Join(rerr, cerr))
		}
		dec := json.NewDecoder(bytes.NewReader(body))
		dec.DisallowUnknownFields()
		var c Cake
		if err := dec.Decode(&c); err != nil || dec.More() {
			continue
		}
		if err := Validate(&c); err != nil {
			continue
		}
		out = append(out, c)
	}
	return out, nil
}

// FindCustom returns one saved cake.
func FindCustom(home, id string) (Cake, bool, error) {
	cakes, err := LoadCustom(home)
	if err != nil {
		return Cake{}, false, err
	}
	for _, c := range cakes {
		if c.ID == id {
			return c, true, nil
		}
	}
	return Cake{}, false, nil
}
