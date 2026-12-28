package ledger

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"time"

	"llmcake/internal/jsonx"
)

// Append creates the home directory, takes the ledger lock, repairs a torn tail,
// loads or creates the install id, and appends one record. build runs only while
// the lock is held. A refusal must not call Append. ctx is honored until the lock
// is held; after that the line is synced even if ctx ends.
func Append(ctx context.Context, home string, build func(install []byte, seq uint64) (Record, error)) (rec Record, err error) {
	if err = ctx.Err(); err != nil {
		return Record{}, fmt.Errorf("claim: %w", err)
	}
	if err = os.MkdirAll(home, 0o700); err != nil {
		return Record{}, fmt.Errorf("claim: home: %w", err)
	}
	if err = os.Chmod(home, 0o700); err != nil { // #nosec G302 -- directory mode; 0600 drops the search bit
		return Record{}, fmt.Errorf("claim: home chmod: %w", err)
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		return Record{}, fmt.Errorf("claim: home: %w", err)
	}
	defer root.Close()
	lf, err := openRootFile(root, "ledger.lock", os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return Record{}, fmt.Errorf("claim: ledger lock: %w", err)
	}
	defer lf.Close()
	if err = lf.Chmod(0o600); err != nil {
		return Record{}, fmt.Errorf("claim: ledger lock chmod: %w", err)
	}
	if err = lockExclusive(ctx, lf); err != nil {
		return Record{}, err
	}
	defer func() {
		if uerr := unlock(lf); uerr != nil && err == nil {
			err = fmt.Errorf("claim: ledger unlock: %w", uerr)
		}
	}()

	install, err := loadInstallID(root, home)
	if err != nil {
		return Record{}, err
	}
	f, err := openLedger(root)
	if err != nil {
		return Record{}, err
	}
	defer f.Close()
	if err = repairTorn(f); err != nil {
		return Record{}, err
	}
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		return Record{}, fmt.Errorf("claim: ledger: %w", err)
	}
	body, err := io.ReadAll(f)
	if err != nil {
		return Record{}, fmt.Errorf("claim: ledger: %w", err)
	}
	max, err := maxSeq(body, install)
	if err != nil {
		return Record{}, err
	}
	if max == ^uint64(0) {
		return Record{}, fmt.Errorf("claim: seq overflow")
	}
	rec, err = build(install, max+1)
	if err != nil {
		return Record{}, fmt.Errorf("claim: record: %w", err)
	}
	rec.V = 1
	line, err := jsonx.Encode(rec)
	if err != nil {
		return Record{}, fmt.Errorf("claim: encode ledger: %w", err)
	}
	if !bytes.HasSuffix(line, []byte("\n")) || bytes.HasSuffix(line, []byte("\n\n")) {
		return Record{}, fmt.Errorf("claim: encode ledger: newline")
	}
	if _, kind := classify(line[:len(line)-1]); kind != lineValid {
		return Record{}, fmt.Errorf("claim: record failed verification")
	}
	if _, err = f.Seek(0, io.SeekEnd); err != nil {
		return Record{}, fmt.Errorf("claim: append ledger: %w", err)
	}
	if _, err = f.Write(line); err != nil {
		return Record{}, fmt.Errorf("claim: append ledger: %w", err)
	}
	if err = f.Sync(); err != nil {
		return Record{}, fmt.Errorf("claim: append ledger: %w", err)
	}
	return rec, nil
}

