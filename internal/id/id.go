// Package id builds the LLMCAKE1 claim preimage and its SHA-256 id.
package id

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"
)

const magic = "LLMCAKE1"

// Preimage is the fixed layout: magic, 16-byte install id, seq, created time, and feedback.
func Preimage(install []byte, seq, createdUnixMs uint64, feedback string) ([]byte, error) {
	if len(install) != 16 {
		return nil, fmt.Errorf("id: install id length %d", len(install))
	}
	fb := []byte(feedback)
	n := len(fb)
	if n > math.MaxUint16 {
		return nil, fmt.Errorf("id: feedback length %d", n)
	}
	width := uint16(n)
	pre := make([]byte, 42+len(fb))
	copy(pre[0:8], magic)
	copy(pre[8:24], install)
	binary.BigEndian.PutUint64(pre[24:32], seq)
	binary.BigEndian.PutUint64(pre[32:40], createdUnixMs)
	binary.BigEndian.PutUint16(pre[40:42], width)
	copy(pre[42:], fb)
	return pre, nil
}

// Compute hashes the preimage. The id is 64 lowercase hex characters.
func Compute(install []byte, seq, createdUnixMs uint64, feedback string) (digest [32]byte, hexID string, err error) {
	pre, err := Preimage(install, seq, createdUnixMs, feedback)
	if err != nil {
		return [32]byte{}, "", err
	}
	digest = sha256.Sum256(pre)
	return digest, hex.EncodeToString(digest[:]), nil
}

// ValidHexID reports whether s is 64 lowercase hex characters.
func ValidHexID(s string) bool {
	if len(s) != 64 {
		return false
	}
	return isLowerHex(s)
}

func isLowerHex(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}
