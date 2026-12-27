package httpapi

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"llmcake/data"
	"llmcake/internal/catalog"
	"llmcake/internal/engine"
	"llmcake/internal/gear"
	"llmcake/internal/id"
	"llmcake/internal/jsonx"
	"llmcake/internal/ledger"
	"llmcake/internal/positive"
)

func TestTimeouts(t *testing.T) {
	s := New(stubEngine(t), t.TempDir(), ioDiscard())
	srv := s.HTTPServer()
	if srv.ReadHeaderTimeout != 2*time.Second || srv.ReadTimeout != 5*time.Second ||
		srv.WriteTimeout != 10*time.Second || srv.IdleTimeout != 30*time.Second ||
		srv.MaxHeaderBytes != 8<<10 {
		t.Fatalf("timeouts %+v", srv)
	}
}

func TestClaimRoutes(t *testing.T) {
	home := t.TempDir()
	eng := realEngine(t, home)
	logb := &lockedBuf{}
	ts := httptest.NewServer(New(eng, filepath.Join(t.TempDir(), "missing-web"), logb).Handler())
	t.Cleanup(ts.Close)

	res := post(t, ts.URL, `{"feedback":"thank you","extra":true}`)
	if res.StatusCode != 201 {
		t.Fatalf("status %d %s", res.StatusCode, res.Body)
	}
	var claim ClaimJSON
	if err := json.Unmarshal(res.Body, &claim); err != nil {
		t.Fatal(err)
	}
	if claim.Feedback != "thank you" || claim.SizeLabel == "" || claim.Description == "" || claim.Origin == "" {
		t.Fatalf("%+v", claim)
	}
	if _, err := os.Stat(filepath.Join(home, "install_id")); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		body   string
		status int
		reason string
	}{
		{`{}`, 422, "empty"},
		{`{"feedback":""}`, 422, "empty"},
		{`{"feedback":null}`, 400, ""},
		{`{"feedback":1}`, 400, ""},
		{`{"feedback":{}}`, 400, ""},
		{`{"feedback":["thank you"]}`, 400, ""},
		{`not json`, 400, ""},
		{`{"feedback":"hello"}`, 422, "no-positive-phrase"},
		{`{"feedback":"not thank you"}`, 422, "negated"},
		{`{"feedback":"thanks for nothing"}`, 422, "nullified"},
		{`{"feedback":"thank you\u000b"}`, 422, "invalid-characters"},
	}
	for _, tc := range cases {
		got := post(t, ts.URL, tc.body)
		if got.StatusCode != tc.status {
			t.Fatalf("body %q status %d %s", tc.body, got.StatusCode, got.Body)
		}
		var env errJSON
		if err := json.Unmarshal(got.Body, &env); err != nil {
			t.Fatal(err)
		}
		if tc.status == 422 && (env.Error != "no-cake" || env.Reason != tc.reason) {
			t.Fatalf("body %q env %+v", tc.body, env)
		}
		if tc.status == 400 && env.Error != "bad-request" {
			t.Fatalf("body %q env %+v", tc.body, env)
		}
	}
	if _, err := os.Stat(filepath.Join(home, "ledger.jsonl")); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(home, "ledger.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Count(body, []byte("\n")) != 1 {
		t.Fatalf("refusals were stored %s", body)
	}

	list := getJSON(t, ts.URL+"/v1/claims")
	if list.StatusCode != 200 || !bytes.Contains(list.Body, []byte(`"cake_name"`)) {
		t.Fatalf("%d %s", list.StatusCode, list.Body)
	}
	one := getJSON(t, ts.URL+"/v1/claims/"+claim.ID)
	if one.StatusCode != 200 {
		t.Fatalf("get %d %s", one.StatusCode, one.Body)
	}
	missing := getJSON(t, ts.URL+"/v1/claims/"+strings.Repeat("ab", 32))
	if missing.StatusCode != 404 {
		t.Fatalf("missing %d", missing.StatusCode)
	}
	badID := getJSON(t, ts.URL+"/v1/claims/NOT-HEX")
	if badID.StatusCode != 404 {
		t.Fatalf("bad id %d", badID.StatusCode)
	}

	cakes := getJSON(t, ts.URL+"/v1/cakes")
	if cakes.StatusCode != 200 || !bytes.Contains(cakes.Body, []byte(`"sachertorte"`)) {
		t.Fatalf("cakes %d %s", cakes.StatusCode, cakes.Body)
	}
	oneCake := getJSON(t, ts.URL+"/v1/cakes/sachertorte")
	if oneCake.StatusCode != 200 || !bytes.Contains(oneCake.Body, []byte(`"source"`)) {
		t.Fatalf("cake %s", oneCake.Body)
	}
	svgish := getJSON(t, ts.URL+"/v1/cakes/sachertorte.svg")
	if svgish.StatusCode != 404 {
		t.Fatalf("svg id %d %s", svgish.StatusCode, svgish.Body)
	}

	health := getJSON(t, ts.URL+"/v1/health")
	okBody, err := jsonx.Encode(healthJSON{OK: true})
	if err != nil {
		t.Fatal(err)
	}
	if health.StatusCode != 200 || !bytes.Equal(health.Body, okBody) {
		t.Fatalf("health %d %q", health.StatusCode, health.Body)
	}

	tooBig := post(t, ts.URL, strings.Repeat("a", 4097))
	if tooBig.StatusCode != 413 || !bytes.Contains(tooBig.Body, []byte(`"error":"too-large"`)) {
		t.Fatalf("413 %d %s", tooBig.StatusCode, tooBig.Body)
	}
	exact := post(t, ts.URL, strings.Repeat("a", 4096))
	if exact.StatusCode == 413 {
		t.Fatal("4096 was too large")
	}

	req, err := http.NewRequest(http.MethodPost, ts.URL+"/v1/health", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 405 {
		t.Fatalf("method %d", resp.StatusCode)
	}

	root := getJSON(t, ts.URL+"/")
	if root.StatusCode != 200 || !bytes.Contains(root.Body, []byte("The UI has not been built.")) {
		t.Fatalf("ui %d %s", root.StatusCode, root.Body)
	}
	nope := getJSON(t, ts.URL+"/v1/nope")
	if nope.StatusCode != 404 || !bytes.Contains(nope.Body, []byte(`"error":"not-found"`)) {
		t.Fatalf("nope %d %s", nope.StatusCode, nope.Body)
	}

	if strings.Contains(logb.String(), "thank you") || strings.Contains(logb.String(), "hello") {
		t.Fatalf("log leaked feedback %s", logb.String())
	}
	if !strings.Contains(logb.String(), "method=POST path=/v1/claims status=422") ||
		!strings.Contains(logb.String(), "reason=negated") {
		t.Fatalf("log %s", logb.String())
	}
}

