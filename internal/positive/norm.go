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

// maxRawRunes bounds the raw feedback. Longer messages are refused as too-long.
// The HTTP body cap (4096 bytes) stays the outer limit.
const maxRawRunes = 2000

// maxNormRunes is the evaluation window. A longer normalized message is not
// refused: only its opening window is matched and stored, so a compliment that
// opens a longer request ("nice work! now please update ...") still counts.
const maxNormRunes = 240

// Normalize returns feedback_norm. A non-empty reason means the text is refused
// before any lexicon lookup. Line breaks and tabs (\r, \n, \t) are treated as
// spaces; any other control or format character is invalid. The raw cap is
// maxRawRunes. When the normalized string exceeds maxNormRunes, the opening
// window (cut at a word boundary) is returned instead of too-long, so a long
// run of spaces can still be empty.
func Normalize(raw string) (string, Reason) {
	n := 0
	for _, r := range raw {
		if r == '\r' || r == '\n' || r == '\t' {
			n++
			continue
		}
		if r == utf8.RuneError || unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return "", ReasonInvalid
		}
		n++
	}
	if n > maxRawRunes {
		return "", ReasonTooLong
	}
	s := strings.Map(func(r rune) rune {
		if r == '\r' || r == '\n' || r == '\t' {
			return ' '
		}
		return r
	}, raw)
	s = strings.ToLower(s)
	s = strings.TrimFunc(s, unicode.IsSpace)
	s = collapseSpaces(s)
	if s == "" {
		return "", ReasonEmpty
	}
	if utf8.RuneCountInString(s) > maxNormRunes {
		s = openingWindow(s, maxNormRunes)
	}
	if s == "" {
		return "", ReasonEmpty
	}
	return s, ""
}

// openingWindow returns the first limit runes of s, backed up to the last
// space inside that window so a word is not split. s is already collapsed.
func openingWindow(s string, limit int) string {
	runes := []rune(s)
	if len(runes) <= limit {
		return s
	}
	cut := runes[:limit]
	for i := len(cut) - 1; i > 0; i-- {
		if cut[i] == ' ' {
			return strings.TrimSpace(string(cut[:i]))
		}
	}
	return string(cut)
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
