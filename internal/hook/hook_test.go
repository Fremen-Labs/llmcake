package hook

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type fake struct {
	status   int
	reply    string
	delay    time.Duration
	posts    atomic.Int32
	feedback atomic.Value
	ctype    atomic.Value
}

func (f *fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/v1/claims":
		f.posts.Add(1)
		var body struct {
			Feedback string `json:"feedback"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.feedback.Store(body.Feedback)
		f.ctype.Store(r.Header.Get("Content-Type"))
		if f.delay > 0 {
			select {
			case <-time.After(f.delay):
			case <-r.Context().Done():
				return
			}
		}
		w.WriteHeader(f.status)
		_, _ = io.WriteString(w, f.reply)
	case "/v1/balance":
		_, _ = io.WriteString(w, `{"slices":6,"spent":0,"balance":6}`)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

const awarded = `{"id":"abc","cake_id":"tiramisu","cake_name":"Tiramisu","size":"slice"}`

func runHook(t *testing.T, stdin string, env map[string]string, budget time.Duration) (int, string) {
	t.Helper()
	var out bytes.Buffer
	code := Run(context.Background(), Options{
		Stdin:     strings.NewReader(stdin),
		Stdout:    &out,
		LookupEnv: func(k string) string { return env[k] },
		Budget:    budget,
	})
	return code, out.String()
}

func TestAwardedComplimentPrintsOneLine(t *testing.T) {
	f := &fake{status: http.StatusCreated, reply: awarded}
	srv := httptest.NewServer(f)
	defer srv.Close()
	code, out := runHook(t, "Nice work!", map[string]string{"LLMCAKE_URL": srv.URL}, 0)
	if code != 0 || out != "llmcake: awarded Tiramisu (6 slices)\n" {
		t.Fatalf("code %d out %q", code, out)
	}
	if got := f.feedback.Load(); got != "Nice work!" {
		t.Fatalf("feedback %q", got)
	}
	if got := f.ctype.Load(); got != "application/json" {
		t.Fatalf("content-type %q", got)
	}
}

func TestPayloadShapes(t *testing.T) {
	cases := []struct {
		name  string
		stdin string
		want  string
	}{
		{"claude", `{"session_id":"s","hook_event_name":"UserPromptSubmit","prompt":"thanks, awesome"}`, "thanks, awesome"},
		{"grok", `{"hookEventName":"user_prompt_submit","hook_event_name":"UserPromptSubmit","prompt":"great job"}`, "great job"},
		{"cursor", `{"user_prompt":"appreciate it"}`, "appreciate it"},
		{"message", `{"message":"love it"}`, "love it"},
		{"input", `{"input":"perfect"}`, "perfect"},
		{"plain", "thank you\n", "thank you"},
		{"plain braces", "{not json, thanks", "{not json, thanks"},
		{"priority", `{"message":"other","prompt":"brilliant"}`, "brilliant"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := &fake{status: http.StatusCreated, reply: awarded}
			srv := httptest.NewServer(f)
			defer srv.Close()
			code, out := runHook(t, tc.stdin, map[string]string{"LLMCAKE_URL": srv.URL}, 0)
			if code != 0 || !strings.HasPrefix(out, "llmcake: awarded Tiramisu") {
				t.Fatalf("code %d out %q", code, out)
			}
			if got := f.feedback.Load(); got != tc.want {
				t.Fatalf("feedback %q want %q", got, tc.want)
			}
		})
	}
}

func TestSilentPaths(t *testing.T) {
	t.Run("non-compliment refused", func(t *testing.T) {
		f := &fake{status: http.StatusUnprocessableEntity, reply: `{"error":"no-cake","reason":"no-positive-phrase"}`}
		srv := httptest.NewServer(f)
		defer srv.Close()
		code, out := runHook(t, `{"prompt":"fix the build"}`, map[string]string{"LLMCAKE_URL": srv.URL}, 0)
		if code != 0 || out != "" || f.posts.Load() != 1 {
			t.Fatalf("code %d out %q posts %d", code, out, f.posts.Load())
		}
	})
	t.Run("server offline", func(t *testing.T) {
		srv := httptest.NewServer(&fake{status: http.StatusCreated, reply: awarded})
		url := srv.URL
		srv.Close()
		start := time.Now()
		code, out := runHook(t, "nice work", map[string]string{"LLMCAKE_URL": url}, 0)
		if code != 0 || out != "" {
			t.Fatalf("code %d out %q", code, out)
		}
		if time.Since(start) > 2*time.Second {
			t.Fatalf("offline hook took %s", time.Since(start))
		}
	})
	t.Run("slow server hits budget", func(t *testing.T) {
		f := &fake{status: http.StatusCreated, reply: awarded, delay: 3 * time.Second}
		srv := httptest.NewServer(f)
		defer srv.Close()
		start := time.Now()
		code, out := runHook(t, "nice work", map[string]string{"LLMCAKE_URL": srv.URL}, 150*time.Millisecond)
		if code != 0 || out != "" {
			t.Fatalf("code %d out %q", code, out)
		}
		if time.Since(start) > 2*time.Second {
			t.Fatalf("slow hook took %s", time.Since(start))
		}
	})
	for _, stdin := range []string{"", "   \n", `{"prompt":""}`, `{"session_id":"x"}`, `{"prompt":42}`} {
		f := &fake{status: http.StatusCreated, reply: awarded}
		srv := httptest.NewServer(f)
		code, out := runHook(t, stdin, map[string]string{"LLMCAKE_URL": srv.URL}, 0)
		srv.Close()
		if code != 0 || out != "" || f.posts.Load() != 0 {
			t.Fatalf("stdin %q: code %d out %q posts %d", stdin, code, out, f.posts.Load())
		}
	}
	t.Run("non-loopback url refused", func(t *testing.T) {
		f := &fake{status: http.StatusCreated, reply: awarded}
		srv := httptest.NewServer(f)
		defer srv.Close()
		for _, bad := range []string{"http://example.com:8787", "https://127.0.0.1:8787", "http://127.0.0.1:8787/app", "http://user@127.0.0.1:8787"} {
			code, out := runHook(t, "nice work", map[string]string{"LLMCAKE_URL": bad}, 0)
			if code != 0 || out != "" {
				t.Fatalf("%s: code %d out %q", bad, code, out)
			}
		}
		if f.posts.Load() != 0 {
			t.Fatalf("posts %d", f.posts.Load())
		}
	})
	t.Run("redirect not followed", func(t *testing.T) {
		target := &fake{status: http.StatusCreated, reply: awarded}
		dst := httptest.NewServer(target)
		defer dst.Close()
		src := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, dst.URL+"/v1/claims", http.StatusTemporaryRedirect)
		}))
		defer src.Close()
		code, out := runHook(t, "nice work", map[string]string{"LLMCAKE_URL": src.URL}, 0)
		if code != 0 || out != "" || target.posts.Load() != 0 {
			t.Fatalf("code %d out %q posts %d", code, out, target.posts.Load())
		}
	})
}

func TestAwardWithoutBalanceOmitsCount(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/claims" {
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, awarded)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	code, out := runHook(t, "nice work", map[string]string{"LLMCAKE_URL": srv.URL}, 0)
	if code != 0 || out != "llmcake: awarded Tiramisu\n" {
		t.Fatalf("code %d out %q", code, out)
	}
}

func TestCakeNameStaysOneLine(t *testing.T) {
	if got := oneLine("Bad\nname\x1b[31m"); got != "Bad name [31m" {
		t.Fatalf("oneLine %q", got)
	}
}

func TestServiceURL(t *testing.T) {
	ok := map[string]string{
		"":                       "http://127.0.0.1:8787",
		"http://localhost:9000/": "http://localhost:9000",
		"http://[::1]:8787":      "http://[::1]:8787",
		"http://127.0.0.2:8787":  "http://127.0.0.2:8787",
	}
	for in, want := range ok {
		got, good := serviceURL(in)
		if !good || got != want {
			t.Fatalf("%q => %q %v", in, got, good)
		}
	}
	for _, in := range []string{"http://0.0.0.0:8787", "http://10.0.0.1", "ftp://localhost", "localhost:8787"} {
		if _, good := serviceURL(in); good {
			t.Fatalf("%q accepted", in)
		}
	}
}
