package jsonx

import "testing"

func TestEncodeNoHTMLEscape(t *testing.T) {
	got, err := Encode("Tipsy & Cake")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "\"Tipsy & Cake\"\n" {
		t.Fatalf("got %q", got)
	}
	got, err = Encode("<cake>")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "\"<cake>\"\n" {
		t.Fatalf("got %q", got)
	}
}

func TestEncodeStruct(t *testing.T) {
	got, err := Encode(struct {
		OK bool `json:"ok"`
	}{OK: true})
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "{\"ok\":true}\n" {
		t.Fatalf("got %q", got)
	}
}

func TestEncodeQuote(t *testing.T) {
	got, err := Encode(struct {
		Feedback string `json:"feedback"`
	}{Feedback: `say "thank you"`})
	if err != nil {
		t.Fatal(err)
	}
	want := "{\"feedback\":\"say \\\"thank you\\\"\"}\n"
	if string(got) != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
