//go:build ignore

package main

import (
	"encoding/json"
	"fmt"
	"os"

	"llmcake/internal/clean"
	"llmcake/internal/positive"
)

type outRow struct {
	Input  string `json:"input"`
	Norm   string `json:"norm"`
	Reason string `json:"reason"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: parity_go.go <fixtures.json>")
		os.Exit(2)
	}
	raw, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	phrasesBytes, err := os.ReadFile("data/phrases.json")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var inputs []string
	if err := json.Unmarshal(raw, &inputs); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	lex, err := positive.Load(phrasesBytes)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	out := make([]outRow, 0, len(inputs))
	for _, in := range inputs {
		norm, reason := "", positive.Reason("")
		if clean.Bad(in) {
			reason = clean.Reason
		} else {
			norm, reason = positive.Normalize(in)
			if reason == "" {
				reason = lex.Match(norm)
			}
		}
		out = append(out, outRow{Input: in, Norm: norm, Reason: string(reason)})
	}
	enc := json.NewEncoder(os.Stdout)
	if err := enc.Encode(out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
