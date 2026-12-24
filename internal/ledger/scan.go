package ledger

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"llmcake/internal/catalog"
	"llmcake/internal/id"
)

type lineKind int

const (
	lineValid lineKind = iota
	lineRejected
	lineSkipped
)

func parseLedger(b []byte) Scan {
	out := Scan{Records: []Record{}}
	for _, line := range splitLines(b) {
		rec, kind := classify(line)
		switch kind {
		case lineValid:
			out.Records = append(out.Records, rec)
		case lineSkipped:
			out.SkippedVersion++
		default:
			out.Rejected++
		}
	}
	return out
}

func splitLines(b []byte) [][]byte {
	if len(b) == 0 {
		return nil
	}
	parts := bytes.Split(b, []byte("\n"))
	if len(parts) > 0 && len(parts[len(parts)-1]) == 0 {
		parts = parts[:len(parts)-1]
	}
	return parts
}

func classify(line []byte) (Record, lineKind) {
	if len(bytes.TrimSpace(line)) == 0 {
		return Record{}, lineRejected
	}
	dec := json.NewDecoder(bytes.NewReader(line))
	var probe struct {
		V *int `json:"v"`
	}
	if err := dec.Decode(&probe); err != nil || dec.More() {
		return Record{}, lineRejected
	}
	if probe.V == nil || *probe.V != 1 {
		return Record{}, lineSkipped
	}
	dec = json.NewDecoder(bytes.NewReader(line))
	dec.DisallowUnknownFields()
	var rec Record
	if err := dec.Decode(&rec); err != nil || dec.More() {
		return Record{}, lineRejected
	}
	if err := verify(rec); err != nil {
		return Record{}, lineRejected
	}
	return rec, lineValid
}

func verify(rec Record) error {
	if rec.V != 1 {
		return fmt.Errorf("ledger: version")
	}
	install, err := hex.DecodeString(rec.InstallID)
	if err != nil || len(install) != 16 || hex.EncodeToString(install) != rec.InstallID {
		return fmt.Errorf("ledger: install id")
	}
	if rec.Seq < 1 {
		return fmt.Errorf("ledger: seq")
	}
	if rec.CreatedUnixMs < 0 {
		return fmt.Errorf("ledger: created")
	}
	_, got, err := id.Compute(install, rec.Seq, uint64(rec.CreatedUnixMs), rec.Feedback)
	if err != nil {
		return fmt.Errorf("ledger: id: %w", err)
	}
	if got != rec.ID || !id.ValidHexID(rec.ID) {
		return fmt.Errorf("ledger: id mismatch")
	}
	if !catalog.ValidID(rec.CakeID) {
		return fmt.Errorf("ledger: cake id")
	}
	switch rec.Size {
	case "sliver", "slice", "wedge", "slab":
	default:
		return fmt.Errorf("ledger: size")
	}
	sum, err := hex.DecodeString(rec.CatalogSHA256)
	if err != nil || len(sum) != 32 || hex.EncodeToString(sum) != rec.CatalogSHA256 {
		return fmt.Errorf("ledger: catalog hash")
	}
	return nil
}

func maxSeq(b []byte, install []byte) (uint64, error) {
	var max uint64
	sc := parseLedger(b)
	for _, rec := range sc.Records {
		got, err := hex.DecodeString(rec.InstallID)
		if err != nil || !bytes.Equal(got, install) {
			continue
		}
		if rec.Seq > max {
			max = rec.Seq
		}
	}
	return max, nil
}
