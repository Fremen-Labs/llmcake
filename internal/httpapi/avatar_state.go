package httpapi

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"time"
	"unicode"

	"llmcake/data"
	"llmcake/internal/gear"
	"llmcake/internal/jsonx"
	"llmcake/internal/ledger"
)

type avatarStateCharacter struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
}

type avatarStateLedger struct {
	LifetimeSlices int    `json:"lifetime_slices"`
	BalanceSlices  int    `json:"balance_slices"`
	FullCakes      int    `json:"full_cakes"`
	BakerRank      int    `json:"baker_rank"`
	BakerRankTitle string `json:"baker_rank_title"`
	LastSeq        uint64 `json:"last_seq"`
}

type avatarStateTreat struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	ExpiresUnixMs int64  `json:"expires_unix_ms"`
}

type avatarStateChip struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type avatarStateJSON struct {
	Character     avatarStateCharacter       `json:"character"`
	Animations    map[string]data.AvatarClip `json:"animations,omitempty"`
	Ledger        avatarStateLedger          `json:"ledger"`
	ActiveTreats  []avatarStateTreat         `json:"active_treats"`
	EquippedItems map[string]avatarStateChip `json:"equipped_items"`
	StateHash     string                     `json:"state_hash"`
}

func (s *Server) avatarState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	st, err := s.buildAvatarState(r)
	if err != nil {
		s.claimErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, st, "")
}

func (s *Server) avatarEvents(w http.ResponseWriter, r *http.Request) {
	s.events(w, r)
}

func (s *Server) avatarSpriteCurrent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	clip := strings.TrimSuffix(r.URL.Query().Get("action"), ".png")
	if clip == "" {
		clip = "idle"
	}
	if clip != "idle" && clip != "wave" && clip != "celebrate" {
		s.writeErr(w, http.StatusNotFound, "not-found", "")
		return
	}
	st, err := gear.Load(s.backend.Home())
	if err != nil {
		s.writeErr(w, http.StatusInternalServerError, "internal", "")
		return
	}
	id := gear.ResolveAvatar(s.backend.Home(), st).Character
	body := avatarSpriteBytes(id, clip)
	if len(body) == 0 {
		s.writeErr(w, http.StatusNotFound, "not-found", "")
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Content-Security-Policy", "default-src 'none'")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(body)
	}
}

func (s *Server) buildAvatarState(r *http.Request) (avatarStateJSON, error) {
	list, err := s.backend.List(r.Context())
	if err != nil {
		return avatarStateJSON{}, err
	}
	gst, err := gear.Load(s.backend.Home())
	if err != nil {
		return avatarStateJSON{}, err
	}
	av := gear.ResolveAvatar(s.backend.Home(), gst)
	bal := buildBalance(list.Records, gst.Spent, time.Now())
	char := avatarStateCharacter{ID: av.Character, DisplayName: sanitizeDisplayName(av.Character)}
	var anims map[string]data.AvatarClip
	if chars, err := data.AvatarCharacters(); err == nil {
		for _, c := range chars {
			if c.ID == av.Character {
				char.DisplayName = sanitizeDisplayName(c.DisplayName)
				anims = c.Animations
				break
			}
		}
	}
	treats := []avatarStateTreat{}
	now := time.Now()
	for _, tr := range gear.DecorateTreats(gst, now) {
		if !tr.Active {
			continue
		}
		treats = append(treats, avatarStateTreat{ID: tr.ID, Name: tr.Name, ExpiresUnixMs: tr.ExpiresUnixMs})
	}
	equipped := map[string]avatarStateChip{}
	for _, slot := range gear.AvatarSlots {
		id := slotValue(av.EquippedItems, slot)
		chip := avatarStateChip{}
		if id != "" {
			chip.ID = id
			if it, err := gear.Lookup(id); err == nil {
				chip.Name = it.Name
			}
		}
		equipped[slot] = chip
	}
	out := avatarStateJSON{
		Character:  char,
		Animations: anims,
		Ledger: avatarStateLedger{
			LifetimeSlices: bal.Slices,
			BalanceSlices:  bal.Balance,
			FullCakes:      bal.FullCakes,
			BakerRank:      bal.BakerRank,
			BakerRankTitle: bal.BakerRankTitle,
			LastSeq:        maxLedgerSeq(list.Records),
		},
		ActiveTreats:  treats,
		EquippedItems: equipped,
	}
	out.StateHash = avatarStateHash(out)
	return out, nil
}

func slotValue(eq gear.EquippedItems, slot string) string {
	switch slot {
	case "hair":
		return eq.Hair
	case "neck_tattoo":
		return eq.NeckTattoo
	case "clothing":
		return eq.Clothing
	case "held_prop":
		return eq.HeldProp
	case "bottoms":
		return eq.Bottoms
	default:
		return ""
	}
}

func maxLedgerSeq(records []ledger.Record) uint64 {
	var max uint64
	for _, rec := range records {
		if rec.Seq > max {
			max = rec.Seq
		}
	}
	return max
}

func sanitizeDisplayName(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r == unicode.ReplacementChar || unicode.IsControl(r) {
			continue
		}
		b.WriteRune(r)
	}
	out := strings.TrimSpace(b.String())
	if out == "" {
		return "Avatar"
	}
	runes := []rune(out)
	if len(runes) > 64 {
		return string(runes[:64])
	}
	return out
}

func avatarStateHash(st avatarStateJSON) string {
	st.StateHash = ""
	raw, err := jsonx.Encode(st)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:8])
}
