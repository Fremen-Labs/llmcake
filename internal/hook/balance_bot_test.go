package hook

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestBalanceLookupUsesClaimingBot(t *testing.T) {
	var gotQuery atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/claims" {
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, awarded)
			return
		}
		gotQuery.Store(r.URL.Query().Get("bot_id"))
		if r.URL.Query().Get("bot_id") == "bot-a" {
			_, _ = io.WriteString(w, `{"bot_id":"bot-a","balance":3}`)
			return
		}
		_, _ = io.WriteString(w, `{"bot_id":"default","balance":0}`)
	}))
	defer srv.Close()

	code, out := runHook(t, "nice work", map[string]string{"LLMCAKE_URL": srv.URL, "LLMCAKE_BOT_ID": "bot-a", "LLMCAKE_BOT_NAME": "Bot A"}, 2*time.Second)
	if code != 0 || out != "llmcake: awarded Tiramisu (3 slices)\n" {
		t.Fatalf("bot-a: code %d out %q", code, out)
	}
	if q, _ := gotQuery.Load().(string); q != "bot-a" {
		t.Fatalf("balance bot_id query %q, want bot-a", q)
	}

	// The default baker keeps the plain /v1/balance lookup.
	gotQuery.Store("")
	code, out = runHook(t, "thank you", map[string]string{"LLMCAKE_URL": srv.URL}, 2*time.Second)
	if code != 0 || out != "llmcake: awarded Tiramisu (0 slices)\n" {
		t.Fatalf("default: code %d out %q", code, out)
	}
	if q, _ := gotQuery.Load().(string); q != "" {
		t.Fatalf("default balance query %q, want empty", q)
	}
}
