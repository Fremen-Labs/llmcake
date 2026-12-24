package positive

import "strings"

const punctTrim = ".,!?;:'\"()[]{}"

// Tokens splits feedback_norm on ASCII spaces and trims leading and trailing punctuation.
// An interior apostrophe is kept. Empty tokens are dropped.
func Tokens(norm string) []string {
	if norm == "" {
		return nil
	}
	parts := strings.Split(norm, " ")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.Trim(p, punctTrim)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// Match applies the lexicon. A nullify phrase must be a suffix of the tokens.
// An accept phrase must be a contiguous token span. The span is negated when
// either of the two tokens immediately before its first token is a negate token.
// Any unnegated accept span awards. The empty reason means award.
func (l *Lexicon) Match(norm string) Reason {
	if l == nil {
		return ReasonNoPhrase
	}
	tokens := Tokens(norm)
	for _, phrase := range l.nullify {
		if isSuffix(tokens, phrase) {
			return ReasonNullified
		}
	}
	matched := false
	for i := range l.accept {
		phrase := l.accept[i].tokens
		for _, start := range spanStarts(tokens, phrase) {
			matched = true
			if !negatedAt(tokens, start, l.negate) {
				return ""
			}
		}
	}
	if matched {
		return ReasonNegated
	}
	return ReasonNoPhrase
}

func isSuffix(tokens, phrase []string) bool {
	if len(phrase) == 0 || len(phrase) > len(tokens) {
		return false
	}
	off := len(tokens) - len(phrase)
	for i := range phrase {
		if tokens[off+i] != phrase[i] {
			return false
		}
	}
	return true
}

func spanStarts(tokens, phrase []string) []int {
	if len(phrase) == 0 || len(phrase) > len(tokens) {
		return nil
	}
	var starts []int
	for i := 0; i+len(phrase) <= len(tokens); i++ {
		ok := true
		for j := range phrase {
			if tokens[i+j] != phrase[j] {
				ok = false
				break
			}
		}
		if ok {
			starts = append(starts, i)
		}
	}
	return starts
}

func negatedAt(tokens []string, start int, negate map[string]struct{}) bool {
	from := start - 2
	if from < 0 {
		from = 0
	}
	for i := from; i < start; i++ {
		if _, ok := negate[tokens[i]]; ok {
			return true
		}
	}
	return false
}
