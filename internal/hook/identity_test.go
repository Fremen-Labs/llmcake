package hook

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestHookBotAttribution(t *testing.T) {
	cases := []struct {
		name     string
		stdin    string
		env      map[string]string
		wantID   string
		wantName string
	}{
		{"cursor payload", `{"hook_event_name":"beforeSubmitPrompt","cursor_version":"2.0","prompt":"nice work"}`, nil, "cursor", "Cursor"},
		{"cursor env", "nice work", map[string]string{"CURSOR_CONVERSATION_ID": "c"}, "cursor", "Cursor"},
		{"claude env", `{"session_id":"s","transcript_path":"/tmp/t.jsonl","hook_event_name":"UserPromptSubmit","prompt":"thank you"}`, map[string]string{"CLAUDECODE": "1"}, "claude-code", "Claude Code"},
		{"grok env", `{"hookEventName":"user_prompt_submit","hook_event_name":"UserPromptSubmit","prompt":"great job"}`, map[string]string{"GROK_SESSION_ID": "g"}, "grok", "Grok"},
		{"payload bot", `{"cursor_version":"2","bot_id":"releaseflow-engineering","bot_name":"ReleaseFlow Engineering","prompt":"awesome"}`, nil, "releaseflow-engineering", "ReleaseFlow Engineering"},
		{"env override", `{"cursor_version":"2","bot_name":"Docs Bot","prompt":"perfect"}`, map[string]string{"LLMCAKE_BOT_ID": "paladin", "LLMCAKE_BOT_NAME": "Paladin"}, "paladin", "Paladin"},
		{"unknown host stays default", `{"prompt":"love it"}`, nil, "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var got atomic.Value
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/v1/claims" {
					var body map[string]string
					raw, _ := io.ReadAll(r.Body)
					_ = json.Unmarshal(raw, &body)
					got.Store(body)
					w.WriteHeader(http.StatusCreated)
					_, _ = io.WriteString(w, awarded)
					return
				}
				_, _ = io.WriteString(w, `{"balance":6}`)
			}))
			defer srv.Close()
			env := map[string]string{"LLMCAKE_URL": srv.URL}
			for k, v := range c.env {
				env[k] = v
			}
			code, out := runHook(t, c.stdin, env, 2*time.Second)
			if code != 0 || out == "" {
				t.Fatalf("code %d out %q", code, out)
			}
			body, _ := got.Load().(map[string]string)
			if body["bot_id"] != c.wantID || body["bot_name"] != c.wantName {
				t.Fatalf("posted bot %q/%q want %q/%q (body %v)", body["bot_id"], body["bot_name"], c.wantID, c.wantName, body)
			}
		})
	}
}
