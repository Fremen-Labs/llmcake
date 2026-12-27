package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func newTestServerWithSlices(t *testing.T, slices int) *httptest.Server {
	t.Helper()
	home := t.TempDir()
	eng := realEngine(t, home)
	cur := time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)
	eng.SetClock(func() time.Time { return cur })
	for i := 0; i < slices; i++ {
		cur = cur.Add(30 * time.Minute)
		msg := fmt.Sprintf("Excellent work completing task #%d cleanly, thank you!", i+1)
		if _, err := eng.Claim(t.Context(), msg); err != nil {
			t.Fatalf("claim %d: %v", i, err)
		}
	}
	srv := New(eng, "", nil)
	return httptest.NewServer(srv.Handler())
}

func TestCartridgesHTTPFlow(t *testing.T) {
	ts := newTestServerWithSlices(t, 12)
	defer ts.Close()

	// 1. List visible cartridges (hidden MUD excluded by default).
	resp, err := http.Get(ts.URL + "/v1/cartridges")
	if err != nil {
		t.Fatalf("GET /v1/cartridges: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var listBody struct {
		SlicesEarned int `json:"slices_earned"`
		Cartridges   []struct {
			ID       string `json:"id"`
			Unlocked bool   `json:"unlocked"`
			Hidden   bool   `json:"hidden"`
		} `json:"cartridges"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&listBody); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if listBody.SlicesEarned != 12 || len(listBody.Cartridges) != 1 {
		t.Fatalf("expected 12 slices and 1 visible cartridge, got %+v", listBody)
	}

	// 2. Include hidden cartridges reveals hidden-mud.
	respH, err := http.Get(ts.URL + "/v1/cartridges?include_hidden=true")
	if err != nil {
		t.Fatalf("GET include_hidden: %v", err)
	}
	defer func() { _ = respH.Body.Close() }()
	var listAll struct {
		Cartridges []struct {
			ID string `json:"id"`
		} `json:"cartridges"`
	}
	if err := json.NewDecoder(respH.Body).Decode(&listAll); err != nil {
		t.Fatalf("decode hidden list: %v", err)
	}
	if len(listAll.Cartridges) != 2 {
		t.Fatalf("expected 2 cartridges with include_hidden=true, got %d", len(listAll.Cartridges))
	}

	// 3. Unlock dungeon-crawler.
	uResp, err := http.Post(ts.URL+"/v1/cartridges/dungeon-crawler/unlock", "application/json", bytes.NewReader([]byte("{}")))
	if err != nil {
		t.Fatalf("unlock: %v", err)
	}
	defer func() { _ = uResp.Body.Close() }()
	if uResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on unlock, got %d", uResp.StatusCode)
	}

	// 4. Start a dungeon session.
	sResp, err := http.Post(ts.URL+"/v1/cartridges/dungeon-crawler/sessions", "application/json", bytes.NewReader([]byte("{\"player_name\":\"Bimble\",\"avatar_id\":\"cyber-pastry\"}")))
	if err != nil {
		t.Fatalf("start session: %v", err)
	}
	defer func() { _ = sResp.Body.Close() }()
	if sResp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 on session start, got %d", sResp.StatusCode)
	}
	var sess struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(sResp.Body).Decode(&sess); err != nil {
		t.Fatalf("decode session: %v", err)
	}
	if sess.ID == "" {
		t.Fatalf("expected non-empty session id")
	}

	// 5. Execute an action.
	aResp, err := http.Post(ts.URL+"/v1/cartridges/dungeon-crawler/sessions/"+sess.ID+"/actions", "application/json", bytes.NewReader([]byte("{\"type\":\"move\",\"dir\":\"e\"}")))
	if err != nil {
		t.Fatalf("action: %v", err)
	}
	defer func() { _ = aResp.Body.Close() }()
	if aResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on action, got %d", aResp.StatusCode)
	}

	// 6. Start a hidden MUD session and run commands.
	mResp, err := http.Post(ts.URL+"/v1/cartridges/hidden-mud/sessions", "application/json", bytes.NewReader([]byte("{\"player_name\":\"Bimble\",\"avatar_id\":\"baker-knight\"}")))
	if err != nil {
		t.Fatalf("start mud session: %v", err)
	}
	defer func() { _ = mResp.Body.Close() }()
	if mResp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 on mud start, got %d", mResp.StatusCode)
	}
	var mSess struct {
		ID          string   `json:"id"`
		AvatarASCII []string `json:"avatar_ascii"`
	}
	if err := json.NewDecoder(mResp.Body).Decode(&mSess); err != nil {
		t.Fatalf("decode mud session: %v", err)
	}
	if mSess.ID == "" || len(mSess.AvatarASCII) == 0 {
		t.Fatalf("expected mud session with ASCII avatar")
	}

	// 7. Leaderboard endpoint returns 200.
	lbResp, err := http.Get(ts.URL + "/v1/cartridges/dungeon-crawler/leaderboard")
	if err != nil {
		t.Fatalf("leaderboard: %v", err)
	}
	defer func() { _ = lbResp.Body.Close() }()
	if lbResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on leaderboard, got %d", lbResp.StatusCode)
	}
}

func TestCartridgeExpandSpendsWalletBalance(t *testing.T) {
	ts := newTestServerWithSlices(t, 12)
	defer ts.Close()

	// Purchase crypt_size tier 1 (costs 2 slices)
	resp, err := http.Post(ts.URL+"/v1/cartridges/dungeon-crawler/expand", "application/json", bytes.NewReader([]byte("{\"upgrade\":\"crypt_size\"}")))
	if err != nil {
		t.Fatalf("POST expand: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on expand, got %d", resp.StatusCode)
	}
	var expBody struct {
		Cost          int `json:"cost"`
		WalletBalance int `json:"wallet_balance"`
		SlicesEarned  int `json:"slices_earned"`
		Expansions    struct {
			CryptSize int `json:"crypt_size"`
		} `json:"expansions"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&expBody); err != nil {
		t.Fatalf("decode expand: %v", err)
	}
	if expBody.Cost != 3 || expBody.WalletBalance != 9 || expBody.SlicesEarned != 12 || expBody.Expansions.CryptSize != 1 {
		t.Fatalf("unexpected expand response: %+v", expBody)
	}

	// Verify /v1/balance reflects the spend while preserving lifetime slices=12!
	bResp, err := http.Get(ts.URL + "/v1/balance")
	if err != nil {
		t.Fatalf("GET /v1/balance: %v", err)
	}
	defer func() { _ = bResp.Body.Close() }()
	var bal struct {
		Slices  int `json:"slices"`
		Spent   int `json:"spent"`
		Balance int `json:"balance"`
	}
	if err := json.NewDecoder(bResp.Body).Decode(&bal); err != nil {
		t.Fatalf("decode balance: %v", err)
	}
	if bal.Slices != 12 || bal.Spent != 3 || bal.Balance != 9 {
		t.Fatalf("expected slices=12 spent=2 balance=10, got %+v", bal)
	}
}

func TestCartridgeV3AwardsCakeBurstAndCrumbZeroMUD(t *testing.T) {
	ts := newTestServerWithSlices(t, 12)
	defer ts.Close()

	// 1) Sugar Crypt v3: start session, verify explored fog-of-war + Cake Burst special
	resp, err := http.Post(ts.URL+"/v1/cartridges/dungeon-crawler/sessions", "application/json", bytes.NewReader([]byte(`{"player_name":"Tester"}`)))
	if err != nil {
		t.Fatalf("start dungeon: %v", err)
	}
	var sess struct {
		ID    string          `json:"id"`
		State json.RawMessage `json:"state"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&sess); err != nil {
		t.Fatalf("decode dungeon: %v", err)
	}
	_ = resp.Body.Close()

	var dst struct {
		Explored []string `json:"explored"`
	}
	if err := json.Unmarshal(sess.State, &dst); err != nil || len(dst.Explored) == 0 {
		t.Fatalf("expected explored fog-of-war rows, got %d", len(dst.Explored))
	}

	bResp, err := http.Post(ts.URL+"/v1/cartridges/dungeon-crawler/sessions/"+sess.ID+"/actions", "application/json", bytes.NewReader([]byte(`{"type":"cake_burst"}`)))
	if err != nil || bResp.StatusCode != http.StatusOK {
		t.Fatalf("cake_burst failed: err=%v status=%d", err, bResp.StatusCode)
	}
	var burstBody struct {
		NewlyUnlockedAwards []struct {
			ID string `json:"id"`
		} `json:"newly_unlocked_awards"`
	}
	if err := json.NewDecoder(bResp.Body).Decode(&burstBody); err != nil {
		t.Fatalf("decode burst: %v", err)
	}
	_ = bResp.Body.Close()
	if len(burstBody.NewlyUnlockedAwards) == 0 {
		t.Fatalf("expected sugar-shockwave award on first cake_burst")
	}

	// 2) Crumb Zero Sweets Zombie MUD: scavenge, scan, claim bakery safehouse, build bakery-lab, craft great-antidote!
	mResp, err := http.Post(ts.URL+"/v1/cartridges/hidden-mud/sessions", "application/json", bytes.NewReader([]byte(`{"player_name":"SurvivorBot"}`)))
	if err != nil || mResp.StatusCode != http.StatusCreated {
		t.Fatalf("start mud failed: err=%v", err)
	}
	var msess struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(mResp.Body).Decode(&msess); err != nil {
		t.Fatalf("decode mud: %v", err)
	}
	_ = mResp.Body.Close()

	runMud := func(cmd string) {
		t.Helper()
		body := []byte(`{"command":"` + cmd + `"}`)
		r, err := http.Post(ts.URL+"/v1/cartridges/hidden-mud/sessions/"+msess.ID+"/actions", "application/json", bytes.NewReader(body))
		if err != nil || r.StatusCode != http.StatusOK {
			t.Fatalf("mud cmd %q failed: err=%v status=%d", cmd, err, r.StatusCode)
		}
		_ = r.Body.Close()
	}

	runMud("scan")
	runMud("scavenge")
	runMud("scavenge")
	runMud("claim")
	runMud("barricade")
	runMud("build bakery-lab")
	runMud("scavenge")
	runMud("defend")
	runMud("defend")
	runMud("craft great-antidote")
	runMud("awards")

	// 3) Check GET /v1/cartridges/awards reflects unlocked awards!
	aResp, err := http.Get(ts.URL + "/v1/cartridges/awards")
	if err != nil || aResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /v1/cartridges/awards failed: err=%v", err)
	}
	defer func() { _ = aResp.Body.Close() }()
	var aw struct {
		UnlockedCount int `json:"unlocked_count"`
		TotalCount    int `json:"total_count"`
		Stats         struct {
			CakeBurstsUsed   int `json:"cake_bursts_used"`
			BuildingsClaimed int `json:"buildings_claimed"`
			BuildingsBuilt   int `json:"buildings_built"`
			HumanitySaved    int `json:"humanity_saved"`
		} `json:"stats"`
	}
	if err := json.NewDecoder(aResp.Body).Decode(&aw); err != nil {
		t.Fatalf("decode awards: %v", err)
	}
	if aw.TotalCount != 27 || aw.UnlockedCount < 4 {
		t.Fatalf("expected >=4 unlocked awards of 27, got %d/%d", aw.UnlockedCount, aw.TotalCount)
	}
	if aw.Stats.CakeBurstsUsed < 1 || aw.Stats.BuildingsClaimed < 1 || aw.Stats.BuildingsBuilt < 1 || aw.Stats.HumanitySaved < 1 {
		t.Fatalf("unexpected v3 stats: %+v", aw.Stats)
	}
}

func TestCrumbZeroMUDExpansions(t *testing.T) {
	ts := newTestServerWithSlices(t, 12)
	defer ts.Close()

	// Purchase outer_districts tier 1 (3 slices) and survivor_network tier 1 (3 slices)
	for _, upg := range []string{"outer_districts", "survivor_network"} {
		resp, err := http.Post(ts.URL+"/v1/cartridges/hidden-mud/expand", "application/json", bytes.NewReader([]byte(`{"upgrade":"`+upg+`"}`)))
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("expand %s failed: err=%v status=%d", upg, err, resp.StatusCode)
		}
		_ = resp.Body.Close()
	}

	// Start Crumb Zero session and verify Harbor Flour Mill ('mill') is unlocked + 'supply' works!
	mResp, err := http.Post(ts.URL+"/v1/cartridges/hidden-mud/sessions", "application/json", bytes.NewReader([]byte(`{"player_name":"Architect"}`)))
	if err != nil || mResp.StatusCode != http.StatusCreated {
		t.Fatalf("start mud failed: err=%v", err)
	}
	var msess struct {
		ID    string `json:"id"`
		State struct {
			Rooms map[string]struct {
				Name string `json:"name"`
			} `json:"rooms"`
		} `json:"state"`
	}
	if err := json.NewDecoder(mResp.Body).Decode(&msess); err != nil {
		t.Fatalf("decode mud: %v", err)
	}
	_ = mResp.Body.Close()
	if _, ok := msess.State.Rooms["mill"]; !ok {
		t.Fatalf("expected Harbor Flour Mill ('mill') unlocked by outer_districts tier 1")
	}

	sResp, err := http.Post(ts.URL+"/v1/cartridges/hidden-mud/sessions/"+msess.ID+"/actions", "application/json", bytes.NewReader([]byte(`{"command":"supply"}`)))
	if err != nil || sResp.StatusCode != http.StatusOK {
		t.Fatalf("supply command failed: err=%v status=%d", err, sResp.StatusCode)
	}
	_ = sResp.Body.Close()
}

func TestV5PuzzlesGrantCakeOnceAndMutateStory(t *testing.T) {
	ts := newTestServerWithSlices(t, 12)
	defer ts.Close()

	getSlices := func() int {
		t.Helper()
		r, err := http.Get(ts.URL + "/v1/balance")
		if err != nil {
			t.Fatalf("GET /v1/balance: %v", err)
		}
		defer func() { _ = r.Body.Close() }()
		var b struct {
			Slices int `json:"slices"`
		}
		if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
			t.Fatalf("decode balance: %v", err)
		}
		return b.Slices
	}

	// 1) Solve Sugar Crypt Floor 1 puzzle ("400") -> grants 1 real cake slice & mutates StoryBranch!
	s1, err := http.Post(ts.URL+"/v1/cartridges/dungeon-crawler/sessions", "application/json", bytes.NewReader([]byte(`{"player_name":"Puzzler"}`)))
	if err != nil || s1.StatusCode != http.StatusCreated {
		t.Fatalf("start dungeon 1: err=%v", err)
	}
	var d1 struct {
		ID string `json:"id"`
	}
	_ = json.NewDecoder(s1.Body).Decode(&d1)
	_ = s1.Body.Close()

	p1, err := http.Post(ts.URL+"/v1/cartridges/dungeon-crawler/sessions/"+d1.ID+"/actions", "application/json", bytes.NewReader([]byte(`{"type":"solve_puzzle","answer":"400"}`)))
	if err != nil || p1.StatusCode != http.StatusOK {
		t.Fatalf("solve crypt puzzle: err=%v status=%d", err, p1.StatusCode)
	}
	var p1Resp struct {
		PuzzleCakeGranted bool `json:"puzzle_cake_granted"`
		Session           struct {
			State struct {
				StoryBranch string `json:"story_branch"`
			} `json:"state"`
		} `json:"session"`
	}
	_ = json.NewDecoder(p1.Body).Decode(&p1Resp)
	_ = p1.Body.Close()
	if !p1Resp.PuzzleCakeGranted || p1Resp.Session.State.StoryBranch != "The Sisyphus Truth" {
		t.Fatalf("expected cake granted & story mutated, got %+v", p1Resp)
	}
	if got := getSlices(); got != 13 {
		t.Fatalf("expected 13 slices after solving unique crypt puzzle, got %d", got)
	}

	// 2) Anti-farming check: start a NEW Sugar Crypt run and solve the SAME puzzle ("400") -> MUST NOT grant another cake slice!
	s2, _ := http.Post(ts.URL+"/v1/cartridges/dungeon-crawler/sessions", "application/json", bytes.NewReader([]byte(`{"player_name":"Farmer"}`)))
	var d2 struct {
		ID string `json:"id"`
	}
	_ = json.NewDecoder(s2.Body).Decode(&d2)
	_ = s2.Body.Close()
	p2, _ := http.Post(ts.URL+"/v1/cartridges/dungeon-crawler/sessions/"+d2.ID+"/actions", "application/json", bytes.NewReader([]byte(`{"type":"solve_puzzle","answer":"400"}`)))
	var p2Resp struct {
		PuzzleCakeGranted bool `json:"puzzle_cake_granted"`
	}
	_ = json.NewDecoder(p2.Body).Decode(&p2Resp)
	_ = p2.Body.Close()
	if p2Resp.PuzzleCakeGranted || getSlices() != 13 {
		t.Fatalf("anti-farming failed! re-solving same puzzle granted cake: granted=%v slices=%d", p2Resp.PuzzleCakeGranted, getSlices())
	}

	// 3) Solve Crumb Zero Bakery puzzle ("1998") -> grants 1 real cake slice & mutates StoryArc!
	m1, _ := http.Post(ts.URL+"/v1/cartridges/hidden-mud/sessions", "application/json", bytes.NewReader([]byte(`{"player_name":"Sleuth"}`)))
	var ms struct {
		ID string `json:"id"`
	}
	_ = json.NewDecoder(m1.Body).Decode(&ms)
	_ = m1.Body.Close()
	mp, _ := http.Post(ts.URL+"/v1/cartridges/hidden-mud/sessions/"+ms.ID+"/actions", "application/json", bytes.NewReader([]byte(`{"command":"solve 1998"}`)))
	var mpResp struct {
		PuzzleCakeGranted bool `json:"puzzle_cake_granted"`
		Session           struct {
			State struct {
				StoryArc string `json:"story_arc"`
			} `json:"state"`
		} `json:"session"`
	}
	_ = json.NewDecoder(mp.Body).Decode(&mpResp)
	_ = mp.Body.Close()
	if !mpResp.PuzzleCakeGranted || mpResp.Session.State.StoryArc != "The Hyper-Yeast Conspiracy" || getSlices() != 14 {
		t.Fatalf("expected MUD puzzle cake & story shift, got %+v slices=%d", mpResp, getSlices())
	}
}
