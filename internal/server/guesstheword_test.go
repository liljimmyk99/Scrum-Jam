package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/config"
)

var fixedNow = time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)

func gtwServer(opts ...Option) http.Handler {
	fsys := fstest.MapFS{
		"guess-the-word/2026-03-10.json": {Data: []byte(`{"answer":"MERGE"}`)},
		"guess-the-word/2026-03-11.json": {Data: []byte(`{"answer":"CRANE"}`)},
		"guess-the-word/2026-03-09.json": {Data: []byte(`{"answer":"bad"}`)},
	}
	all := append([]Option{WithPuzzles(fsys), WithClock(func() time.Time { return fixedNow }), WithRateLimit(60, 1000)}, opts...)
	return New(config.Config{Port: "0", Location: time.UTC}, all...).Handler()
}

func post(h http.Handler, date, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", "/api/guess-the-word/"+date+"/guess", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("body %q: %v", rec.Body.String(), err)
	}
	return m
}

func wantErr(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if rec.Code != status || decode(t, rec)["error"] != code {
		t.Fatalf("got %d %s, want %d %s", rec.Code, rec.Body.String(), status, code)
	}
}

func TestGuessSuccess(t *testing.T) {
	rec := post(gtwServer(), "2026-03-10", `{"guess":"eagle","attempt":3}`)
	if rec.Code != 200 {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	if got := strings.TrimSpace(rec.Body.String()); got != `{"result":["present","absent","present","absent","correct"],"solved":false}` {
		t.Fatalf("body %s", got)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("content type %q", ct)
	}
}

func TestUnsolvedMidGameHidesAnswer(t *testing.T) {
	for _, body := range []string{`{"guess":"EAGLE","attempt":3}`, `{"guess":"EAGLE"}`, `{"guess":"EAGLE","attempt":5}`} {
		rec := post(gtwServer(), "2026-03-10", body)
		if rec.Code != 200 || strings.Contains(strings.ToUpper(rec.Body.String()), "MERGE") || strings.Contains(rec.Body.String(), "answer") {
			t.Fatalf("%s leaked or failed: %d %s", body, rec.Code, rec.Body.String())
		}
	}
}

func TestSolvedRevealsAnswer(t *testing.T) {
	m := decode(t, post(gtwServer(), "2026-03-10", `{"guess":"MERGE","attempt":2}`))
	if m["solved"] != true || m["answer"] != "MERGE" {
		t.Fatalf("got %v", m)
	}
}

func TestFinalAttemptRevealsAnswer(t *testing.T) {
	m := decode(t, post(gtwServer(), "2026-03-10", `{"guess":"EAGLE","attempt":6}`))
	if m["solved"] != false || m["answer"] != "MERGE" {
		t.Fatalf("got %v", m)
	}
}

func TestGuessErrors(t *testing.T) {
	h := gtwServer()
	cases := []struct {
		name, date, body string
		status           int
		code             string
	}{
		{"bad date", "2026-13-40", `{"guess":"EAGLE"}`, 400, "invalid_date"},
		{"traversal date", "..%2f..%2fetc", `{"guess":"EAGLE"}`, 400, "invalid_date"},
		{"future date", "2026-03-11", `{"guess":"CRANE"}`, 404, "not_found"},
		{"no puzzle", "2026-03-01", `{"guess":"EAGLE"}`, 404, "not_found"},
		{"malformed puzzle", "2026-03-09", `{"guess":"EAGLE"}`, 500, "internal_error"},
		{"short guess", "2026-03-10", `{"guess":"EAG"}`, 400, "invalid_guess"},
		{"digits", "2026-03-10", `{"guess":"EAGL3"}`, 400, "invalid_guess"},
		{"non-ascii", "2026-03-10", `{"guess":"ÉAGLE"}`, 400, "invalid_guess"},
		{"not a word", "2026-03-10", `{"guess":"QQQQQ"}`, 400, "not_in_word_list"},
		{"attempt 0", "2026-03-10", `{"guess":"EAGLE","attempt":0}`, 400, "invalid_attempt"},
		{"attempt 7", "2026-03-10", `{"guess":"EAGLE","attempt":7}`, 400, "invalid_attempt"},
		{"attempt string", "2026-03-10", `{"guess":"EAGLE","attempt":"6"}`, 400, "invalid_json"},
		{"unknown field", "2026-03-10", `{"guess":"EAGLE","extra":1}`, 400, "invalid_json"},
		{"trailing data", "2026-03-10", `{"guess":"EAGLE"} {"guess":"EAGLE"}`, 400, "invalid_json"},
		{"trailing garbage", "2026-03-10", `{"guess":"EAGLE"}x`, 400, "invalid_json"},
		{"not json", "2026-03-10", `nope`, 400, "invalid_json"},
		{"empty body", "2026-03-10", ``, 400, "invalid_json"},
		{"too large", "2026-03-10", `{"guess":"` + strings.Repeat("A", 2048) + `"}`, 413, "body_too_large"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := post(h, tc.date, tc.body)
			wantErr(t, rec, tc.status, tc.code)
			if strings.Contains(rec.Body.String(), "MERGE") || strings.Contains(rec.Body.String(), "EAGLE") {
				t.Fatalf("leaked in %s", rec.Body.String())
			}
		})
	}
}

