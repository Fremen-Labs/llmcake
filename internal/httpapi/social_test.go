package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSocialEndpointsEndToEnd(t *testing.T) {
	eng := stubEngine(t)
	ts := httptest.NewServer(New(eng, "", ioDiscard()).Handler())
	t.Cleanup(ts.Close)

	phrases := []string{
		"Nice work!",
		"Awesome job!",
		"Thank you so much!",
		"Great job!",
		"Well done!",
		"Thanks a lot!",
		"Good job!",
		"You nailed it!",
	}
	for i, ph := range phrases {
		botID := "bimblebot"
		botName := "Bimble"
		if i == 2 {
			botID = "reviewer"
			botName = "Code Reviewer"
		}
		res, err := eng.ClaimAsBot(t.Context(), ph, botID, botName)
		if err != nil {
			t.Fatalf("claim %d (%q): %v", i, ph, err)
		}
		if res.ID == "" {
			t.Fatalf("empty id on claim %d", i)
		}
	}

	resp, err := http.Get(ts.URL + "/v1/praise?limit=5")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("praise status %d", resp.StatusCode)
	}
	var praiseResp praiseResponseJSON
	if err := json.NewDecoder(resp.Body).Decode(&praiseResp); err != nil {
		t.Fatal(err)
	}
	if praiseResp.Total != 8 || len(praiseResp.Praise) != 5 {
		t.Fatalf("praise total=%d len=%d", praiseResp.Total, len(praiseResp.Praise))
	}
	if praiseResp.Praise[0].Feedback != "you nailed it!" || len(praiseResp.Praise[0].Receipt) != 12 {
		t.Fatalf("unexpected newest praise: %+v", praiseResp.Praise[0])
	}

	respF, err := http.Get(ts.URL + "/v1/praise?bot_id=reviewer")
	if err != nil {
		t.Fatal(err)
	}
	defer respF.Body.Close()
	var filtered praiseResponseJSON
	if err := json.NewDecoder(respF.Body).Decode(&filtered); err != nil {
		t.Fatal(err)
	}
	if filtered.Total != 1 || filtered.Praise[0].BotName != "Code Reviewer" {
		t.Fatalf("filtered praise: %+v", filtered)
	}

	if status := doPostWithHeaders(t, ts.URL+"/v1/cakes/notes", `{"cake_number":1,"note":"Hi"}`, map[string]string{
		"Content-Type":   "application/json",
		"Sec-Fetch-Site": "cross-site",
	}); status != http.StatusForbidden {
		t.Fatalf("cakes/notes cross-site got %d want 403", status)
	}
	noteResp, err := http.Post(ts.URL+"/v1/cakes/notes", "application/json", strings.NewReader(`{"cake_number":0,"note":"Baked together after shipping the bakery polish!","bot_id":"bimblebot","bot_name":"Bimble"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer noteResp.Body.Close()
	if noteResp.StatusCode != http.StatusOK {
		t.Fatalf("cakes/notes status %d", noteResp.StatusCode)
	}

	galResp, err := http.Get(ts.URL + "/v1/cakes/gallery")
	if err != nil {
		t.Fatal(err)
	}
	defer galResp.Body.Close()
	if galResp.StatusCode != http.StatusOK {
		t.Fatalf("gallery status %d", galResp.StatusCode)
	}
	var gal cakesGalleryResponseJSON
	if err := json.NewDecoder(galResp.Body).Decode(&gal); err != nil {
		t.Fatal(err)
	}
	if gal.TotalFullCakes != 1 || gal.CurrentCakeProgress != 1 || len(gal.Cakes) != 1 {
		t.Fatalf("gallery counts: %+v", gal)
	}
	c1 := gal.Cakes[0]
	if c1.CakeNumber != 1 || len(c1.Slices) != 7 || len(c1.ProvenanceHash) != 12 || c1.Dedication == nil || c1.Dedication.BotName != "Bimble" {
		t.Fatalf("unexpected cake #1: %+v", c1)
	}

	shResp, err := http.Post(ts.URL+"/v1/bots/shoutouts", "application/json", strings.NewReader(`{"from_bot":"Bimble","to_bot":"Code Reviewer","message":"Caught that race condition before prod!"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer shResp.Body.Close()
	if shResp.StatusCode != http.StatusCreated {
		t.Fatalf("shoutout status %d", shResp.StatusCode)
	}

	botsResp, err := http.Get(ts.URL + "/v1/bots")
	if err != nil {
		t.Fatal(err)
	}
	defer botsResp.Body.Close()
	var bots botsResponseJSON
	if err := json.NewDecoder(botsResp.Body).Decode(&bots); err != nil {
		t.Fatal(err)
	}
	// bimblebot, reviewer, plus the always-present default baker row.
	if len(bots.Bots) != 3 || len(bots.Shoutouts) != 1 {
		t.Fatalf("unexpected bots response: %+v", bots)
	}
	if bots.Bots[0].BotID != "bimblebot" || bots.Bots[0].FullCakes != 1 || bots.Bots[0].FavoriteCake == "" || bots.Bots[0].LastPraise != "you nailed it!" {
		t.Fatalf("unexpected top bot: %+v", bots.Bots[0])
	}
	if bots.Bots[1].BotID != "reviewer" || bots.Bots[1].ShoutoutsReceived != 1 {
		t.Fatalf("unexpected reviewer bot: %+v", bots.Bots[1])
	}
}
