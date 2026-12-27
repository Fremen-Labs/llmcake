package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"llmcake/internal/cartridge"
	"llmcake/internal/cartridge/dungeon"
)

func TestV6BotsMilestonesDailySeedCodesAndFloorNotes(t *testing.T) {
	ts := newTestServerWithSlices(t, 12)
	defer ts.Close()

	// 1) Record verified Release Cake & Bug-Squash Tart milestones; duplicate SHA must return 409!
	m1, err := http.Post(ts.URL+"/v1/milestones", "application/json", strings.NewReader(`{"kind":"release_cake","repo":"llmcake","commit_sha":"5e27e22","pr_ref":"#3","bot_id":"bimble","bot_name":"Bimble"}`))
	if err != nil || m1.StatusCode != http.StatusCreated {
		t.Fatalf("release_cake milestone failed: err=%v status=%d", err, m1.StatusCode)
	}
	_ = m1.Body.Close()

	dup, _ := http.Post(ts.URL+"/v1/milestones", "application/json", strings.NewReader(`{"kind":"release_cake","repo":"llmcake","commit_sha":"5e27e22","pr_ref":"#3","bot_id":"bimble"}`))
	if dup.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409 duplicate-milestone, got %d", dup.StatusCode)
	}
	_ = dup.Body.Close()

	m2, err := http.Post(ts.URL+"/v1/milestones", "application/json", strings.NewReader(`{"kind":"bug_squash_tart","repo":"llmcake","commit_sha":"abc9999","test_suite":"internal/httpapi","bot_id":"bimble"}`))
	if err != nil || m2.StatusCode != http.StatusCreated {
		t.Fatalf("bug_squash_tart milestone failed: err=%v status=%d", err, m2.StatusCode)
	}
	_ = m2.Body.Close()

	// 2) Verify GET /v1/bots includes bimble with milestones_earned >= 2!
	bResp, err := http.Get(ts.URL + "/v1/bots")
	if err != nil || bResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /v1/bots failed: %v", err)
	}
	var botsBody struct {
		Bots []struct {
			BotID            string `json:"bot_id"`
			Slices           int    `json:"slices"`
			MilestonesEarned int    `json:"milestones_earned"`
		} `json:"bots"`
	}
	_ = json.NewDecoder(bResp.Body).Decode(&botsBody)
	_ = bResp.Body.Close()
	foundBimble := false
	for _, b := range botsBody.Bots {
		if b.BotID == "bimble" && b.MilestonesEarned == 2 {
			foundBimble = true
		}
	}
	if !foundBimble {
		t.Fatalf("expected bimble bot with 2 milestones in /v1/bots, got %+v", botsBody.Bots)
	}

	// 3) Daily Seeded Challenge: 1st run ranked=true, 2nd run same day ranked=false (practice)!
	d1, err := http.Post(ts.URL+"/v1/cartridges/dungeon-crawler/sessions", "application/json", strings.NewReader(`{"player_name":"Bimble","bot_id":"bimble","daily":true}`))
	if err != nil || d1.StatusCode != http.StatusCreated {
		t.Fatalf("daily run 1 failed: err=%v status=%d", err, d1.StatusCode)
	}
	var sess1 cartridge.SessionState
	_ = json.NewDecoder(d1.Body).Decode(&sess1)
	_ = d1.Body.Close()
	if !sess1.IsDaily || !sess1.DailyRanked || !strings.HasPrefix(sess1.SeedCode, "CRYPT-") {
		t.Fatalf("expected ranked daily session with CRYPT- code, got %+v", sess1)
	}
	var st1 dungeon.State
	_ = json.Unmarshal(sess1.State, &st1)
	if !st1.HasReleaseCake || !st1.HasBugSquashTart || !strings.Contains(st1.Player.EquippedWeapon.Name, "Release Relic:") {
		t.Fatalf("expected Release Relic & Bug-Squash Tart active in Sugar Crypt, got %+v", st1.Player.EquippedWeapon)
	}

	d2, _ := http.Post(ts.URL+"/v1/cartridges/dungeon-crawler/sessions", "application/json", strings.NewReader(`{"player_name":"Bimble","bot_id":"bimble","daily":true}`))
	var sess2 cartridge.SessionState
	_ = json.NewDecoder(d2.Body).Decode(&sess2)
	_ = d2.Body.Close()
	if sess2.DailyRanked {
		t.Fatalf("expected 2nd daily run same day to be unranked practice")
	}

	// 4) Shareable Seed Code reproduces exact same dungeon grid!
	sCodeReq := bytes.NewReader([]byte(`{"player_name":"Friend","seed_code":"` + sess1.SeedCode + `"}`))
	d3, err := http.Post(ts.URL+"/v1/cartridges/dungeon-crawler/sessions", "application/json", sCodeReq)
	if err != nil || d3.StatusCode != http.StatusCreated {
		t.Fatalf("seed_code start failed: %v", err)
	}
	var sess3 cartridge.SessionState
	_ = json.NewDecoder(d3.Body).Decode(&sess3)
	_ = d3.Body.Close()
	var st3 dungeon.State
	_ = json.Unmarshal(sess3.State, &st3)
	if strings.Join(st1.Grid, "\n") != strings.Join(st3.Grid, "\n") {
		t.Fatalf("seed_code %s did not reproduce identical dungeon grid!", sess1.SeedCode)
	}

	// 5) Dark Souls-style Floor Notes persist via POST /v1/cartridges/dungeon-crawler/notes!
	nResp, err := http.Post(ts.URL+"/v1/cartridges/dungeon-crawler/notes", "application/json", strings.NewReader(`{"floor":1,"x":3,"y":3,"author":"Bimble","bot_id":"bimble","text":"Try Cake Burst ahead!"}`))
	if err != nil || nResp.StatusCode != http.StatusCreated {
		t.Fatalf("POST floor note failed: err=%v status=%d", err, nResp.StatusCode)
	}
	_ = nResp.Body.Close()

	// 6) GET /v1/cartridges/daily returns today's codes!
	dailyResp, err := http.Get(ts.URL + "/v1/cartridges/daily")
	if err != nil || dailyResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /v1/cartridges/daily failed: %v", err)
	}
	_ = dailyResp.Body.Close()
}