func TestContentType(t *testing.T) {
	h := gtwServer()
	for _, ct := range []string{"", "text/plain", "application/x-www-form-urlencoded"} {
		req := httptest.NewRequest("POST", "/api/guess-the-word/2026-03-10/guess", strings.NewReader(`{"guess":"EAGLE"}`))
		if ct != "" {
			req.Header.Set("Content-Type", ct)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		wantErr(t, rec, 415, "unsupported_media_type")
	}
	req := httptest.NewRequest("POST", "/api/guess-the-word/2026-03-10/guess", strings.NewReader(`{"guess":"EAGLE"}`))
	req.Header.Set("Content-Type", "Application/JSON; charset=utf-8")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	h := gtwServer()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/guess-the-word/2026-03-10/guess", nil))
	wantErr(t, rec, 405, "method_not_allowed")
	if rec.Header().Get("Allow") != "POST" {
		t.Fatalf("Allow %q", rec.Header().Get("Allow"))
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/guess-the-word/2026-03-10", nil))
	wantErr(t, rec, 405, "method_not_allowed")
}

func TestInfo(t *testing.T) {
	h := gtwServer()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/guess-the-word/2026-03-10", nil))
	if got := strings.TrimSpace(rec.Body.String()); rec.Code != 200 || got != `{"date":"2026-03-10","length":5,"maxAttempts":6}` {
		t.Fatalf("%d %s", rec.Code, got)
	}
	for date, want := range map[string]int{"2026-03-11": 404, "2026-03-01": 404, "nope": 400} {
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/guess-the-word/"+date, nil))
		if rec.Code != want {
			t.Errorf("%s: %d, want %d", date, rec.Code, want)
		}
	}
}

func TestFutureRelativeToZone(t *testing.T) {
	// 2026-03-10 23:30 UTC is already 03-11 in Tokyo, so 03-11 is "today" there.
	late := time.Date(2026, 3, 10, 23, 30, 0, 0, time.UTC)
	tokyo, _ := time.LoadLocation("Asia/Tokyo")
	fsys := fstest.MapFS{"guess-the-word/2026-03-11.json": {Data: []byte(`{"answer":"CRANE"}`)}}
	h := New(config.Config{Location: tokyo}, WithPuzzles(fsys), WithClock(func() time.Time { return late })).Handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/guess-the-word/2026-03-11", nil))
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestRateLimit(t *testing.T) {
	now := fixedNow
	h := gtwServer(WithClock(func() time.Time { return now }), WithRateLimit(30, 3))
	body := `{"guess":"EAGLE"}`
	for i := 0; i < 3; i++ {
		if rec := post(h, "2026-03-10", body); rec.Code != 200 {
			t.Fatalf("request %d: %d", i, rec.Code)
		}
	}
	rec := post(h, "2026-03-10", body)
	wantErr(t, rec, 429, "rate_limited")
	if rec.Header().Get("Retry-After") != "2" {
		t.Fatalf("Retry-After %q", rec.Header().Get("Retry-After"))
	}
	// X-Forwarded-For must not buy a fresh bucket.
	req := httptest.NewRequest("POST", "/api/guess-the-word/2026-03-10/guess", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-For", "203.0.113.9")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	wantErr(t, rec, 429, "rate_limited")
	// A different remote address has its own bucket.
	req = httptest.NewRequest("POST", "/api/guess-the-word/2026-03-10/guess", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "198.51.100.7:4000"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("other IP: %d", rec.Code)
	}
	now = now.Add(2 * time.Second)
	if rec := post(h, "2026-03-10", body); rec.Code != 200 {
		t.Fatalf("after refill: %d", rec.Code)
	}
}

func TestNoPuzzlesNoAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestServer().ServeHTTP(rec, httptest.NewRequest("GET", "/api/guess-the-word/2026-03-10", nil))
	if rec.Code != 404 {
		t.Fatalf("status %d", rec.Code)
	}
}
