package id

import (
	"encoding/hex"
	"testing"

	"llmcake/internal/positive"
)

func TestVectors(t *testing.T) {
	install, err := hex.DecodeString("00112233445566778899aabbccddeeff")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		raw    string
		norm   string
		length int
		id     string
	}{
		{"thank you", "thank you", 51, "d961d20ccbbd91469ec568b0c654fd51a0c141f2899f2d420367dc0703537f62"},
		{"Thank you!", "thank you!", 52, "a1903f047ca6ab04d591ff088d6bf6e850835023118099521180789dc8839e61"},
		{"thank\u00a0you", "thank you", 51, "d961d20ccbbd91469ec568b0c654fd51a0c141f2899f2d420367dc0703537f62"},
		{"say \"thank you\"", "say \"thank you\"", 57, "95bc6ba235209eed85856091cb59ce98648d139701b47e238985069e7ae9c929"},
	}
	for _, tc := range cases {
		norm, reason := positive.Normalize(tc.raw)
		if reason != "" || norm != tc.norm {
			t.Fatalf("norm %q reason %q for %q", norm, reason, tc.raw)
		}
		pre, err := Preimage(install, 1, 1700000000000, norm)
		if err != nil {
			t.Fatal(err)
		}
		if len(pre) != tc.length {
			t.Fatalf("preimage length %d want %d for %q", len(pre), tc.length, tc.raw)
		}
		if string(pre[:8]) != "LLMCAKE1" {
			t.Fatalf("magic %q", pre[:8])
		}
		_, got, err := Compute(install, 1, 1700000000000, norm)
		if err != nil {
			t.Fatal(err)
		}
		if got != tc.id {
			t.Fatalf("id %s want %s for %q", got, tc.id, tc.raw)
		}
	}
}

func TestNegativeClockIsNotWrappedHere(t *testing.T) {
	install := bytes16()
	_, idNeg, err := Compute(install, 1, ^uint64(0), "thank you")
	if err != nil {
		t.Fatal(err)
	}
	_, idZero, err := Compute(install, 1, 0, "thank you")
	if err != nil {
		t.Fatal(err)
	}
	if idNeg == idZero {
		t.Fatal("uint64 max must not alias a zero timestamp")
	}
}

func bytes16() []byte {
	b := make([]byte, 16)
	for i := range b {
		b[i] = byte(i)
	}
	return b
}
