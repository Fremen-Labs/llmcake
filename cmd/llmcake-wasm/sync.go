package main

import (
	"encoding/json"
	"strings"

	"llmcake/internal/syncledger"
)

type mergeSyncResponse struct {
	OK     bool                    `json:"ok"`
	Error  string                  `json:"error,omitempty"`
	Result *syncledger.MergeResult `json:"result,omitempty"`
}

type bundleDecodeResponse struct {
	OK     bool               `json:"ok"`
	Error  string             `json:"error,omitempty"`
	Bundle *syncledger.Bundle `json:"bundle,omitempty"`
}

type bundleEncodeResponse struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
	Code  string `json:"code,omitempty"`
}

func mergeSyncJSON(existingJSON, incomingJSON string) string {
	deps, err := loadDeps()
	if err != nil {
		return encodeResponse(mergeSyncResponse{OK: false, Error: err.Error()})
	}
	var existing []syncledger.Receipt
	if trimmed := strings.TrimSpace(existingJSON); trimmed != "" {
		if err := json.Unmarshal([]byte(trimmed), &existing); err != nil {
			return encodeResponse(mergeSyncResponse{OK: false, Error: "invalid existing receipts JSON"})
		}
	}
	var incoming []syncledger.Receipt
	if trimmed := strings.TrimSpace(incomingJSON); trimmed != "" {
		if err := json.Unmarshal([]byte(trimmed), &incoming); err != nil {
			return encodeResponse(mergeSyncResponse{OK: false, Error: "invalid incoming receipts JSON"})
		}
	}
	res, err := syncledger.Merge(existing, incoming, deps.cat, deps.lex)
	if err != nil {
		return encodeResponse(mergeSyncResponse{OK: false, Error: err.Error()})
	}
	return encodeResponse(mergeSyncResponse{OK: true, Result: &res})
}

func decodeBundleJSON(code string) string {
	b, err := syncledger.DecodeBundle(code)
	if err != nil {
		return encodeResponse(bundleDecodeResponse{OK: false, Error: err.Error()})
	}
	return encodeResponse(bundleDecodeResponse{OK: true, Bundle: &b})
}

func encodeBundleJSON(bundleJSON string, compressed bool) string {
	var b syncledger.Bundle
	if err := json.Unmarshal([]byte(bundleJSON), &b); err != nil {
		return encodeResponse(bundleEncodeResponse{OK: false, Error: "invalid bundle JSON"})
	}
	var (
		code string
		err  error
	)
	if compressed {
		code, err = syncledger.EncodeBundleCompressed(b)
	} else {
		code, err = syncledger.EncodeBundle(b)
	}
	if err != nil {
		return encodeResponse(bundleEncodeResponse{OK: false, Error: err.Error()})
	}
	return encodeResponse(bundleEncodeResponse{OK: true, Code: code})
}
