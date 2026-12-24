package ledger

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"llmcake/internal/id"
	"llmcake/internal/jsonx"
)

func TestAppendSeqAndMode(t *testing.T) {
	home := t.TempDir()
	first, err := Append(context.Background(), home, build("thank you"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := Append(context.Background(), home, build("thank you"))
	if err != nil {
		t.Fatal(err)
	}
	if first.Seq != 1 || second.Seq != 2 {
		t.Fatalf("seq %d %d", first.Seq, second.Seq)
	}
	if first.InstallID != second.InstallID {
		t.Fatalf("install %s %s", first.InstallID, second.InstallID)
	}
	if first.ID == second.ID {
		t.Fatal("ids collided")
	}
	assertMode(t, home, 0o700)
	assertMode(t, filepath.Join(home, "install_id"), 0o600)
	assertMode(t, filepath.Join(home, "ledger.jsonl"), 0o600)
	assertMode(t, filepath.Join(home, "ledger.lock"), 0o600)
	sc, err := Read(context.Background(), home)
	if err != nil {
		t.Fatal(err)
	}
	if len(sc.Records) != 2 || sc.Rejected != 0 {
		t.Fatalf("scan %+v", sc)
	}
}

func TestReadDoesNotCreate(t *testing.T) {
	home := filepath.Join(t.TempDir(), "absent")
	sc, err := Read(context.Background(), home)
	if err != nil {
		t.Fatal(err)
	}
	if len(sc.Records) != 0 {
		t.Fatalf("%+v", sc)
	}
	if _, err := os.Stat(home); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("home created: %v", err)
	}
}

func TestTornFirstLine(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, "ledger.jsonl")
	if err := os.WriteFile(path, []byte(`{"v":1`), 0o600); err != nil {
		t.Fatal(err)
	}
	rec, err := Append(context.Background(), home, build("thank you"))
	if err != nil {
		t.Fatal(err)
	}
	if rec.Seq != 1 {
		t.Fatalf("seq %d", rec.Seq)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasSuffix(body, []byte("\n")) {
		t.Fatalf("file %q", body)
	}
	if bytes.Count(body, []byte("\n")) != 1 {
		t.Fatalf("lines %q", body)
	}
	if _, kind := classify(bytes.TrimSuffix(body, []byte("\n"))); kind != lineValid {
		t.Fatalf("not valid %s", body)
	}
}

func TestTornTailKeepsGoodLine(t *testing.T) {
	home := t.TempDir()
	first, err := Append(context.Background(), home, build("thank you"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, "ledger.jsonl")
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte(`{"v":1`)); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	second, err := Append(context.Background(), home, build("thanks"))
	if err != nil {
		t.Fatal(err)
	}
	if second.Seq != 2 {
		t.Fatalf("seq %d", second.Seq)
	}
	sc, err := Read(context.Background(), home)
	if err != nil {
		t.Fatal(err)
	}
	if len(sc.Records) != 2 || sc.Records[0].ID != first.ID {
		t.Fatalf("%+v", sc.Records)
	}
}

func TestReadLeavesTornTail(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, "ledger.jsonl")
	raw := []byte(`{"v":1`)
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	sc, err := Read(context.Background(), home)
	if err != nil {
		t.Fatal(err)
	}
	if sc.Rejected != 1 || len(sc.Records) != 0 {
		t.Fatalf("%+v", sc)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, raw) {
		t.Fatalf("rewritten %q", got)
	}
}

