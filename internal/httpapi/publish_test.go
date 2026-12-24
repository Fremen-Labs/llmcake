package httpapi

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"llmcake/internal/jsonx"
)

func TestPublishCake(t *testing.T) {
	ts := httptest.NewServer(New(stubEngine(t), "", ioDiscard()).Handler())
	t.Cleanup(ts.Close)
	cake := sampleCake("sticker-tart", "Sticker tart")
	body, err := jsonx.Encode(cake)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.Post(ts.URL+"/v1/cakes", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	got, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 201 || !bytes.Contains(got, []byte(`"id":"sticker-tart"`)) {
		t.Fatalf("create %d %s", resp.StatusCode, got)
	}
	if resp.Header.Get("Location") != "/v1/cakes/sticker-tart" {
		t.Fatalf("location %q", resp.Header.Get("Location"))
	}
	list := getJSON(t, ts.URL+"/v1/cakes")
	if !bytes.Contains(list.Body, []byte(`"sticker-tart"`)) || !bytes.Contains(list.Body, []byte(`"sachertorte"`)) {
		t.Fatalf("list %s", list.Body)
	}
	svgResp, err := http.Get(ts.URL + "/v1/cakes/sticker-tart/svg")
	if err != nil {
		t.Fatal(err)
	}
	defer svgResp.Body.Close()
	pic, err := io.ReadAll(svgResp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if svgResp.StatusCode != 200 || svgResp.Header.Get("Content-Type") != "image/svg+xml" {
		t.Fatalf("svg %d %q", svgResp.StatusCode, svgResp.Header.Get("Content-Type"))
	}
	if svgResp.Header.Get("Content-Security-Policy") != "default-src 'none'" {
		t.Fatalf("csp %q", svgResp.Header.Get("Content-Security-Policy"))
	}
	if bytes.Contains(pic, []byte("<script")) || bytes.Contains(pic, []byte(cake.Name)) {
		t.Fatalf("unsafe svg %s", pic)
	}
	again, err := http.Post(ts.URL+"/v1/cakes", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer again.Body.Close()
	if again.StatusCode != http.StatusConflict {
		t.Fatalf("dup %d", again.StatusCode)
	}
	bad := strings.ReplaceAll(string(body), `"round"`, `"tower"`)
	badResp, err := http.Post(ts.URL+"/v1/cakes", "application/json", strings.NewReader(bad))
	if err != nil {
		t.Fatal(err)
	}
	defer badResp.Body.Close()
	if badResp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("schema %d", badResp.StatusCode)
	}
	shipped, err := http.Post(ts.URL+"/v1/cakes", "application/json", strings.NewReader(strings.ReplaceAll(string(body), "sticker-tart", "sachertorte")))
	if err != nil {
		t.Fatal(err)
	}
	defer shipped.Body.Close()
	if shipped.StatusCode != http.StatusConflict {
		buf, _ := io.ReadAll(shipped.Body)
		t.Fatalf("shipped %d %s", shipped.StatusCode, buf)
	}
}

func TestPublishRejectsUnkind(t *testing.T) {
	ts := httptest.NewServer(New(stubEngine(t), "", ioDiscard()).Handler())
	t.Cleanup(ts.Close)
	cake := sampleCake("sticker-tart", "Sticker tart")
	cake.Name = "Sticker tart idiot"
	body, err := jsonx.Encode(cake)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.Post(ts.URL+"/v1/cakes", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	got, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusUnprocessableEntity || !bytes.Contains(got, []byte(`"reason":"not-kind"`)) {
		t.Fatalf("status %d body %s", resp.StatusCode, got)
	}
	if bytes.Contains(got, []byte("idiot")) {
		t.Fatalf("response echoed the text: %s", got)
	}
	list := getJSON(t, ts.URL+"/v1/cakes")
	if bytes.Contains(list.Body, []byte("sticker-tart")) {
		t.Fatal("unkind cake was stored")
	}
}

func TestShippedCakeSVG(t *testing.T) {
	ts := httptest.NewServer(New(stubEngine(t), "", ioDiscard()).Handler())
	t.Cleanup(ts.Close)
	resp, err := http.Get(ts.URL + "/v1/cakes/sachertorte/svg")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(resp.Header.Get("Content-Type"), "image/svg+xml") {
		t.Fatalf("%d %s", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
}
