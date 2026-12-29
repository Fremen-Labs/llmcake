package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"llmcake/internal/cartridge"
	"llmcake/internal/cartridge/dungeon"
)

type arcadeTestSession struct {
	cartridge.SessionState
	NextResetAt string `json:"next_reset_at"`
	ResetTZ     string `json:"reset_tz"`
}

func arcadeTestServer(t *testing.T) (*httptest.Server, *Server) {
	t.Helper()
	tmp := t.TempDir()
	eng := realEngine(t, tmp)
	cur := time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)
	eng.SetClock(func() time.Time { return cur })
	for i := 0; i < 6; i++ {
		cur = cur.Add(30 * time.Minute)
		if _, err := eng.Claim(t.Context(), []string{
			"Excellent work completing the bakery report, thank you!",
			"Wonderful job fixing that tricky oven, I appreciate it!",
			"Amazing effort decorating the whole kitchen today, thanks!",
			"Brilliant work organizing the recipe collection, thank you!",
			"Fantastic progress on the pastry delivery system, cheers!",
			"Superb job cleaning up the flour storage, thank you!",
		}[i]); err != nil {
			t.Fatalf("claim: %v", err)
		}
	}
	srv := New(eng, "", nil)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return ts, srv
}

func arcadeRequest(t *testing.T, ts *httptest.Server, method, path, body string, out any) int {
	t.Helper()
	req, err := http.NewRequest(method, ts.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if out != nil {
		if err := json.Unmarshal(raw, out); err != nil {
			t.Fatalf("%s %s: status %d, body %s: %v", method, path, resp.StatusCode, raw, err)
		}
	}
	return resp.StatusCode
}

func TestDungeonHTTPResponsesMaskFogWithoutChangingStoredSession(t *testing.T) {
	ts, srv := arcadeTestServer(t)
	base := "/v1/cartridges/dungeon-crawler/sessions"

	check := func(label string, got arcadeTestSession) {
		t.Helper()
		stored, err := srv.cartridges.Store().GetSession(dungeon.CartridgeID, got.ID)
		if err != nil {
			t.Fatal(err)
		}
		var full, pub dungeon.State
		if err := json.Unmarshal(stored.State, &full); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(got.State, &pub); err != nil {
			t.Fatal(err)
		}
		known := func(x, y int) bool {
			return (y >= 0 && y < len(full.Explored) && x >= 0 && x < len(full.Explored[y]) && full.Explored[y][x] == '1') ||
				(y >= 0 && y < len(full.Visible) && x >= 0 && x < len(full.Visible[y]) && full.Visible[y][x] == '1')
		}
		if len(pub.Grid) != len(full.Grid) {
			t.Fatalf("%s: grid height %d, want %d", label, len(pub.Grid), len(full.Grid))
		}
		hidden := 0
		for y, row := range full.Grid {
			if len(pub.Grid[y]) != len(row) {
				t.Fatalf("%s: row %d width changed", label, y)
			}
			for x := 0; x < len(row); x++ {
				if known(x, y) {
					if pub.Grid[y][x] != row[x] {
						t.Fatalf("%s: known tile (%d,%d) changed", label, x, y)
					}
					continue
				}
				hidden++
				if string(pub.Grid[y][x]) != dungeon.FogTile {
					t.Fatalf("%s: unexplored tile (%d,%d) leaked as %q", label, x, y, pub.Grid[y][x])
				}
				if strings.ContainsRune(dungeon.FogTile, rune(row[x])) {
					t.Fatalf("%s: stored tile (%d,%d) was mutated", label, x, y)
				}
			}
		}
		if hidden == 0 {
			t.Fatalf("%s: expected some unexplored tiles", label)
		}
		wantEnemies := 0
		for _, e := range full.Enemies {
			if known(e.X, e.Y) {
				wantEnemies++
			}
		}
		for _, e := range pub.Enemies {
			if !known(e.X, e.Y) {
				t.Fatalf("%s: hidden enemy %s leaked at (%d,%d)", label, e.Name, e.X, e.Y)
			}
		}
		if len(pub.Enemies) != wantEnemies {
			t.Fatalf("%s: got %d enemies, want %d", label, len(pub.Enemies), wantEnemies)
		}
		if p := full.ActivePuzzle; p != nil && !known(p.X, p.Y) && pub.ActivePuzzle != nil {
			t.Fatalf("%s: hidden puzzle leaked", label)
		}
		if !known(full.StairsX, full.StairsY) && (pub.StairsX != 0 || pub.StairsY != 0) {
			t.Fatalf("%s: hidden stairs leaked", label)
		}
	}

	var started arcadeTestSession
	if code := arcadeRequest(t, ts, "POST", base, "{\"player_name\":\"FogTester\",\"seed_override\":42}", &started); code != http.StatusCreated {
		t.Fatalf("start status %d", code)
	}
	// Plant a hidden enemy so the test always covers entity masking.
	stored, err := srv.cartridges.Store().GetSession(dungeon.CartridgeID, started.ID)
	if err != nil {
		t.Fatal(err)
	}
	var st dungeon.State
	if err := json.Unmarshal(stored.State, &st); err != nil {
		t.Fatal(err)
	}
	check("start", started)

	planted := false
	for y := len(st.Grid) - 1; y >= 0 && !planted; y-- {
		for x := len(st.Grid[y]) - 1; x >= 0; x-- {
			if st.Explored[y][x] != '1' && (len(st.Visible) <= y || st.Visible[y][x] != '1') {
				st.Enemies = append(st.Enemies, dungeon.Enemy{ID: "hidden-test-enemy", Name: "Hidden Test Macaron", X: x, Y: y, HP: 10, MaxHP: 10})
				planted = true
				break
			}
		}
	}
	raw, _ := json.Marshal(st)
	stored.State = raw
	if err := srv.cartridges.Store().SaveSession(stored); err != nil {
		t.Fatal(err)
	}
	before, _ := srv.cartridges.Store().GetSession(dungeon.CartridgeID, started.ID)

	var got arcadeTestSession
	path := base + "/" + started.ID
	if code := arcadeRequest(t, ts, "GET", path, "", &got); code != http.StatusOK {
		t.Fatalf("get status %d", code)
	}
	check("get", got)
	var gotState dungeon.State
	_ = json.Unmarshal(got.State, &gotState)
	for _, e := range gotState.Enemies {
		if e.ID == "hidden-test-enemy" {
			t.Fatal("planted hidden enemy leaked")
		}
	}
	after, _ := srv.cartridges.Store().GetSession(dungeon.CartridgeID, started.ID)
	if !bytes.Equal(before.State, after.State) {
		t.Fatal("GET changed the stored session")
	}

	var acted struct {
		Session     arcadeTestSession `json:"session"`
		NextResetAt string            `json:"next_reset_at"`
		ResetTZ     string            `json:"reset_tz"`
	}
	if code := arcadeRequest(t, ts, "POST", path+"/actions", "{\"type\":\"wait\",\"tz\":\"America/New_York\"}", &acted); code != http.StatusOK {
		t.Fatalf("action status %d", code)
	}
	check("action", acted.Session)
	if acted.ResetTZ != "America/New_York" || acted.NextResetAt == "" {
		t.Fatalf("action reset info: %q %q", acted.NextResetAt, acted.ResetTZ)
	}
}

func TestDailyAndSessionHTTPTimezone(t *testing.T) {
	ts, _ := arcadeTestServer(t)
	for _, tc := range []struct{ tz, want string }{
		{"America/New_York", "America/New_York"},
		{"Not/AZone", "UTC"},
		{"", "UTC"},
	} {
		var daily dailyChallengeJSON
		if code := arcadeRequest(t, ts, "GET", "/v1/cartridges/daily?tz="+tc.tz, "", &daily); code != 200 {
			t.Fatalf("daily status %d", code)
		}
		day, _, _ := cartridge.LocalDay(time.Now(), tc.tz)
		seed, code := cartridge.DailySeed(dungeon.CartridgeID, day)
		if daily.ResetTZ != tc.want || daily.DateUTC != day || daily.DungeonSeedCode != code {
			t.Fatalf("daily tz %q: %+v", tc.tz, daily)
		}
		if _, err := time.Parse(time.RFC3339, daily.NextResetAt); err != nil {
			t.Fatalf("next_reset_at %q: %v", daily.NextResetAt, err)
		}
		var sess arcadeTestSession
		if status := arcadeRequest(t, ts, "POST", "/v1/cartridges/dungeon-crawler/sessions", "{\"daily\":true,\"tz\":\""+tc.tz+"\"}", &sess); status != http.StatusCreated {
			t.Fatalf("start status %d", status)
		}
		if sess.Seed != seed || sess.DailyDate != day || sess.ResetTZ != tc.want || sess.NextResetAt == "" {
			t.Fatalf("session tz %q: day %s seed %d reset %s %s", tc.tz, sess.DailyDate, sess.Seed, sess.ResetTZ, sess.NextResetAt)
		}
	}
}

func TestEveryAdvertisedAvatarAnimationIsAccepted(t *testing.T) {
	ts := httptest.NewServer(New(stubEngine(t), "", ioDiscard()).Handler())
	t.Cleanup(ts.Close)
	var state avatarStateJSON
	if code := arcadeRequest(t, ts, "GET", "/v1/avatar/state", "", &state); code != 200 {
		t.Fatalf("state status %d", code)
	}
	if _, ok := state.Animations["wave"]; !ok {
		t.Fatalf("wave not advertised: %+v", state.Animations)
	}
	for clip := range state.Animations {
		if !knownAvatarClip(clip) {
			t.Errorf("advertised animation %q is not a known clip", clip)
		}
		for _, path := range []string{
			"/v1/avatar/sprites/" + state.Character.ID + "/" + clip + ".png",
			"/v1/avatar/sprite.png?action=" + clip,
		} {
			resp, err := http.Get(ts.URL + path)
			if err != nil {
				t.Fatal(err)
			}
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "image/png" {
				t.Errorf("%s: status %d type %s body %.100s", path, resp.StatusCode, resp.Header.Get("Content-Type"), body)
			}
		}
	}
}
