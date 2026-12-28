package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHomeDirPrecedence(t *testing.T) {
	cfg := t.TempDir()
	opt := Options{
		LookupEnv:  func(string) string { return "" },
		UserConfig: func() (string, error) { return cfg, nil },
	}
	withEnv := opt
	withEnv.LookupEnv = func(k string) string {
		if k == "LLMCAKE_HOME" {
			return "/env/ledger"
		}
		return ""
	}
	check := func(name string, o Options, p parsed, want string) {
		t.Helper()
		got, err := o.homeDir(p)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got != want {
			t.Fatalf("%s: home %q, want %q", name, got, want)
		}
	}
	enter := func(dir string) {
		t.Helper()
		t.Chdir(dir)
	}

	// No checkout ledger: OS config dir.
	enter(t.TempDir())
	check("config fallback", opt, parsed{}, filepath.Join(cfg, "llmcake"))

	// A directory merely named docker-data does not hijack the home.
	bare := t.TempDir()
	if err := os.Mkdir(filepath.Join(bare, "docker-data"), 0o755); err != nil {
		t.Fatal(err)
	}
	enter(bare)
	check("bare docker-data ignored", opt, parsed{}, filepath.Join(cfg, "llmcake"))

	// docker-data beside compose.yaml is the checkout ledger.
	checkout := t.TempDir()
	if err := os.Mkdir(filepath.Join(checkout, "docker-data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(checkout, "compose.yaml"), []byte("services: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	enter(checkout)
	check("compose checkout", opt, parsed{}, "docker-data")
	check("env beats docker-data", withEnv, parsed{}, "/env/ledger")
	check("--home beats env", withEnv, parsed{home: "/flag/ledger", homeSet: true}, "/flag/ledger")
	check("--home beats docker-data", opt, parsed{home: "/flag/ledger", homeSet: true}, "/flag/ledger")

	// docker-data holding a ledger counts even without compose.yaml.
	ledgerOnly := t.TempDir()
	if err := os.Mkdir(filepath.Join(ledgerOnly, "docker-data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ledgerOnly, "docker-data", "ledger.jsonl"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	enter(ledgerOnly)
	check("docker-data with ledger", opt, parsed{}, "docker-data")

	// A file named docker-data is not a ledger directory.
	fileOnly := t.TempDir()
	if err := os.WriteFile(filepath.Join(fileOnly, "docker-data"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(fileOnly, "compose.yaml"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	enter(fileOnly)
	check("docker-data file ignored", opt, parsed{}, filepath.Join(cfg, "llmcake"))
}
