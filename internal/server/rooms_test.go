package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/liljimmyk99/Scrum-Jam/internal/config"
	"github.com/liljimmyk99/Scrum-Jam/internal/rooms"
)

func roomServer(t *testing.T, opts ...Option) (*Server, *httptest.Server) {
	t.Helper()
	s := New(config.Config{Location: time.UTC, RoomsDemo: true}, opts...)
	ts := httptest.NewUnstartedServer(s.Handler())
	// Short, to show they do not cut off an open socket.
	ts.Config.ReadTimeout, ts.Config.WriteTimeout = time.Second, time.Second
	ts.Start()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := s.Close(ctx); err != nil {
			t.Error("close:", err)
		}
		ts.Close()
	})
	return s, ts
}

func postJSON(t *testing.T, url, body string, status int, v any) {
	t.Helper()
	res, err := http.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != status {
		t.Fatalf("POST %s: %d, want %d", url, res.StatusCode, status)
	}
	if v != nil {
		if err := json.NewDecoder(res.Body).Decode(v); err != nil {
			t.Fatal(err)
		}
	}
}

type wsMessage struct {
	Type, Code, Reason, Phase string
	You                       struct{ ID string }
	Results                   *struct {
		Scores []struct {
			ID     string
			Points int
		}
	}
}

type wsClient struct {
	t *testing.T
	c *websocket.Conn
}

func testCtx(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func dial(t *testing.T, ts *httptest.Server, code string, opts *websocket.DialOptions) (wsClient, *http.Response, error) {
	c, res, err := websocket.Dial(testCtx(t), ts.URL+"/api/rooms/"+code+"/ws", opts)
	if err == nil {
		t.Cleanup(func() { _ = c.CloseNow() })
	}
	return wsClient{t, c}, res, err
}

func (w wsClient) send(msg string) {
	w.t.Helper()
	if err := w.c.Write(testCtx(w.t), websocket.MessageText, []byte(msg)); err != nil {
		w.t.Fatal(err)
	}
}

func (w wsClient) next() wsMessage {
	w.t.Helper()
	_, data, err := w.c.Read(testCtx(w.t))
	if err != nil {
		w.t.Fatal(err)
	}
	var m wsMessage
	if err := json.Unmarshal(data, &m); err != nil {
		w.t.Fatal(err)
	}
	return m
}

// until reads until a message satisfies ok.
func (w wsClient) until(ok func(wsMessage) bool) wsMessage {
	w.t.Helper()
	for {
		if m := w.next(); ok(m) {
			return m
		}
	}
}

func connect(t *testing.T, ts *httptest.Server, seat rooms.Seat) wsClient {
	t.Helper()
	w, _, err := dial(t, ts, seat.Code, &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {ts.URL}}})
	if err != nil {
		t.Fatal(err)
	}
	w.send(`{"type":"auth","token":"` + seat.Token + `"}`)
	if m := w.next(); m.Type != "state" || m.You.ID != seat.PlayerID {
		t.Fatalf("after auth: %+v", m)
	}
	return w
}

func createRoom(t *testing.T, ts *httptest.Server) rooms.Seat {
	t.Helper()
	var seat rooms.Seat
	postJSON(t, ts.URL+"/api/rooms", `{"game":"tap","name":"Ann"}`, 201, &seat)
	return seat
}

