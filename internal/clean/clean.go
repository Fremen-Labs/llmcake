// Package clean refuses mean, hateful, or obscene text.
// It checks whole words after folding, not raw substrings, so ordinary cake names stay usable.
package clean

import (
	"strings"
	"unicode"
)

// Reason is the refusal token. Responses use this token and do not echo the text.
const Reason = "not-kind"

// Bad reports whether text contains a blocked word or phrase.
// Empty text is not bad. Callers still apply their own empty checks.
func Bad(text string) bool {
	folded := fold(text)
	if folded == "" {
		return false
	}
	padded := " " + folded + " "
	for _, phrase := range bannedPhrases {
		if strings.Contains(padded, " "+phrase+" ") {
			return true
		}
	}
	folded = maskAllowed(folded)
	for _, tok := range joinSingles(strings.Fields(folded)) {
		if hit(tok) {
			return true
		}
	}
	return false
}

func fold(text string) string {
	var b strings.Builder
	b.Grow(len(text))
	for _, r := range text {
		if unicode.Is(unicode.Cf, r) || unicode.IsControl(r) {
			continue
		}
		r = unicode.ToLower(r)
		switch r {
		case '0':
			r = 'o'
		case '1', '!':
			r = 'i'
		case '3':
			r = 'e'
		case '4', '@':
			r = 'a'
		case '5', '$':
			r = 's'
		case '7':
			r = 't'
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			continue
		}
		b.WriteByte(' ')
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func maskAllowed(folded string) string {
	padded := " " + folded + " "
	for _, phrase := range allowedPhrases {
		padded = strings.ReplaceAll(padded, " "+phrase+" ", " ")
	}
	return strings.TrimSpace(padded)
}

func joinSingles(tokens []string) []string {
	var out []string
	var run []string
	flush := func() {
		if len(run) >= 3 {
			out = append(out, strings.Join(run, ""))
		} else {
			out = append(out, run...)
		}
		run = nil
	}
	for _, tok := range tokens {
		if utf8Len(tok) == 1 {
			run = append(run, tok)
			continue
		}
		flush()
		out = append(out, tok)
	}
	flush()
	return out
}

func hit(tok string) bool {
	if _, ok := blocked[tok]; ok {
		return true
	}
	if !hasLongRun(tok) {
		return false
	}
	sq := squeeze(tok)
	_, ok := squeezed[sq]
	return ok && len(sq) >= 3
}

func hasLongRun(tok string) bool {
	n := 1
	var prev rune
	for i, r := range tok {
		if i > 0 && r == prev {
			n++
			if n >= 3 {
				return true
			}
			continue
		}
		prev = r
		n = 1
	}
	return false
}

func squeeze(tok string) string {
	var b strings.Builder
	var prev rune
	for i, r := range tok {
		if i == 0 || r != prev {
			b.WriteRune(r)
		}
		prev = r
	}
	return b.String()
}

func utf8Len(s string) int {
	n := 0
	for range s {
		n++
	}
	return n
}
