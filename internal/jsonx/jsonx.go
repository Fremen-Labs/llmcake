// Package jsonx is the only JSON encoder for ledger lines, stdout names, and HTTP bodies.
package jsonx

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Encode writes compact JSON and one trailing newline.
// HTML is not escaped, so "&" stays "&".
func Encode(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, fmt.Errorf("jsonx: encode: %w", err)
	}
	return buf.Bytes(), nil
}
