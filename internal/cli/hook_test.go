package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHookCommandAwardsAndStaysSilentOtherwise(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/balance" {
			_, _ = io.WriteString(w, `{"slices":1,"spent":0,"balance":1}`)
			return
		}
		var body struct {
			Feedback string `json:"feedback"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.Feedback != "Nice work!" {
			w.WriteHeader(http.StatusUnprocessableEntity)
			return
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"id":"x","cake_name":"Key Lime Cake"}`)
	}))
	defer srv.Close()
	env := func(k string) string {
		if k == "LLMCAKE_URL" {
			return srv.URL
		}
		return ""
	}
	var out, errb bytes.Buffer
	code := Run(context.Background(), Options{Args: []string{"hook"}, Stdin: strings.NewReader(`{"prompt":"Nice work!"}`), Stdout: &out, Stderr: &errb, LookupEnv: env})
	if code != 0 || out.String() != "llmcake: awarded Key Lime Cake (1 slice)\n" || errb.Len() != 0 {
		t.Fatalf("award: code %d out %q err %q", code, out.String(), errb.String())
	}
	out.Reset()
	code = Run(context.Background(), Options{Args: []string{"hook"}, Stdin: strings.NewReader("please refactor"), Stdout: &out, Stderr: &errb, LookupEnv: env})
	if code != 0 || out.Len() != 0 || errb.Len() != 0 {
		t.Fatalf("refusal: code %d out %q err %q", code, out.String(), errb.String())
	}
}