// AppendMany appends n records under one lock and syncs once. n must be positive.
func AppendMany(ctx context.Context, home string, n int, build func(install []byte, seq uint64) (Record, error)) (last Record, err error) {
	if n < 1 {
		return Record{}, fmt.Errorf("claim: append count")
	}
	if err = ctx.Err(); err != nil {
		return Record{}, fmt.Errorf("claim: %w", err)
	}
	if err = os.MkdirAll(home, 0o700); err != nil {
		return Record{}, fmt.Errorf("claim: home: %w", err)
	}
	if err = os.Chmod(home, 0o700); err != nil { // #nosec G302 -- directory mode; 0600 drops the search bit
		return Record{}, fmt.Errorf("claim: home chmod: %w", err)
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		return Record{}, fmt.Errorf("claim: home: %w", err)
	}
	defer root.Close()
	lf, err := openRootFile(root, "ledger.lock", os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return Record{}, fmt.Errorf("claim: ledger lock: %w", err)
	}
	defer lf.Close()
	if err = lf.Chmod(0o600); err != nil {
		return Record{}, fmt.Errorf("claim: ledger lock chmod: %w", err)
	}
	if err = lockExclusive(ctx, lf); err != nil {
		return Record{}, err
	}
	defer func() {
		if uerr := unlock(lf); uerr != nil && err == nil {
			err = fmt.Errorf("claim: ledger unlock: %w", uerr)
		}
	}()

	install, err := loadInstallID(root, home)
	if err != nil {
		return Record{}, err
	}
	f, err := openLedger(root)
	if err != nil {
		return Record{}, err
	}
	defer f.Close()
	if err = repairTorn(f); err != nil {
		return Record{}, err
	}
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		return Record{}, fmt.Errorf("claim: ledger: %w", err)
	}
	body, err := io.ReadAll(f)
	if err != nil {
		return Record{}, fmt.Errorf("claim: ledger: %w", err)
	}
	max, err := maxSeq(body, install)
	if err != nil {
		return Record{}, err
	}
	if _, err = f.Seek(0, io.SeekEnd); err != nil {
		return Record{}, fmt.Errorf("claim: append ledger: %w", err)
	}
	for i := 0; i < n; i++ {
		if max == ^uint64(0) {
			return Record{}, fmt.Errorf("claim: seq overflow")
		}
		max++
		rec, berr := build(install, max)
		if berr != nil {
			return Record{}, fmt.Errorf("claim: record: %w", berr)
		}
		rec.V = 1
		line, eerr := jsonx.Encode(rec)
		if eerr != nil {
			return Record{}, fmt.Errorf("claim: encode ledger: %w", eerr)
		}
		if !bytes.HasSuffix(line, []byte("\n")) || bytes.HasSuffix(line, []byte("\n\n")) {
			return Record{}, fmt.Errorf("claim: encode ledger: newline")
		}
		if _, kind := classify(line[:len(line)-1]); kind != lineValid {
			return Record{}, fmt.Errorf("claim: record failed verification")
		}
		if _, err = f.Write(line); err != nil {
			return Record{}, fmt.Errorf("claim: append ledger: %w", err)
		}
		last = rec
	}
	if err = f.Sync(); err != nil {
		return Record{}, fmt.Errorf("claim: append ledger: %w", err)
	}
	return last, nil
}

// Read scans the ledger without creating files and without repairing a torn tail.
// A torn last line is rejected for this read. The next award truncates it.
func Read(ctx context.Context, home string) (Scan, error) {
	if err := ctx.Err(); err != nil {
		return Scan{}, fmt.Errorf("ledger: read: %w", err)
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return Scan{Records: []Record{}}, nil
		}
		return Scan{}, fmt.Errorf("ledger: read: %w", err)
	}
	defer root.Close()
	f, err := root.Open("ledger.jsonl")
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return Scan{Records: []Record{}}, nil
		}
		return Scan{}, fmt.Errorf("ledger: read: %w", err)
	}
	defer f.Close()
	b, err := io.ReadAll(f)
	if err != nil {
		return Scan{}, fmt.Errorf("ledger: read: %w", err)
	}
	return parseLedger(b), nil
}

func openLedger(root *os.Root) (*os.File, error) {
	f, err := openRootFile(root, "ledger.jsonl", os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, fmt.Errorf("claim: ledger: %w", err)
	}
	if err := f.Chmod(0o600); err != nil {
		cerr := f.Close()
		return nil, fmt.Errorf("claim: ledger chmod: %w", errors.Join(err, cerr))
	}
	return f, nil
}

// repairTorn truncates a file that does not end in a newline.
// No newline at all, including a first line of {"v":1, becomes an empty file.
func repairTorn(f *os.File) error {
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("claim: ledger repair: %w", err)
	}
	b, err := io.ReadAll(f)
	if err != nil {
		return fmt.Errorf("claim: ledger repair: %w", err)
	}
	if len(b) == 0 || b[len(b)-1] == '\n' {
		return nil
	}
	cut := bytes.LastIndexByte(b, '\n')
	var n int64
	if cut >= 0 {
		n = int64(cut + 1)
	}
	if err := f.Truncate(n); err != nil {
		return fmt.Errorf("claim: ledger repair: %w", err)
	}
	return nil
}

// openRootFile retries a create. On Darwin, openat(O_NOFOLLOW|O_CREATE) can
// return ENOENT when two processes create the same name at once.
func openRootFile(root *os.Root, name string, flag int, perm os.FileMode) (*os.File, error) {
	var err error
	for i := 0; i < 8; i++ {
		var f *os.File
		f, err = root.OpenFile(name, flag, perm)
		if err == nil || flag&os.O_CREATE == 0 || !errors.Is(err, fs.ErrNotExist) {
			return f, err
		}
		time.Sleep(time.Millisecond)
	}
	return nil, err
}
