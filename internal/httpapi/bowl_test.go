package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBowlAndTreatEndpoints(t *testing.T) {
	eng := stubEngine(t)
	ts := httptest.NewServer(New(eng, "", ioDiscard()).Handler())
	t.Cleanup(ts.Close)

	// GET /v1/bowl returns empty ready_to_bake=false.
	resp, err := http.Get(ts.URL + "/v1/bowl")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /v1/bowl status=%d", resp.StatusCode)
	}
	resp.Body.Close()

	// Unverified -> 422.
	if st := doPostWithHeaders(t, ts.URL+"/v1/bowl/ingredients", `{"tier":"light","gate":"tests-green","verified":false}`, map[string]string{"Content-Type": "application/json"}); st != http.StatusUnprocessableEntity {
		t.Fatalf("unverified got %d want 422", st)
	}

	// Runaway loop -> 422.
	if st := doPostWithHeaders(t, ts.URL+"/v1/bowl/ingredients", `{"tier":"complex","gate":"tests-green","verified":true,"looped":true}`, map[string]string{"Content-Type": "application/json"}); st != http.StatusUnprocessableEntity {
		t.Fatalf("looped got %d want 422", st)
	}

	// Bake before threshold -> 409.
	if st := doPostWithHeaders(t, ts.URL+"/v1/bowl/bake", `{}`, map[string]string{"Content-Type": "application/json"}); st != http.StatusConflict {
		t.Fatalf("bake under threshold got %d want 409", st)
	}

	// Add complex (3 pts, golden candle) -> 201.
	if st := doPostWithHeaders(t, ts.URL+"/v1/bowl/ingredients", `{"tier":"complex","gate":"pr-merged","verified":true,"efficient":true,"note":"end-to-end"}`, map[string]string{"Content-Type": "application/json"}); st != http.StatusCreated {
		t.Fatalf("add complex got %d want 201", st)
	}

	// Bake -> 201, awards 1 real slice and resets bowl.
	req, err := http.NewRequest(http.MethodPost, ts.URL+"/v1/bowl/bake", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("bake got %d want 201", resp.StatusCode)
	}
	var baked bakeResultJSON
	if err := json.NewDecoder(resp.Body).Decode(&baked); err != nil {
		t.Fatal(err)
	}
	if baked.SliceQuality != "gold-frosted" || !baked.GoldenCandle || baked.Balance.Slices != 1 || baked.Balance.Balance != 1 || baked.Bowl.Points != 0 {
		t.Fatalf("unexpected bake response: %+v", baked)
	}

	// Activate treat (frosting-refill costs 1 slice) -> 201.
	if st := doPostWithHeaders(t, ts.URL+"/v1/gear/treat", `{"treat_id":"frosting-refill"}`, map[string]string{"Content-Type": "application/json"}); st != http.StatusCreated {
		t.Fatalf("treat got %d want 201", st)
	}

	// Balance is now 0, so another treat returns 402.
	if st := doPostWithHeaders(t, ts.URL+"/v1/gear/treat", `{"treat_id":"frosting-refill"}`, map[string]string{"Content-Type": "application/json"}); st != http.StatusPaymentRequired {
		t.Fatalf("insufficient treat got %d want 402", st)
	}
}
