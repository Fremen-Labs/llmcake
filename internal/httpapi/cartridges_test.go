package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestServerWithSlices(t *testing.T, slices int) *httptest.Server {
	t.Helper()
	home := t.TempDir()
	eng := realEngine(t, home)
	for i := 0; i < slices; i++ {
		if _, err := eng.Claim(t.Context(), "Excellent work, thank you so much!"); err != nil {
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
	if expBody.Cost != 2 || expBody.WalletBalance != 10 || expBody.SlicesEarned != 12 || expBody.Expansions.CryptSize != 1 {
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
	if bal.Slices != 12 || bal.Spent != 2 || bal.Balance != 10 {
		t.Fatalf("expected slices=12 spent=2 balance=10, got %+v", bal)
	}
}