func TestOrderAndMissingCake(t *testing.T) {
	home := t.TempDir()
	eng := realEngine(t, home)
	eng.SetClock(func() time.Time { return time.UnixMilli(1700000000000) })
	eng.SetAntiGaming(engine.AntiGamingPolicy{Disabled: true})
	ts := httptest.NewServer(New(eng, "", ioDiscard()).Handler())
	t.Cleanup(ts.Close)
	if post(t, ts.URL, `{"feedback":"thank you"}`).StatusCode != 201 {
		t.Fatal("first")
	}
	if post(t, ts.URL, `{"feedback":"hooray"}`).StatusCode != 201 {
		t.Fatal("second")
	}
	desc := getJSON(t, ts.URL+"/v1/claims?order=desc&limit=1")
	asc := getJSON(t, ts.URL+"/v1/claims?order=asc")
	if !bytes.Contains(desc.Body, []byte(`"seq":2`)) || bytes.Contains(desc.Body, []byte(`"seq":1`)) {
		t.Fatalf("desc %s", desc.Body)
	}
	if !bytes.Contains(asc.Body, []byte(`"seq":1`)) {
		t.Fatalf("asc %s", asc.Body)
	}
	bad := getJSON(t, ts.URL+"/v1/claims?limit=0")
	if bad.StatusCode != 400 {
		t.Fatalf("limit %d", bad.StatusCode)
	}
	bad = getJSON(t, ts.URL+"/v1/claims?order=sideways")
	if bad.StatusCode != 400 {
		t.Fatalf("order %d", bad.StatusCode)
	}
	bad = getJSON(t, ts.URL+"/v1/claims?limit=201")
	if bad.StatusCode != 400 {
		t.Fatalf("max %d", bad.StatusCode)
	}

	list, err := eng.List(context.Background())
	if err != nil || len(list.Records) == 0 {
		t.Fatal(err)
	}
	rec := list.Records[0]
	install, err := hex.DecodeString(rec.InstallID)
	if err != nil {
		t.Fatal(err)
	}
	rec.Seq = 9
	rec.CakeID = "not-in-catalog"
	rec.CakeName = "Missing Cake"
	rec.Feedback = "thank you"
	_, hexID, err := id.Compute(install, rec.Seq, uint64(rec.CreatedUnixMs), rec.Feedback)
	if err != nil {
		t.Fatal(err)
	}
	rec.ID = hexID
	line, err := jsonx.Encode(rec)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(filepath.Join(home, "ledger.jsonl"), os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write(line); err != nil {
		t.Fatal(err)
	}
	f.Close()
	got := getJSON(t, ts.URL+"/v1/claims/"+rec.ID)
	if got.StatusCode != 200 {
		t.Fatalf("missing cake %d %s", got.StatusCode, got.Body)
	}
	var claim ClaimJSON
	if err := json.Unmarshal(got.Body, &claim); err != nil {
		t.Fatal(err)
	}
	if claim.Description != "" || claim.Origin != "" || claim.CakeName != "Missing Cake" {
		t.Fatalf("%+v", claim)
	}
}

func TestBusyAndSemaphore(t *testing.T) {
	entered := make(chan struct{}, 64)
	release := make(chan struct{})
	b := &blockBackend{entered: entered, release: release}
	ts := httptest.NewServer(New(b, "", ioDiscard()).Handler())
	t.Cleanup(ts.Close)
	var wg sync.WaitGroup
	errCh := make(chan error, 32)
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp, err := http.Post(ts.URL+"/v1/claims", "application/json", strings.NewReader(`{"feedback":"thank you"}`))
			if err != nil {
				errCh <- err
				return
			}
			_, _ = io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
		}()
	}
	for i := 0; i < 32; i++ {
		<-entered
	}
	health := getJSON(t, ts.URL+"/v1/health")
	if health.StatusCode != 200 {
		t.Fatalf("health %d", health.StatusCode)
	}
	busy := post(t, ts.URL, `{"feedback":"thank you"}`)
	if busy.StatusCode != 429 || !bytes.Contains(busy.Body, []byte(`"error":"busy"`)) {
		t.Fatalf("429 %d %s", busy.StatusCode, busy.Body)
	}
	close(release)
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}
}

