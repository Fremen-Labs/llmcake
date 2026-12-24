package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBalanceEqualsAwards(t *testing.T) {
	eng := stubEngine(t)
	ts := httptest.NewServer(New(eng, "", ioDiscard()).Handler())
	t.Cleanup(ts.Close)
	zero := getJSON(t, ts.URL+"/v1/balance")
	if zero.StatusCode != 200 || !bytes.Contains(zero.Body, []byte(`"slices":0`)) || !bytes.Contains(zero.Body, []byte(`"balance":0`)) {
		t.Fatalf("empty %d %s", zero.StatusCode, zero.Body)
	}
	if post(t, ts.URL, `{"feedback":"thank you"}`).StatusCode != 201 {
		t.Fatal("award")
	}
	got := getJSON(t, ts.URL+"/v1/balance")
	if got.StatusCode != 200 || !bytes.Contains(got.Body, []byte(`"slices":1`)) || !bytes.Contains(got.Body, []byte(`"balance":1`)) {
		t.Fatalf("after award %s", got.Body)
	}
}

func TestUnkindDoesNotChangeBalance(t *testing.T) {
	eng := stubEngine(t)
	ts := httptest.NewServer(New(eng, "", ioDiscard()).Handler())
	t.Cleanup(ts.Close)
	if post(t, ts.URL, `{"feedback":"thank you"}`).StatusCode != 201 {
		t.Fatal("award")
	}
	bad := post(t, ts.URL, `{"feedback":"thank you idiot"}`)
	if bad.StatusCode != 422 || !bytes.Contains(bad.Body, []byte(`"not-kind"`)) {
		t.Fatalf("unkind %d %s", bad.StatusCode, bad.Body)
	}
	got := getJSON(t, ts.URL+"/v1/balance")
	if !bytes.Contains(got.Body, []byte(`"slices":1`)) {
		t.Fatalf("balance moved %s", got.Body)
	}
}

func TestEquipSpendsDoesNotChangeCake(t *testing.T) {
	eng := stubEngine(t)
	ts := httptest.NewServer(New(eng, "", ioDiscard()).Handler())
	t.Cleanup(ts.Close)
	first := post(t, ts.URL, `{"feedback":"thank you"}`)
	if first.StatusCode != 201 {
		t.Fatal(string(first.Body))
	}
	var claim ClaimJSON
	if err := json.Unmarshal(first.Body, &claim); err != nil {
		t.Fatal(err)
	}
	poor := postPath(t, ts.URL+"/v1/gear/rainbow-glaze", `{"equip":true}`)
	if poor.StatusCode != 422 || !bytes.Contains(poor.Body, []byte(`"insufficient"`)) {
		t.Fatalf("poor %d %s", poor.StatusCode, poor.Body)
	}
	for i := 0; i < 74; i++ {
		if post(t, ts.URL, `{"feedback":"thank you"}`).StatusCode != 201 {
			t.Fatalf("award %d", i)
		}
	}
	bought := postPath(t, ts.URL+"/v1/gear/rainbow-glaze", `{"equip":true}`)
	if bought.StatusCode != 201 {
		t.Fatalf("buy %d %s", bought.StatusCode, bought.Body)
	}
	bal := getJSON(t, ts.URL+"/v1/balance")
	if !bytes.Contains(bal.Body, []byte(`"spent":75`)) {
		t.Fatalf("spent %s", bal.Body)
	}
	again := post(t, ts.URL, `{"feedback":"congratulations"}`)
	if again.StatusCode != 201 {
		t.Fatalf("after gear %d %s", again.StatusCode, again.Body)
	}
	var second ClaimJSON
	if err := json.Unmarshal(again.Body, &second); err != nil {
		t.Fatal(err)
	}
	if second.ID == claim.ID {
		t.Fatal("claim id reused")
	}
	if second.CakeID == "" || second.Size == "" {
		t.Fatalf("award shape %+v", second)
	}
}

func TestFeedIsClaimLog(t *testing.T) {
	eng := stubEngine(t)
	ts := httptest.NewServer(New(eng, "", ioDiscard()).Handler())
	t.Cleanup(ts.Close)
	if post(t, ts.URL, `{"feedback":"thank you"}`).StatusCode != 201 {
		t.Fatal("award")
	}
	feed := getJSON(t, ts.URL+"/v1/feed")
	claims := getJSON(t, ts.URL+"/v1/claims")
	if feed.StatusCode != 200 || !bytes.Equal(feed.Body, claims.Body) {
		t.Fatalf("feed %s claims %s", feed.Body, claims.Body)
	}
}

func postPath(t *testing.T, url, body string) roundTrip {
	t.Helper()
	resp, err := http.Post(url, "application/json", bytes.NewReader([]byte(body)))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	buf, err := readAll(resp)
	if err != nil {
		t.Fatal(err)
	}
	return roundTrip{StatusCode: resp.StatusCode, Body: buf}
}
