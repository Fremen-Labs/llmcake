package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDevGrantHiddenUnlessEnabled(t *testing.T) {
	t.Setenv("LLMCAKE_DEV", "")
	ts := httptest.NewServer(New(stubEngine(t), "", ioDiscard()).Handler())
	t.Cleanup(ts.Close)
	resp, err := http.Post(ts.URL+"/v1/dev/grant", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestDevGrantAwardsThousandSlices(t *testing.T) {
	t.Setenv("LLMCAKE_DEV", "1")
	ts := httptest.NewServer(New(stubEngine(t), "", ioDiscard()).Handler())
	t.Cleanup(ts.Close)
	resp, err := http.Post(ts.URL+"/v1/dev/grant", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status %d %s", resp.StatusCode, body)
	}
	var got struct {
		Slices   int `json:"slices"`
		Lifetime int `json:"lifetime"`
	}
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}
	if got.Slices != 1000 || got.Lifetime != 1000 {
		t.Fatalf("%+v", got)
	}
	bal, err := http.Get(ts.URL + "/v1/balance")
	if err != nil {
		t.Fatal(err)
	}
	defer bal.Body.Close()
	raw, err := io.ReadAll(bal.Body)
	if err != nil {
		t.Fatal(err)
	}
	var balance struct {
		Balance int `json:"balance"`
	}
	if err := json.Unmarshal(raw, &balance); err != nil {
		t.Fatal(err)
	}
	if balance.Balance != 1000 {
		t.Fatalf("balance %d", balance.Balance)
	}
}