func TestOpenAPINames(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "api", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	doc := string(raw)
	names := jsonNames(
		ClaimJSON{},
		claimsJSON{},
		cakesJSON{},
		catalog.Cake{},
		errJSON{},
		healthJSON{},
		gear.CatalogView{},
		gear.Avatar{},
		gear.AvatarPatch{},
		gear.AvatarOptions{},
		gear.AvatarCharacter{},
		gear.ProfileConfig{},
		gear.EquippedItems{},
		gear.Palette{},
		gear.CatalogItem{},
		avatarStateJSON{},
		avatarStateCharacter{},
		avatarStateLedger{},
		avatarStateTreat{},
		avatarStateChip{},
	)
	for _, name := range names {
		if !yamlHasKey(doc, name) {
			t.Errorf("openapi missing %s", name)
		}
	}
	for _, path := range []string{"/v1/claims:", "/v1/claims/{id}:", "/v1/cakes:", "/v1/cakes/{id}:", "/v1/health:", "/v1/gear/catalog:", "/v1/gear/manifest:", "/v1/gear/{slot}/{filename}:", "/v1/avatar:", "/v1/avatar/options:", "/v1/avatar/state:", "/v1/avatar/events:", "/v1/avatar.svg:", "/v1/avatar.png:", "/v1/avatar/sprite.png:", "/v1/avatar/portraits/{id}:", "/v1/avatar/sprites/{id}/{clip}:"} {
		if !strings.Contains(doc, path) {
			t.Errorf("openapi missing %s", path)
		}
	}
}

