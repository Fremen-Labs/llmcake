package engine

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"llmcake/data"
	"llmcake/internal/catalog"
	"llmcake/internal/id"
	"llmcake/internal/ledger"
	"llmcake/internal/pick"
	"llmcake/internal/positive"
)

func TestClaimAwardsAndRefuses(t *testing.T) {
	home := t.TempDir()
	eng := newEngine(t, home)
	res, err := eng.Claim(context.Background(), "thank you")
	if err != nil {
		t.Fatal(err)
	}
	if res.Seq != 1 || res.FeedbackNorm != "thank you" || res.SizeLabel == "" {
		t.Fatalf("%+v", res)
	}
	raw, err := os.ReadFile(filepath.Join(home, "install_id"))
	if err != nil {
		t.Fatal(err)
	}
	_, got, err := id.Compute(raw, res.Seq, uint64(res.CreatedUnixMs), res.FeedbackNorm)
	if err != nil {
		t.Fatal(err)
	}
	if got != res.ID {
		t.Fatalf("id %s want %s", res.ID, got)
	}
	dec, err := hex.DecodeString(res.ID)
	if err != nil {
		t.Fatal(err)
	}
	var digest [32]byte
	copy(digest[:], dec)
	idx, err := pick.CakeIndex(digest, len(eng.Catalog().Cakes))
	if err != nil {
		t.Fatal(err)
	}
	cake := eng.Catalog().Cakes[idx]
	if res.CakeID != cake.ID || res.CakeName != cake.Name || res.Size != pick.Size(digest) {
		t.Fatalf("pick %+v cake %s size %s", res, cake.ID, pick.Size(digest))
	}
	if res.Description != cake.Description || res.Origin != cake.Origin {
		t.Fatalf("join %+v", res)
	}
	// Advance past anti-gaming dedupe/cooldown window for the second sequential ledger check.
	eng.SetClock(func() time.Time { return time.Now().Add(25 * time.Minute) })
	second, err := eng.Claim(context.Background(), "Thank you!")
	if err != nil {
		t.Fatal(err)
	}
	if second.Seq != 2 || second.FeedbackNorm != "thank you!" {
		t.Fatalf("%+v", second)
	}
}

func TestUnkindCreatesNothing(t *testing.T) {
	home := filepath.Join(t.TempDir(), "missing")
	eng := newEngine(t, home)
	_, err := eng.Claim(context.Background(), "thank you idiot")
	var nc *NoCakeError
	if !errors.As(err, &nc) || nc.Reason != "not-kind" {
		t.Fatalf("%v", err)
	}
	if _, err := os.Stat(home); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("home created: %v", err)
	}
}

func TestRefusalCreatesNothing(t *testing.T) {
	home := filepath.Join(t.TempDir(), "missing")
	eng := newEngine(t, home)
	_, err := eng.Claim(context.Background(), "not thank you")
	var nc *NoCakeError
	if !errors.As(err, &nc) || nc.Reason != "negated" {
		t.Fatalf("%v", err)
	}
	if _, err := os.Stat(home); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("home created: %v", err)
	}
	parent := t.TempDir()
	eng = newEngine(t, parent)
	if _, err := eng.Claim(context.Background(), "hello"); err == nil {
		t.Fatal("awarded")
	}
	if _, err := os.Stat(filepath.Join(parent, "install_id")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("install id created")
	}
	if _, err := os.Stat(filepath.Join(parent, "ledger.jsonl")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("ledger created")
	}
}

func TestNegativeClockStoresZero(t *testing.T) {
	home := t.TempDir()
	eng := newEngine(t, home)
	eng.SetClock(func() time.Time { return time.Unix(-10, 0) })
	res, err := eng.Claim(context.Background(), "thank you")
	if err != nil {
		t.Fatal(err)
	}
	if res.CreatedUnixMs != 0 {
		t.Fatalf("ms %d", res.CreatedUnixMs)
	}
	raw, err := os.ReadFile(filepath.Join(home, "install_id"))
	if err != nil {
		t.Fatal(err)
	}
	_, got, err := id.Compute(raw, res.Seq, 0, res.FeedbackNorm)
	if err != nil {
		t.Fatal(err)
	}
	if got != res.ID {
		t.Fatalf("id %s want %s", res.ID, got)
	}
}

