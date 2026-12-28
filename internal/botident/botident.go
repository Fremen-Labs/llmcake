// Package botident resolves which bot a slice is credited to when the
// caller did not name one explicitly, so a fresh install attributes MCP,
// prompt-hook, and CLI claims to the agent host that made them instead of
// collapsing every bot into the default baker.
package botident

import (
	"encoding/json"
	"strings"
	"unicode"
	"unicode/utf8"
)

// MaxLen bounds a bot id or name.
const MaxLen = 64

// Identity is a normalized bot id (lowercase slug) and display name.
type Identity struct {
	ID   string
	Name string
}

// Empty reports whether neither field is set.
func (i Identity) Empty() bool { return i.ID == "" && i.Name == "" }

// known maps host slugs to the id and display name shown in the bakery.
var known = []struct {
	match func(slug string) bool
	id    Identity
}{
	{func(s string) bool { return s == "cursor" || strings.HasPrefix(s, "cursor-") }, Identity{"cursor", "Cursor"}},
	{func(s string) bool {
		return s == "claude" || s == "claudecode" || s == "claude-code" || strings.HasPrefix(s, "claude-code-")
	}, Identity{"claude-code", "Claude Code"}},
	{func(s string) bool { return s == "grok" || strings.HasPrefix(s, "grok-") }, Identity{"grok", "Grok"}},
}

// Clean strips control characters, collapses whitespace, and bounds length.
func Clean(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > MaxLen {
		s = string([]rune(s)[:MaxLen])
	}
	return strings.TrimSpace(s)
}