func TestRoomFullRoundOverWebSockets(t *testing.T) {
	_, ts := roomServer(t)
	host := createRoom(t, ts)
	players := []wsClient{connect(t, ts, host)}
	for _, name := range []string{"Bo", "Cat"} {
		var seat rooms.Seat
		postJSON(t, ts.URL+"/api/rooms/"+strings.ToLower(host.Code)+"/join", `{"name":"`+name+`"}`, 200, &seat)
		players = append(players, connect(t, ts, seat))
	}

	// Outlive the server's read and write timeouts.
	time.Sleep(1200 * time.Millisecond)

	players[1].send(`{"type":"start"}`)
	if m := players[1].until(func(m wsMessage) bool { return m.Type == "error" }); m.Code != "not_host" {
		t.Errorf("start by guest: %+v", m)
	}
	players[0].send(`{"type":"start"}`)
	for _, p := range players {
		p.until(func(m wsMessage) bool { return m.Phase == "round" })
		p.send(`{"type":"move","move":{"tap":true}}`)
	}
	for _, p := range players {
		m := p.until(func(m wsMessage) bool { return m.Phase == "results" })
		if m.Results == nil || len(m.Results.Scores) != 3 || m.Results.Scores[0].Points != 3 {
			t.Errorf("results: %+v", m.Results)
		}
	}
	players[2].send(`{"type":"leave"}`)
	if m := players[2].until(func(m wsMessage) bool { return m.Type == "closed" }); m.Reason != "left" {
		t.Errorf("leave: %+v", m)
	}
}

func TestRoomRoutes(t *testing.T) {
	_, ts := roomServer(t)
	seat := createRoom(t, ts)

	get := func(path string) (*http.Response, string) {
		res, err := http.Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res, string(b)
	}
	if _, body := get("/api/rooms/games"); !strings.Contains(body, `"slug":"tap"`) {
		t.Errorf("games: %s", body)
	}
	res, body := get("/api/rooms/" + seat.Code)
	if res.StatusCode != 200 || !strings.Contains(body, `"host":"Ann","players":["Ann"]`) || strings.Contains(body, seat.Token) {
		t.Errorf("lookup: %d %s", res.StatusCode, body)
	}
	if res, body := get("/api/rooms/ZZZZZZZ"); res.StatusCode != 404 || !strings.Contains(body, "room_not_found") {
		t.Errorf("missing: %d %s", res.StatusCode, body)
	}
	if res, _ := get("/api/rooms"); res.StatusCode != 405 {
		t.Errorf("GET rooms: %d", res.StatusCode)
	}
	postJSON(t, ts.URL+"/api/rooms", `{"game":"nope"}`, 404, nil)
	postJSON(t, ts.URL+"/api/rooms", `{"game":"tap","x":1}`, 400, nil)
	postJSON(t, ts.URL+"/api/rooms/"+seat.Code+"/join", `{"name":""}`, 400, nil)
	postJSON(t, ts.URL+"/api/rooms/"+seat.Code+"/join", `{"name":"`+strings.Repeat("a", 2000)+`"}`, 413, nil)
	// The create limit (burst 5) has had four requests, the GET among them.
	postJSON(t, ts.URL+"/api/rooms", `{"game":"tap"}`, 201, nil)
	postJSON(t, ts.URL+"/api/rooms", `{"game":"tap"}`, 429, nil)
}

// The demo game needs ROOMS_DEMO=1; the real ones are always offered.
func TestNoDemoGameByDefault(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestServer().ServeHTTP(rec, httptest.NewRequest("GET", "/api/rooms/games", nil))
	got := rec.Body.String()
	if !strings.Contains(got, `"slug":"quick-polls"`) || strings.Contains(got, `"slug":"tap"`) {
		t.Errorf("got %s", got)
	}
}

// Race and Team vote need the puzzle files, so they are offered only with them.
func TestDailyModesNeedPuzzles(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestServer().ServeHTTP(rec, httptest.NewRequest("GET", "/api/rooms/games", nil))
	if got := rec.Body.String(); strings.Contains(got, `"slug":"race"`) || strings.Contains(got, `"slug":"vote"`) {
		t.Errorf("daily modes without puzzles: %s", got)
	}
	rec = httptest.NewRecorder()
	gamesServer().ServeHTTP(rec, httptest.NewRequest("GET", "/api/rooms/games", nil))
	got := rec.Body.String()
	for _, slug := range []string{"race", "vote"} {
		if !strings.Contains(got, `"slug":"`+slug+`"`) {
			t.Errorf("no %s in %s", slug, got)
		}
	}
	if strings.Count(got, `"setup":{"games":[{"slug":"guess-the-word"`) != 2 {
		t.Errorf("got %s", got)
	}
}

