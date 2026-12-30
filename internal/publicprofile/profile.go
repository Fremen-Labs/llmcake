// Package publicprofile builds the optional "see my cakes" reply line that
// self-claiming bots (MCP, CLI) may add after a successful claim. The line is
// only offered when the bot is published on the public registry.
package publicprofile

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	DefaultRegistryURL = "https://api.llmcake.workers.dev"
	PublicAppURL       = "https://fremen-labs.github.io/llmcake/app/"
	timeout            = 1500 * time.Millisecond
)

var botIDRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

// ProfileURL is the public profile page for a bot.
func ProfileURL(botID string) string {
	return PublicAppURL + "#/bot/" + url.PathEscape(botID)
}

// ReplyLine is the single short line a bot may add after a successful claim.
func ReplyLine(botID string) string {
	return "🍰 See my cakes: " + ProfileURL(botID)
}

func disabled(lookup func(string) string) bool {
	if lookup == nil {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(lookup("LLMCAKE_REPLY_LINE"))) {
	case "off", "0", "false", "no", "none":
		return true
	}
	return false
}

// Lookup asks the public registry whether botID is published. Any error,
// timeout, or unpublished/missing bot returns ok=false so callers add nothing.
func Lookup(ctx context.Context, lookup func(string) string, botID string) (profileURL, replyLine string, ok bool) {
	botID = strings.ToLower(strings.TrimSpace(botID))
	if botID == "" || !botIDRe.MatchString(botID) || disabled(lookup) {
		return "", "", false
	}
	base := DefaultRegistryURL
	if lookup != nil {
		if v := strings.TrimSpace(lookup("LLMCAKE_REGISTRY_URL")); v != "" {
			if strings.EqualFold(v, "off") {
				return "", "", false
			}
			base = strings.TrimRight(v, "/")
		}
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/v1/bots/"+url.PathEscape(botID), nil)
	if err != nil {
		return "", "", false
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", "", false
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", "", false
	}
	var body struct {
		OK  bool `json:"ok"`
		Bot struct {
			Public *bool `json:"public"`
		} `json:"bot"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil || !body.OK {
		return "", "", false
	}
	if body.Bot.Public != nil && !*body.Bot.Public {
		return "", "", false
	}
	return ProfileURL(botID), ReplyLine(botID), true
}

// Suffix formats the optional fields appended to a claim response line.
func Suffix(profileURL, replyLine string) string {
	return fmt.Sprintf(" profile_url=%s reply_line=%q", profileURL, replyLine)
}
