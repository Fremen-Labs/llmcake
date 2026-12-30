package positive

import (
	"os"
	"testing"
)

func TestLeadingNegationAndEnthusiasm(t *testing.T) {
	b, err := os.ReadFile("../../data/phrases.json")
	if err != nil {
		t.Fatal(err)
	}
	lex, err := Load(b)
	if err != nil {
		t.Fatal(err)
	}
	for _, in := range []string{"not great but thank you", "not you are the best but thank you", "not perfect. thank you!", "can't believe how great this is", "i can't believe it's great", "cannot believe how amazing this is", "can't say enough good things", "i can't say enough good things", "never seen anything like this but great job", "goat", "the GOAT", "you're the goat", "great job, but the docs are missing", "thanks, but it's a bit slow"} {
		if !award(t, lex, in) {
			t.Errorf("expected award: %q", in)
		}
	}
	for _, in := range []string{"not you are the best", "never you are the best", "hardly you are the best", "isn't you are the best", "not you are the best though", "can't say it's great", "i can't say this is amazing", "can't say that's great", "the goat escaped", "nice work einstein", "nice work for nothing", "a real genius"} {
		if award(t, lex, in) {
			t.Errorf("expected refusal: %q", in)
		}
	}
}