func TestSocketOrigin(t *testing.T) {
	_, ts := roomServer(t)
	seat := createRoom(t, ts)
	_, res, err := dial(t, ts, seat.Code, &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {"https://evil.example"}}})
	if err == nil || res == nil || res.StatusCode != http.StatusForbidden {
		t.Fatalf("foreign origin: %v %v", res, err)
	}
	_, res, err = dial(t, ts, seat.Code, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Header.Get("Content-Security-Policy") != contentSecurityPolicy || res.Header.Get("Cache-Control") != "no-store" {
		t.Errorf("upgrade lost the security headers: %v", res.Header)
	}
}

func TestSocketAuth(t *testing.T) {
	_, ts := roomServer(t)
	seat := createRoom(t, ts)
	for _, c := range []struct{ code, msg, want string }{
		{seat.Code, `{"type":"auth","token":"wrong"}`, "bad_token"},
		{seat.Code, `{"type":"start"}`, "auth_required"},
		{seat.Code, `junk`, "auth_required"},
		{"ZZZZZZ", `{"type":"auth","token":"` + seat.Token + `"}`, "room_not_found"},
	} {
		w, _, err := dial(t, ts, c.code, nil)
		if err != nil {
			t.Fatal(err)
		}
		w.send(c.msg)
		if m := w.next(); m.Type != "error" || m.Code != c.want {
			t.Errorf("%s: %+v, want %s", c.msg, m, c.want)
		}
		if _, _, err := w.c.Read(testCtx(t)); websocket.CloseStatus(err) != websocket.StatusPolicyViolation {
			t.Errorf("%s: not closed: %v", c.msg, err)
		}
	}
}

func TestSocketMessageLimits(t *testing.T) {
	_, ts := roomServer(t, func(s *Server) { s.now = func() time.Time { return time.Unix(0, 0) } })
	w := connect(t, ts, createRoom(t, ts))
	for range messageBurst + 1 {
		w.send(`{"type":"rename","name":"Bo"}`)
	}
	w.until(func(m wsMessage) bool { return m.Code == "rate_limited" })

	w.send(strings.Repeat("a", maxSocketMessage+1))
	for {
		if _, _, err := w.c.Read(testCtx(t)); err != nil {
			if websocket.CloseStatus(err) != websocket.StatusMessageTooBig {
				t.Errorf("oversize: %v", err)
			}
			return
		}
	}
}

func TestSocketPing(t *testing.T) {
	_, ts := roomServer(t, func(s *Server) { s.pingEvery = 10 * time.Millisecond })
	seat := createRoom(t, ts)
	pinged := make(chan struct{}, 1)
	w, _, err := dial(t, ts, seat.Code, &websocket.DialOptions{OnPingReceived: func(context.Context, []byte) bool {
		select {
		case pinged <- struct{}{}:
		default:
		}
		return true
	}})
	if err != nil {
		t.Fatal(err)
	}
	w.send(`{"type":"auth","token":"` + seat.Token + `"}`)
	ctx := testCtx(t)
	go func() {
		for {
			if _, _, err := w.c.Read(ctx); err != nil {
				return
			}
		}
	}()
	select {
	case <-pinged:
	case <-ctx.Done():
		t.Fatal("no ping")
	}
}

func TestCloseShutsSockets(t *testing.T) {
	s, ts := roomServer(t)
	w := connect(t, ts, createRoom(t, ts))
	idle, _, err := dial(t, ts, "ZZZZZZ", nil) // not yet authenticated
	if err != nil {
		t.Fatal(err)
	}
	got := make(chan wsMessage, 1)
	ctx := testCtx(t)
	go func() {
		defer close(got)
		for {
			_, data, err := w.c.Read(ctx)
			if err != nil {
				return
			}
			var m wsMessage
			if json.Unmarshal(data, &m) == nil && m.Type == "closed" {
				got <- m
			}
		}
	}()
	go func() { _, _, _ = idle.c.Read(ctx) }()
	if err := s.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if m := <-got; m.Reason != "shutdown" {
		t.Errorf("got %+v", m)
	}
	postJSON(t, ts.URL+"/api/rooms", `{"game":"tap"}`, 503, nil)
}

