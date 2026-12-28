package engine

import (
	"context"
	"testing"

	"llmcake/internal/ledger"
)

func TestAwardDevGrantAddsThousandSlices(t *testing.T) {
	home := t.TempDir()
	eng := newEngine(t, home)
	lifetime, err := eng.AwardDevGrant(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if lifetime != DevGrantSlices {
		t.Fatalf("lifetime %d", lifetime)
	}
	sc, err := ledger.Read(context.Background(), home)
	if err != nil {
		t.Fatal(err)
	}
	if len(sc.Records) != DevGrantSlices || sc.Rejected != 0 {
		t.Fatalf("records %d rejected %d", len(sc.Records), sc.Rejected)
	}
	if sc.Records[0].Feedback != "local developer grant" || sc.Records[0].Seq != 1 {
		t.Fatalf("first %+v", sc.Records[0])
	}
	if sc.Records[len(sc.Records)-1].Seq != uint64(DevGrantSlices) {
		t.Fatalf("last seq %d", sc.Records[len(sc.Records)-1].Seq)
	}
}
