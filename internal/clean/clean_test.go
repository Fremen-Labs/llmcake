package clean

import "testing"

func TestKindTextPasses(t *testing.T) {
	for _, s := range []string{
		"",
		"thank you",
		"Black Forest cake",
		"Devil's food cake",
		"Better than sex cake",
		"Spotted dick",
		"a classic butter cake served as dessert",
	} {
		if Bad(s) {
			t.Fatalf("rejected kind text %q", s)
		}
	}
}

func TestMeanTextFails(t *testing.T) {
	for _, s := range []string{
		"you idiot",
		"thank you, idiot",
		"f u c k",
		"fuuuck",
		"sh1t",
		"what the hell",
		"better than sex you moron",
		"fuck-cake",
		"kill yourself",
	} {
		if !Bad(s) {
			t.Fatalf("allowed unkind text")
		}
	}
}

func TestResponseDoesNotNeedTheWord(t *testing.T) {
	if Reason != "not-kind" {
		t.Fatal(Reason)
	}
}
