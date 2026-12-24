package pick

import (
	"encoding/hex"
	"fmt"
	"sort"
	"testing"

	"llmcake/internal/id"
	"llmcake/internal/positive"
)

func TestFirstVectorIndexAndSize(t *testing.T) {
	norm, reason := positive.Normalize("thank you")
	if reason != "" || norm != "thank you" {
		t.Fatalf("norm %q reason %q", norm, reason)
	}
	install, err := hex.DecodeString("00112233445566778899aabbccddeeff")
	if err != nil {
		t.Fatal(err)
	}
	digest, got, err := id.Compute(install, 1, 1700000000000, norm)
	if err != nil {
		t.Fatal(err)
	}
	const want = "d961d20ccbbd91469ec568b0c654fd51a0c141f2899f2d420367dc0703537f62"
	if got != want {
		t.Fatalf("id %s", got)
	}
	if Size(digest) != "wedge" {
		t.Fatalf("size %s", Size(digest))
	}
	ids := make([]string, 200)
	for i := range ids {
		ids[i] = fmt.Sprintf("cake-%03d", i)
	}
	sort.Strings(ids)
	idx, err := CakeIndex(digest, len(ids))
	if err != nil {
		t.Fatal(err)
	}
	if idx != 198 {
		t.Fatalf("index %d", idx)
	}
	if ids[idx] != "cake-198" {
		t.Fatalf("cake %s", ids[idx])
	}
}

func TestSizeBits(t *testing.T) {
	var id [32]byte
	want := []string{"sliver", "slice", "wedge", "slab"}
	for i, name := range want {
		id[8] = byte(i << 6)
		if Size(id) != name {
			t.Fatalf("bit %d -> %s", i, Size(id))
		}
		if Label(name) != "A "+name {
			t.Fatalf("label %s", Label(name))
		}
	}
}

func TestEmptyCatalog(t *testing.T) {
	var id [32]byte
	if _, err := CakeIndex(id, 0); err == nil {
		t.Fatal("expected error")
	}
}
