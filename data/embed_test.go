package data

import "testing"

func TestPhrasesEmbedded(t *testing.T) {
	if len(Phrases()) == 0 {
		t.Fatal("phrases.json is empty")
	}
}

func TestCakesEmbedded(t *testing.T) {
	b, err := Cakes()
	if err != nil {
		t.Fatal(err)
	}
	if len(b) == 0 {
		t.Fatal("cakes.json is empty")
	}
}
