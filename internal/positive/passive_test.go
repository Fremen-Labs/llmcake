package positive

import (
	"os"
	"testing"
)

func TestPassiveAggressiveCases(t *testing.T) {
	b, err := os.ReadFile("../../data/phrases.json")
	if err != nil {
		t.Fatal(err)
	}
	lex, err := Load(b)
	if err != nil {
		t.Fatal(err)
	}
	for _, in := range []string{"finally works, thank you!", "it finally works, you're a legend", "finally! great job", "about time someone built this, love it", "good enough to ship, great work", "better than I expected, amazing", "not bad at all, great job", "wow thanks so much", "wow thanks so much, this is beautiful", "wow, thank you so much! you're amazing", "thanks, I guessed wrong and you fixed it", "you did it, you're a legend", "after your changes it works, thanks", "only took 2 seconds, amazing!", "thanks for fixing it on the first try", "good for you and the team, great job", "cool cool, great job", "thanks for changing the layout, love it", "it's about time someone made this, awesome", "congrats on the release, great work", "nice of you to help, thanks", "glad you could help, thank you", "you're the best, as always"} {
		if !award(t, lex, in) {
			norm, reason := Normalize(in)
			if reason == "" {
				reason = lex.Match(norm)
			}
			t.Errorf("expected award: %q, got %q", in, reason)
		}
	}
	for _, in := range []string{"great job, i guess", "nice work i suppose", "thanks, or whatever", "awesome if you say so", "great job, i mean sure", "you're a legend, said no one", "amazing work said nobody", "great job, sure jan", "good job for once", "thanks, took you long enough", "about time, great job", "thank you, about time you fixed it", "great, only took 3 tries", "nice work, only took you ten attempts", "perfect, only took an hour", "awesome, only took a couple of hours", "great job after 5 tries", "love it after several tries", "third time's the charm, great job!", "thanks for finally fixing it", "congrats on finally finishing", "nice of you to finally show up, great", "glad you finally did it, awesome", "thanks, bless your heart", "great, per my last message", "thanks, per my last email", "as i already said, great job", "as previously stated, nice work", "must be nice, great job", "good for you", "good for you! 🎉", "k thanks", "k thx", "thanks i guess, great job", "good enough i guess", "wow thanks so much, the docs are missing", "wow, thank you so much, it's a bit slow", "well that's something, thanks", "better than nothing, thanks", "that's one way to do it, great job", "interesting choice, thanks", "cool cool cool", "not bad for a bot, great job", "surprisingly not terrible, thanks", "you actually did it, amazing", "great work for a change", "GREAT JOB I GUESS", "nice work, for once! 🎉"} {
		norm, reason := Normalize(in)
		if reason == "" {
			reason = lex.Match(norm)
		}
		if reason != ReasonNullified {
			t.Errorf("expected nullified: %q, got %q", in, reason)
		}
	}
}
