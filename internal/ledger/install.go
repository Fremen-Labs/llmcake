package ledger

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
)

var (
	hookMu           sync.Mutex
	afterInstallSync func(path string)
)

// setInstallHook runs after a new install id is synced and before it is read back.
// Tests use it to prove the claim hashes the bytes that were read.
func setInstallHook(fn func(string)) {
	hookMu.Lock()
	afterInstallSync = fn
	hookMu.Unlock()
}

func loadInstallID(root *os.Root, home string) ([]byte, error) {
	f, err := openRootFile(root, "install_id", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			return readInstallID(root)
		}
		return nil, fmt.Errorf("claim: install id: %w", err)
	}
	buf := make([]byte, 16)
	if _, err = rand.Read(buf); err != nil {
		return abortInstall(f, root, err)
	}
	if _, err = f.Write(buf); err != nil {
		return abortInstall(f, root, err)
	}
	if err = f.Chmod(0o600); err != nil {
		return abortInstall(f, root, err)
	}
	if err = f.Sync(); err != nil {
		return abortInstall(f, root, err)
	}
	if err = f.Close(); err != nil {
		return nil, fmt.Errorf("claim: install id: %w", err)
	}
	hookMu.Lock()
	hook := afterInstallSync
	hookMu.Unlock()
	if hook != nil {
		hook(filepath.Join(home, "install_id"))
	}
	return readInstallID(root)
}

func abortInstall(f *os.File, root *os.Root, err error) ([]byte, error) {
	cerr := f.Close()
	rerr := root.Remove("install_id")
	return nil, fmt.Errorf("claim: install id: %w", errors.Join(err, cerr, rerr))
}

func readInstallID(root *os.Root) ([]byte, error) {
	st, err := root.Stat("install_id")
	if err != nil {
		return nil, fmt.Errorf("claim: install id: %w", err)
	}
	if st.Size() != 16 {
		return nil, fmt.Errorf("claim: install id: length %d", st.Size())
	}
	if err := root.Chmod("install_id", 0o600); err != nil {
		return nil, fmt.Errorf("claim: install id chmod: %w", err)
	}
	f, err := root.Open("install_id")
	if err != nil {
		return nil, fmt.Errorf("claim: install id: %w", err)
	}
	defer f.Close()
	buf := make([]byte, 16)
	if _, err := io.ReadFull(f, buf); err != nil {
		return nil, fmt.Errorf("claim: install id: %w", err)
	}
	return buf, nil
}