// Slug lowercases and turns runs of other characters into single dashes.
func Slug(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_':
			b.WriteRune(r)
			dash = false
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			dash = false
		default:
			if b.Len() > 0 && !dash {
				b.WriteByte('-')
				dash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

// Normalize cleans an id/name pair. A missing id is derived from the name
// (or vice versa). Known hosts get their canonical id and display name when
// the caller gave only one side, e.g. "claude-code" -> claude-code / "Claude Code".
func Normalize(id, name string) Identity {
	id, name = Clean(id), Clean(name)
	if id == "" && name == "" {
		return Identity{}
	}
	if id == "" {
		id = name
	}
	slug := Slug(id)
	if slug == "" {
		slug = Slug(name)
	}
	if slug == "" {
		return Identity{}
	}
	if name == "" {
		for _, k := range known {
			if k.match(slug) {
				return k.id
			}
		}
		name = id
	}
	if idClean := Slug(id); idClean != "" {
		slug = idClean
	}
	return Identity{ID: slug, Name: name}
}

// FromClientName turns an MCP initialize clientInfo.name into an identity.
func FromClientName(name string) Identity {
	name = Clean(name)
	if name == "" {
		return Identity{}
	}
	slug := Slug(name)
	for _, k := range known {
		if k.match(slug) {
			return k.id
		}
	}
	if slug == "" {
		return Identity{}
	}
	display := name
	if name == strings.ToLower(name) && !strings.ContainsAny(name, " ") {
		display = titleSlug(slug)
	}
	return Identity{ID: slug, Name: display}
}

func titleSlug(slug string) string {
	parts := strings.Split(slug, "-")
	for i, p := range parts {
		if p == "" {
			continue
		}
		r := []rune(p)
		r[0] = unicode.ToUpper(r[0])
		parts[i] = string(r)
	}
	return strings.Join(parts, " ")
}

func envSet(lookup func(string) string, keys ...string) bool {
	if lookup == nil {
		return false
	}
	for _, k := range keys {
		if strings.TrimSpace(lookup(k)) != "" {
			return true
		}
	}
	return false
}

// HostFromEnv detects the agent host from environment markers it sets for
// the processes it launches. Cursor is checked first because its agent
// terminals can also inherit other tools' variables.
func HostFromEnv(lookup func(string) string) Identity {
	switch {
	case envSet(lookup, "CURSOR_AGENT", "CURSOR_CONVERSATION_ID", "CURSOR_TRACE_ID", "CURSOR_VERSION", "CURSOR_SESSION_ID"):
		return Identity{"cursor", "Cursor"}
	case envSet(lookup, "CLAUDECODE", "CLAUDE_CODE", "CLAUDE_PROJECT_DIR", "CLAUDE_CODE_ENTRYPOINT", "CLAUDE_PLUGIN_ROOT"):
		return Identity{"claude-code", "Claude Code"}
	case envSet(lookup, "GROK_SESSION_ID", "GROK_HOME", "GROK_BUILD", "GROK_AGENT", "GROK_HOOK_EVENT", "GROK_WORKSPACE"):
		return Identity{"grok", "Grok"}
	}
	return Identity{}
}

// FromEnv returns the explicit LLMCAKE_BOT_ID / LLMCAKE_BOT_NAME identity.
func FromEnv(lookup func(string) string) Identity {
	if lookup == nil {
		return Identity{}
	}
	return Normalize(lookup("LLMCAKE_BOT_ID"), lookup("LLMCAKE_BOT_NAME"))
}

// payload is the subset of a hook payload used for attribution.
type payload struct {
	BotID     string          `json:"bot_id"`
	BotName   string          `json:"bot_name"`
	BotIDCam  string          `json:"botId"`
	BotNmCam  string          `json:"botName"`
	AgentID   string          `json:"agent_id"`
	AgentName string          `json:"agent_name"`
	Bot       json.RawMessage `json:"bot"`
	Agent     json.RawMessage `json:"agent"`
	Client    json.RawMessage `json:"client"`
	Host      string          `json:"host"`
	Source    string          `json:"source_app"`

	CursorVersion string `json:"cursor_version"`
	HookEvent     string `json:"hook_event_name"`
	HookEventCam  string `json:"hookEventName"`
	Transcript    string `json:"transcript_path"`
}

func rawIdentity(raw json.RawMessage) (string, string) {
	if len(raw) == 0 {
		return "", ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return "", s
	}
	var obj struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		BotID   string `json:"bot_id"`
		BotName string `json:"bot_name"`
	}
	if json.Unmarshal(raw, &obj) == nil {
		return first(obj.BotID, obj.ID), first(obj.BotName, obj.Name)
	}
	return "", ""
}

func first(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func parsePayload(raw []byte) (payload, bool) {
	t := strings.TrimSpace(strings.TrimPrefix(string(raw), "\uFEFF"))
	if t == "" || t[0] != '{' {
		return payload{}, false
	}
	var p payload
	if json.Unmarshal([]byte(t), &p) != nil {
		return payload{}, false
	}
	return p, true
}

// PayloadBot returns bot identity fields a hook payload names explicitly.
func PayloadBot(raw []byte) Identity {
	p, ok := parsePayload(raw)
	if !ok {
		return Identity{}
	}
	id := first(p.BotID, p.BotIDCam, p.AgentID)
	name := first(p.BotName, p.BotNmCam, p.AgentName)
	for _, r := range []json.RawMessage{p.Bot, p.Agent} {
		if id != "" && name != "" {
			break
		}
		rid, rname := rawIdentity(r)
		id, name = first(id, rid), first(name, rname)
	}
	return Normalize(id, name)
}

// PayloadHost detects the agent host from markers in a hook payload.
func PayloadHost(raw []byte) Identity {
	p, ok := parsePayload(raw)
	if !ok {
		return Identity{}
	}
	if strings.TrimSpace(p.CursorVersion) != "" || strings.EqualFold(strings.TrimSpace(p.HookEvent), "beforeSubmitPrompt") {
		return Identity{"cursor", "Cursor"}
	}
	for _, marker := range []string{p.Host, p.Source} {
		if id := FromClientName(marker); !id.Empty() && (id.ID == "cursor" || id.ID == "claude-code" || id.ID == "grok") {
			return id
		}
	}
	if cid, _ := rawIdentity(p.Client); cid != "" || len(p.Client) > 0 {
		_, cname := rawIdentity(p.Client)
		var s string
		if json.Unmarshal(p.Client, &s) == nil {
			cname = s
		}
		if id := FromClientName(first(cname, cid)); id.ID == "cursor" || id.ID == "claude-code" || id.ID == "grok" {
			return id
		}
	}
	if strings.Contains(p.Transcript, "/.claude/") || strings.Contains(p.Transcript, "\\.claude\\") {
		return Identity{"claude-code", "Claude Code"}
	}
	if strings.Contains(p.Transcript, "/.grok/") {
		return Identity{"grok", "Grok"}
	}
	return Identity{}
}

// ResolveHook picks the identity for a prompt hook claim:
// LLMCAKE_BOT_ID/LLMCAKE_BOT_NAME, then explicit bot fields in the payload,
// then the host detected from the payload, then the host detected from env.
func ResolveHook(raw []byte, lookup func(string) string) Identity {
	if id := FromEnv(lookup); !id.Empty() {
		return id
	}
	if id := PayloadBot(raw); !id.Empty() {
		return id
	}
	if id := PayloadHost(raw); !id.Empty() {
		return id
	}
	return HostFromEnv(lookup)
}

// ResolveCLI picks the identity for "llmcake claim": explicit env, then host env.
func ResolveCLI(lookup func(string) string) Identity {
	if id := FromEnv(lookup); !id.Empty() {
		return id
	}
	return HostFromEnv(lookup)
}
