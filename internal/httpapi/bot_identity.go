package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"
)

// maxBotIdentityLen bounds bot ids and names accepted on a claim.
const maxBotIdentityLen = 64

// claimIdentityJSON lists every field a caller may use to name the bot that
// earned a slice. bot_id / bot_name are canonical; the rest are aliases.
type claimIdentityJSON struct {
	BotID     string          `json:"bot_id"`
	BotName   string          `json:"bot_name"`
	BotIDCaml string          `json:"botId"`
	BotNmCaml string          `json:"botName"`
	Bot       json.RawMessage `json:"bot"`
	Agent     json.RawMessage `json:"agent"`
	AgentID   string          `json:"agent_id"`
	AgentName string          `json:"agent_name"`
}

// claimBotIdentity resolves the bot identity for POST /v1/claims from the JSON
// body (bot_id, bot_name, and the aliases botId, botName, bot, agent,
// agent_id, agent_name) and, when the body names no bot, from the headers
// X-Bot-Id / X-Bot-Name (or X-LLMCake-Bot-Id / X-LLMCake-Bot-Name, or X-Bot
// for a bare name).
//
// Ids are normalized to a lowercase slug and a name without an id derives a
// stable slug id, so every distinct bot becomes its own row in GET /v1/bots.
// No identity returns "", "" and the claim stays with the default baker.
func claimBotIdentity(body []byte, h http.Header) (string, string) {
	var m claimIdentityJSON
	_ = json.Unmarshal(body, &m)
	id := firstNonEmpty(m.BotID, m.BotIDCaml, m.AgentID)
	name := firstNonEmpty(m.BotName, m.BotNmCaml, m.AgentName)
	for _, raw := range []json.RawMessage{m.Bot, m.Agent} {
		if len(raw) == 0 || (id != "" && name != "") {
			continue
		}
		bid, bname := identityFromRaw(raw)
		if id == "" {
			id = bid
		}
		if name == "" {
			name = bname
		}
	}
	if id == "" && name == "" && h != nil {
		id = firstNonEmpty(h.Get("X-Bot-Id"), h.Get("X-LLMCake-Bot-Id"))
		name = firstNonEmpty(h.Get("X-Bot-Name"), h.Get("X-LLMCake-Bot-Name"))
		if id == "" && name == "" {
			name = h.Get("X-Bot")
		}
	}
	id = cleanIdentity(id)
	name = cleanIdentity(name)
	if id == "" && name == "" {
		return "", ""
	}
	if id == "" {
		id = name
	}
	id = slugBotID(id)
	if id == "" {
		// Nothing slug-able (for example punctuation only); stay stable anyway.
		id = "bot-" + shortHash(name+id)
	}
	if name == "" {
		name = id
	}
	return id, name
}

func identityFromRaw(raw json.RawMessage) (string, string) {
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return "", s
	}
	var obj struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		BotID   string `json:"bot_id"`
		BotName string `json:"bot_name"`
	}
	if err := json.Unmarshal(raw, &obj); err == nil {
		return firstNonEmpty(obj.BotID, obj.ID), firstNonEmpty(obj.BotName, obj.Name)
	}
	return "", ""
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func cleanIdentity(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > maxBotIdentityLen {
		s = string([]rune(s)[:maxBotIdentityLen])
	}
	return strings.TrimSpace(s)
}

// slugBotID lowercases and turns runs of other characters into single dashes.
func slugBotID(s string) string {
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

func shortHash(s string) string {
	var h uint32 = 2166136261
	for i := 0; i < len(s); i++ {
		h ^= uint32(s[i])
		h *= 16777619
	}
	const digits = "0123456789abcdef"
	out := make([]byte, 8)
	for i := 7; i >= 0; i-- {
		out[i] = digits[h&0xf]
		h >>= 4
	}
	return string(out)
}
