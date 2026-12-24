package positive

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
)

// Lexicon is the compiled phrase file. Kind is counted for review and is not stored on a claim.
type Lexicon struct {
	accept  []acceptPhrase
	negate  map[string]struct{}
	nullify [][]string
	counts  map[string]int
}

type acceptPhrase struct {
	tokens []string
	kind   string
}

type lexiconFile struct {
	Version int      `json:"version"`
	Accept  []phrase `json:"accept"`
	Negate  []string `json:"negate"`
	Nullify []string `json:"nullify"`
}

type phrase struct {
	Phrase string `json:"phrase"`
	Kind   string `json:"kind"`
}

// Load rejects any version other than 1, duplicate phrases, and a nullify phrase
// that is a token-prefix of another nullify phrase.
func Load(raw []byte) (*Lexicon, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var file lexiconFile
	if err := dec.Decode(&file); err != nil {
		return nil, fmt.Errorf("lexicon: decode: %w", err)
	}
	if dec.More() {
		return nil, fmt.Errorf("lexicon: trailing data")
	}
	if file.Version != 1 {
		return nil, fmt.Errorf("lexicon: version %d", file.Version)
	}
	lex := &Lexicon{
		negate: make(map[string]struct{}, len(file.Negate)),
		counts: map[string]int{},
	}
	seenAccept := make(map[string]struct{}, len(file.Accept))
	for _, row := range file.Accept {
		switch row.Kind {
		case "courtesy", "celebratory", "congratulatory":
		default:
			return nil, fmt.Errorf("lexicon: kind %q", row.Kind)
		}
		tokens, err := phraseTokens(row.Phrase)
		if err != nil {
			return nil, err
		}
		if _, ok := seenAccept[row.Phrase]; ok {
			return nil, fmt.Errorf("lexicon: duplicate accept phrase %q", row.Phrase)
		}
		seenAccept[row.Phrase] = struct{}{}
		lex.accept = append(lex.accept, acceptPhrase{tokens: tokens, kind: row.Kind})
		lex.counts[row.Kind]++
	}
	for _, tok := range file.Negate {
		if strings.Contains(tok, " ") {
			return nil, fmt.Errorf("lexicon: negate token %q contains a space", tok)
		}
		if err := asciiLower(tok); err != nil {
			return nil, fmt.Errorf("lexicon: negate: %w", err)
		}
		if _, ok := lex.negate[tok]; ok {
			return nil, fmt.Errorf("lexicon: duplicate negate token %q", tok)
		}
		lex.negate[tok] = struct{}{}
	}
	seenNull := make(map[string]struct{}, len(file.Nullify))
	nullTokens := make([][]string, 0, len(file.Nullify))
	for _, row := range file.Nullify {
		tokens, err := phraseTokens(row)
		if err != nil {
			return nil, err
		}
		if _, ok := seenNull[row]; ok {
			return nil, fmt.Errorf("lexicon: duplicate nullify phrase %q", row)
		}
		if _, ok := seenAccept[row]; ok {
			return nil, fmt.Errorf("lexicon: phrase %q is both accept and nullify", row)
		}
		seenNull[row] = struct{}{}
		nullTokens = append(nullTokens, tokens)
	}
	for i := range nullTokens {
		for j := range nullTokens {
			if i == j || len(nullTokens[i]) >= len(nullTokens[j]) {
				continue
			}
			if tokenPrefix(nullTokens[i], nullTokens[j]) {
				return nil, fmt.Errorf("lexicon: nullify %q is a prefix of %q", file.Nullify[i], file.Nullify[j])
			}
		}
	}
	lex.nullify = nullTokens
	return lex, nil
}

// KindCount returns how many accept phrases have that kind.
func (l *Lexicon) KindCount(kind string) int {
	if l == nil {
		return 0
	}
	return l.counts[kind]
}

// NegateCount returns the number of negate tokens.
func (l *Lexicon) NegateCount() int {
	if l == nil {
		return 0
	}
	return len(l.negate)
}

// NullifyCount returns the number of nullify phrases.
func (l *Lexicon) NullifyCount() int {
	if l == nil {
		return 0
	}
	return len(l.nullify)
}

func phraseTokens(s string) ([]string, error) {
	if err := asciiLower(s); err != nil {
		return nil, fmt.Errorf("lexicon: %w", err)
	}
	parts := strings.Split(s, " ")
	for _, p := range parts {
		if p == "" {
			return nil, fmt.Errorf("lexicon: empty token in %q", s)
		}
	}
	return parts, nil
}

func asciiLower(s string) error {
	if s == "" {
		return fmt.Errorf("empty phrase")
	}
	for _, r := range s {
		if r > unicode.MaxASCII || r < 0x20 || r == 0x7f || (r >= 'A' && r <= 'Z') {
			return fmt.Errorf("phrase %q is not lowercase ASCII", s)
		}
	}
	return nil
}

func tokenPrefix(a, b []string) bool {
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