func TestBadInstallIDNotReplaced(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, "install_id")
	if err := os.WriteFile(path, bytes.Repeat([]byte{1}, 15), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Append(context.Background(), home, build("thank you"))
	if err == nil {
		t.Fatal("expected error")
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 15 {
		t.Fatalf("len %d", len(got))
	}
}

func TestInstallIDIsReadBack(t *testing.T) {
	home := t.TempDir()
	want := bytes.Repeat([]byte{0xab}, 16)
	setInstallHook(func(path string) {
		if err := os.WriteFile(path, want, 0o600); err != nil {
			panic(err)
		}
	})
	t.Cleanup(func() { setInstallHook(nil) })
	rec, err := Append(context.Background(), home, build("thank you"))
	if err != nil {
		t.Fatal(err)
	}
	if rec.InstallID != hex.EncodeToString(want) {
		t.Fatalf("install %s", rec.InstallID)
	}
	_, idHex, err := id.Compute(want, rec.Seq, uint64(rec.CreatedUnixMs), rec.Feedback)
	if err != nil {
		t.Fatal(err)
	}
	if rec.ID != idHex {
		t.Fatalf("id %s want %s", rec.ID, idHex)
	}
}

func TestSkippedAndRejected(t *testing.T) {
	home := t.TempDir()
	if _, err := Append(context.Background(), home, build("thank you")); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, "ledger.jsonl")
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.WriteString("{\"v\":2,\"extra\":true}\n{\"v\":1,\"extra\":1}\n{\"v\":1,\"id\":\"0000000000000000000000000000000000000000000000000000000000000000\"}\n")
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	sc, err := Read(context.Background(), home)
	if err != nil {
		t.Fatal(err)
	}
	if len(sc.Records) != 1 || sc.SkippedVersion != 1 || sc.Rejected < 2 {
		t.Fatalf("scan records %d skipped %d rejected %d", len(sc.Records), sc.SkippedVersion, sc.Rejected)
	}
	next, err := Append(context.Background(), home, build("thanks"))
	if err != nil {
		t.Fatal(err)
	}
	if next.Seq != 2 {
		t.Fatalf("seq %d", next.Seq)
	}
}

func TestQuoteFeedbackLine(t *testing.T) {
	home := t.TempDir()
	rec, err := Append(context.Background(), home, build(`say "thank you"`))
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(home, "ledger.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	want, err := jsonx.Encode(rec)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(body, want) {
		t.Fatalf("file %s\nwant %s", body, want)
	}
	if !bytes.Contains(body, []byte(`"feedback":"say \"thank you\""`)) {
		t.Fatalf("feedback %s", body)
	}
}

func TestLedgerBusy(t *testing.T) {
	if os.Getenv("LLMCAKE_HOLD_LOCK") == "1" {
		home := os.Getenv("LLMCAKE_HOLD_HOME")
		f, err := os.OpenFile(filepath.Join(home, "ledger.lock"), os.O_RDWR|os.O_CREATE, 0o600)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err := holdLockBlocking(f); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err := os.WriteFile(filepath.Join(home, "ready"), []byte("1"), 0o600); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		time.Sleep(3 * time.Second)
		os.Exit(0)
	}
	home := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.run=^TestLedgerBusy$", "-test.count=1")
	cmd.Env = append(os.Environ(), "LLMCAKE_HOLD_LOCK=1", "LLMCAKE_HOLD_HOME="+home)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	}()
	ready := filepath.Join(home, "ready")
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if _, err := os.Stat(ready); err != nil {
		t.Fatal("child did not take the lock")
	}
	start := time.Now()
	_, err := Append(context.Background(), home, build("thank you"))
	if !errors.Is(err, ErrBusy) {
		t.Fatalf("err %v after %s", err, time.Since(start))
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Fatalf("busy returned in %s", time.Since(start))
	}
}

func build(feedback string) func([]byte, uint64) (Record, error) {
	return func(install []byte, seq uint64) (Record, error) {
		const ms = 1700000000000
		_, hexID, err := id.Compute(install, seq, ms, feedback)
		if err != nil {
			return Record{}, err
		}
		return Record{
			V:             1,
			ID:            hexID,
			InstallID:     hex.EncodeToString(install),
			Seq:           seq,
			CreatedUnixMs: ms,
			Feedback:      feedback,
			CakeID:        "sachertorte",
			CakeName:      "Sachertorte",
			Size:          "slice",
			CatalogSHA256: "abababababababababababababababababababababababababababababababab",
		}, nil
	}
}

func assertMode(t *testing.T, path string, mode os.FileMode) {
	t.Helper()
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != mode {
		t.Fatalf("%s mode %o want %o", path, st.Mode().Perm(), mode)
	}
}
