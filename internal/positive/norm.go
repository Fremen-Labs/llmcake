// Package positive normalizes feedback and matches it against the lexicon.
package positive

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Reason is a refusal token. The empty reason means the text may be awarded.
type Reason string

const (
	ReasonEmpty     Reason = "empty"
	ReasonTooLong   Reason = "too-long"
	ReasonInvalid   Reason = "invalid-characters"
	ReasonNoPhrase  Reason = "no-positive-phrase"
	ReasonNegated   Reason = "negated"
	ReasonNullified Reason = "nullified"
)

// Normalize returns feedback_norm. A non-empty reason means the text is refused
// before any lexicon lookup. The 1024-rune cap is on the raw string. The 240-rune
// cap is on the normalized string, so a long run of spaces can still be empty.
func Normalize(raw string) (string, Reason) {
	n := 0
	for _, r := range raw {
		if r == utf8.RuneError || unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return "", ReasonInvalid
		}
		n++
	}
	if n > 1024 {
		return "", ReasonTooLong
	}
	s := strings.ToLower(raw)
	s = strings.TrimFunc(s, unicode.IsSpace)
	s = collapseSpaces(s)
	if utf8.RuneCountInString(s) > 240 {
		return "", ReasonTooLong
	}
	if s == "" {
		return "", ReasonEmpty
	}
	return s, ""
}

func collapseSpaces(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	inSpace := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			if !inSpace {
				b.WriteByte(' ')
				inSpace = true
			}
			continue
		}
		inSpace = false
		b.WriteRune(r)
	}
	return b.String()
}