func TestRoomCodeGuessingIsLimited(t *testing.T) {
	_, ts := roomServer(t, func(s *Server) {
		s.now = func() time.Time { return time.Unix(0, 0) }
		s.missLimit = roomLimit{perMinute: 1, burst: 3}
	})
	seat := createRoom(t, ts)
	get := func(code string, want int) {
		t.Helper()
		res, err := http.Get(ts.URL + "/api/rooms/" + code)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != want {
			t.Fatalf("GET %s: %d, want %d", code, res.StatusCode, want)
		}
	}
	// Finding a room costs nothing.
	for range 10 {
		get(seat.Code, 200)
	}
	get("ZZZZZZ", 404)
	postJSON(t, ts.URL+"/api/rooms/ZZZZZZ/join", `{"name":"Bo"}`, 404, nil)
	w, _, err := dial(t, ts, seat.Code, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.send(`{"type":"auth","token":"wrong"}`)
	if m := w.next(); m.Code != "bad_token" {
		t.Fatalf("%+v", m)
	}
	// Out of guesses: a right code now answers like a wrong one.
	get("ZZZZZZ", 429)
	get(seat.Code, 429)
	postJSON(t, ts.URL+"/api/rooms/"+seat.Code+"/join", `{"name":"Bo"}`, 429, nil)
	w, _, err = dial(t, ts, seat.Code, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.send(`{"type":"auth","token":"` + seat.Token + `"}`)
	if m := w.next(); m.Code != "rate_limited" {
		t.Errorf("auth: %+v", m)
	}
}

func TestSocketCapPerAddress(t *testing.T) {
	_, ts := roomServer(t, func(s *Server) { s.joinLimit = roomLimit{perMinute: 120, burst: maxSocketsPerIP + 1} })
	for range maxSocketsPerIP {
		if _, _, err := dial(t, ts, "ZZZZZZ", nil); err != nil {
			t.Fatal(err)
		}
	}
	_, res, err := dial(t, ts, "ZZZZZZ", nil)
	if err == nil || res == nil || res.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("over the cap: %v %v", res, err)
	}
}

func TestSocketFloodIsClosed(t *testing.T) {
	_, ts := roomServer(t, func(s *Server) { s.now = func() time.Time { return time.Unix(0, 0) } })
	w := connect(t, ts, createRoom(t, ts))
	ctx := testCtx(t)
	status := make(chan websocket.StatusCode, 1)
	go func() {
		for {
			if _, _, err := w.c.Read(ctx); err != nil {
				status <- websocket.CloseStatus(err)
				return
			}
		}
	}()
	for range messageBurst + maxDropped + 1 {
		w.send(`{}`)
	}
	if got := <-status; got != websocket.StatusPolicyViolation {
		t.Errorf("status %v", got)
	}
}

func TestRoomPage(t *testing.T) {
	h := newTestServer()
	for _, path := range []string{"/r/ABC234", "/r/nonsense", "/r/", "/r/ABC234/", "/r/ABC234/x"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/html") {
			t.Fatalf("GET %s: %d %q", path, rec.Code, rec.Header().Get("Content-Type"))
		}
		// Absolute, or the page would look for them under /r/.
		for _, want := range []string{`src="/js/room.js"`, `href="/css/room.css"`} {
			if !strings.Contains(rec.Body.String(), want) {
				t.Errorf("GET %s: page lacks %s", path, want)
			}
		}
		if rec.Header().Get("Content-Security-Policy") != contentSecurityPolicy {
			t.Errorf("GET %s: no CSP", path)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/r/ABC234", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST: %d", rec.Code)
	}
}