func TestLoopbackHostAndNoStore(t *testing.T) {
	home := t.TempDir()
	eng := realEngine(t, home)
	logb := &lockedBuf{}
	ts := httptest.NewServer(New(eng, "", logb).Handler())
	t.Cleanup(ts.Close)
	if post(t, ts.URL, `{"feedback":"thank you"}`).StatusCode != 201 {
		t.Fatal("seed")
	}
	req, err := http.NewRequest(http.MethodGet, ts.URL+"/v1/claims", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = "evil.example:8787"
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	buf, err := readAll(resp)
	resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 400 || bytes.Contains(buf, []byte("thank you")) || bytes.Contains(buf, []byte("evil")) {
		t.Fatalf("rebinding %d %s", resp.StatusCode, buf)
	}
	if strings.Contains(logb.String(), "evil") || strings.Contains(logb.String(), "thank you") {
		t.Fatalf("log %s", logb.String())
	}
	for _, host := range []string{"localhost", "[::1]", "127.0.0.1"} {
		req, err = http.NewRequest(http.MethodGet, ts.URL+"/v1/health", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Host = host
		resp, err = http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		buf, err = readAll(resp)
		resp.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != 200 {
			t.Fatalf("host %s status %d %s", host, resp.StatusCode, buf)
		}
		if resp.Header.Get("Cache-Control") != "no-store" || resp.Header.Get("X-Content-Type-Options") != "nosniff" {
			t.Fatalf("headers %v", resp.Header)
		}
	}
	claims := getJSON(t, ts.URL+"/v1/claims")
	if claims.StatusCode != 200 || !bytes.Contains(claims.Body, []byte("thank you")) {
		t.Fatalf("claims %d %s", claims.StatusCode, claims.Body)
	}
}

func TestOversizedPostCloses(t *testing.T) {
	ts := httptest.NewServer(New(stubEngine(t), "", ioDiscard()).Handler())
	t.Cleanup(ts.Close)
	u, err := url.Parse(ts.URL)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := net.Dial("tcp", u.Host)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	smuggle := "GET /v1/health HTTP/1.1\r\nHost: " + u.Host + "\r\n\r\n"
	req := "POST /v1/claims HTTP/1.1\r\nHost: " + u.Host + "\r\nContent-Type: application/json\r\nContent-Length: 8192\r\nConnection: keep-alive\r\n\r\n" +
		strings.Repeat("a", 4096) + smuggle
	if _, err := io.WriteString(conn, req); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 4096)
	n, err := conn.Read(buf)
	if n == 0 && err != nil {
		t.Fatal(err)
	}
	text := string(buf[:n])
	if !strings.Contains(text, " 413 ") || !strings.Contains(text, "too-large") {
		t.Fatalf("response %q err %v", text, err)
	}
	if !strings.Contains(strings.ToLower(text), "connection: close") {
		t.Fatalf("oversized body left the connection open: %q", text)
	}
	rest := make([]byte, 1024)
	_ = conn.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
	n, _ = conn.Read(rest)
	all := text + string(rest[:n])
	if strings.Contains(all, `"ok":true`) || strings.Contains(all, " 200 ") {
		t.Fatalf("smuggled health response %q", all)
	}
}

func TestInfrastructureStatus(t *testing.T) {
	ts := httptest.NewServer(New(statusBackend{}, "", ioDiscard()).Handler())
	t.Cleanup(ts.Close)
	busy := post(t, ts.URL, `{"feedback":"thank you"}`)
	if busy.StatusCode != 503 || string(busy.Body) != "{\"error\":\"busy\"}\n" {
		t.Fatalf("busy %d %q", busy.StatusCode, busy.Body)
	}
	list := getJSON(t, ts.URL+"/v1/claims")
	if list.StatusCode != 500 || string(list.Body) != "{\"error\":\"internal\"}\n" {
		t.Fatalf("internal %d %q", list.StatusCode, list.Body)
	}
}

type statusBackend struct{}

func (statusBackend) Claim(context.Context, string) (engine.Result, error) {
	return engine.Result{}, fmt.Errorf("claim: %w", ledger.ErrBusy)
}

func (statusBackend) List(context.Context) (engine.List, error) {
	return engine.List{}, fmt.Errorf("claim: home: %w", os.ErrPermission)
}

func (statusBackend) Catalog() *catalog.Catalog { return nil }

func (statusBackend) Home() string { return "" }

func TestStaticFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("hello-ui"), 0o644); err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(New(stubEngine(t), dir, ioDiscard()).Handler())
	t.Cleanup(ts.Close)
	resp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	buf, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 || !bytes.Contains(buf, []byte("hello-ui")) {
		t.Fatalf("%d %s", resp.StatusCode, buf)
	}
	if resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("static nosniff %q", resp.Header.Get("X-Content-Type-Options"))
	}
}