func TestQuoteRoundTrip(t *testing.T) {
	home := t.TempDir()
	eng := newEngine(t, home)
	res, err := eng.Claim(context.Background(), `say "thank you"`)
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(home, "ledger.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(body, []byte(`"feedback":"say \"thank you\""`)) {
		t.Fatalf("%s", body)
	}
	list, err := eng.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Records) != 1 || list.Records[0].Feedback != res.FeedbackNorm {
		t.Fatalf("%+v", list)
	}
}

func TestRaceFirstAward(t *testing.T) {
	if os.Getenv("LLMCAKE_RACE_CHILD") == "1" {
		home := os.Getenv("LLMCAKE_RACE_HOME")
		if st, err := os.Stat(home); err != nil {
			fmt.Fprintf(os.Stderr, "home %q: %v\n", home, err)
			os.Exit(1)
		} else if !st.IsDir() {
			fmt.Fprintf(os.Stderr, "home %q is not a directory\n", home)
			os.Exit(1)
		}
		eng, err := newEngineErr(home)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		eng.SetAntiGaming(AntiGamingPolicy{Disabled: true})
		if _, err := eng.Claim(context.Background(), "thank you"); err != nil {
			fmt.Fprintf(os.Stderr, "home %q: %v\n", home, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	home := t.TempDir()
	run := func() error {
		cmd := exec.Command(os.Args[0], "-test.run=^TestRaceFirstAward$", "-test.count=1")
		cmd.Env = append(os.Environ(), "LLMCAKE_RACE_CHILD=1", "LLMCAKE_RACE_HOME="+home)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("%w: %s", err, out)
		}
		return nil
	}
	errCh := make(chan error, 2)
	go func() { errCh <- run() }()
	go func() { errCh <- run() }()
	for i := 0; i < 2; i++ {
		if err := <-errCh; err != nil {
			t.Fatal(err)
		}
	}
	sc, err := ledger.Read(context.Background(), home)
	if err != nil {
		t.Fatal(err)
	}
	if len(sc.Records) != 2 {
		t.Fatalf("records %d rejected %d", len(sc.Records), sc.Rejected)
	}
	if sc.Records[0].InstallID != sc.Records[1].InstallID {
		t.Fatalf("install ids differ")
	}
	seqs := map[uint64]bool{sc.Records[0].Seq: true, sc.Records[1].Seq: true}
	if !seqs[1] || !seqs[2] {
		t.Fatalf("seqs %d %d", sc.Records[0].Seq, sc.Records[1].Seq)
	}
}

func newEngine(t *testing.T, home string) *Engine {
	t.Helper()
	eng, err := newEngineErr(home)
	if err != nil {
		t.Fatal(err)
	}
	return eng
}

func newEngineErr(home string) (*Engine, error) {
	lex, err := positive.Load(data.Phrases())
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(struct {
		Version int            `json:"version"`
		Cakes   []catalog.Cake `json:"cakes"`
	}{Version: 1, Cakes: []catalog.Cake{sample("black-forest", "Black Forest cake"), sample("sachertorte", "Sachertorte")}})
	if err != nil {
		return nil, err
	}
	cat, err := catalog.Load(raw)
	if err != nil {
		return nil, err
	}
	return New(home, cat, lex)
}

func sample(id, name string) catalog.Cake {
	return catalog.Cake{
		ID: id, Name: name, Origin: "Austria", Region: "europe",
		Description: "A dense Viennese chocolate cake with apricot jam under a dark chocolate glaze.",
		Shape:       "round", Layers: 2, Base: "chocolate", Filling: "jam",
		Frosting: "glaze", Topping: "none", Garnish: "none",
		Colors: catalog.Colors{Crumb: "#3b2414", Frosting: "#2a1810", Filling: "#d0893a", Accent: "#f2e6d0"},
		Source: "https://en.wikipedia.org/wiki/Sachertorte",
	}
}