type blockBackend struct {
	entered chan struct{}
	release chan struct{}
}

func (b *blockBackend) Claim(context.Context, string) (engine.Result, error) {
	b.entered <- struct{}{}
	<-b.release
	return engine.Result{}, &engine.NoCakeError{Reason: "empty"}
}

func (b *blockBackend) List(context.Context) (engine.List, error) {
	return engine.List{Records: []ledger.Record{}}, nil
}

func (b *blockBackend) Catalog() *catalog.Catalog { return nil }

func (b *blockBackend) Home() string { return "" }

type roundTrip struct {
	StatusCode int
	Body       []byte
}

func post(t *testing.T, base, body string) roundTrip {
	t.Helper()
	resp, err := http.Post(base+"/v1/claims", "application/json", strings.NewReader(body))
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

func getJSON(t *testing.T, url string) roundTrip {
	t.Helper()
	resp, err := http.Get(url)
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

func readAll(resp *http.Response) ([]byte, error) {
	return io.ReadAll(resp.Body)
}

func realEngine(t *testing.T, home string) *engine.Engine {
	t.Helper()
	lex, err := loadLex()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(struct {
		Version int            `json:"version"`
		Cakes   []catalog.Cake `json:"cakes"`
	}{Version: 1, Cakes: []catalog.Cake{sampleCake("black-forest", "Black Forest cake"), sampleCake("sachertorte", "Sachertorte")}})
	if err != nil {
		t.Fatal(err)
	}
	cat, err := catalog.Load(raw)
	if err != nil {
		t.Fatal(err)
	}
	eng, err := engine.New(home, cat, lex)
	if err != nil {
		t.Fatal(err)
	}
	return eng
}

func stubEngine(t *testing.T) *engine.Engine {
	t.Helper()
	eng := realEngine(t, t.TempDir())
	eng.SetAntiGaming(engine.AntiGamingPolicy{Disabled: true})
	return eng
}

func loadLex() (*positive.Lexicon, error) {
	return positive.Load(data.Phrases())
}

func sampleCake(id, name string) catalog.Cake {
	return catalog.Cake{
		ID: id, Name: name, Origin: "Austria", Region: "europe",
		Description: "A dense Viennese chocolate cake with apricot jam under a dark chocolate glaze.",
		Shape:       "round", Layers: 2, Base: "chocolate", Filling: "jam",
		Frosting: "glaze", Topping: "none", Garnish: "none",
		Colors: catalog.Colors{Crumb: "#3b2414", Frosting: "#2a1810", Filling: "#d0893a", Accent: "#f2e6d0"},
		Source: "https://en.wikipedia.org/wiki/Sachertorte",
	}
}

func ioDiscard() *bytes.Buffer { return &bytes.Buffer{} }

type lockedBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuf) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuf) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

func yamlHasKey(doc, key string) bool {
	for _, line := range strings.Split(doc, "\n") {
		trim := strings.TrimSpace(line)
		if trim == key+":" || strings.HasPrefix(trim, key+": ") {
			return true
		}
	}
	return false
}

func jsonNames(vs ...any) []string {
	var out []string
	seen := map[reflect.Type]bool{}
	for _, v := range vs {
		walkJSON(reflect.TypeOf(v), &out, seen)
	}
	return out
}

func walkJSON(t reflect.Type, out *[]string, seen map[reflect.Type]bool) {
	if t == nil {
		return
	}
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct || seen[t] {
		return
	}
	seen[t] = true
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		tag := f.Tag.Get("json")
		name, _, _ := strings.Cut(tag, ",")
		if name != "" && name != "-" {
			*out = append(*out, name)
		}
		ft := f.Type
		for ft.Kind() == reflect.Pointer || ft.Kind() == reflect.Slice {
			ft = ft.Elem()
		}
		if ft.Kind() == reflect.Struct {
			walkJSON(ft, out, seen)
		}
	}
}
