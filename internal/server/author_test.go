package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/config"
)

const (
	authorToken = "test-token-0123456789abcdef"
	gtwPuzzle   = `{"groups":[{"name":"Git commands","words":["PUSH","PULL","MERGE","FETCH"]},{"name":"Board games","words":["CHESS","RISK","CLUE","SORRY"]},{"name":"Agile words","words":["SPRINT","STANDUP","RETRO","DEMO"]},{"name":"___ board","words":["KEY","SURF","SKATE","CARD"]}]}`
	authorToday = "2026-03-10"
)

func authorServer(t *testing.T) (*Server, string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "group-the-words"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "group-the-words", "2026-03-01.json"), []byte(gtwPuzzle), 0o644); err != nil {
		t.Fatal(err)
	}
	now, _ := time.Parse(time.RFC3339, authorToday+"T12:00:00Z")
	cfg := config.Config{Location: time.UTC, PuzzlesDir: dir, AuthorToken: authorToken}
	return New(cfg, WithPuzzles(os.DirFS(dir)), WithClock(func() time.Time { return now }), WithRateLimit(60, 1000)), dir
}

func authorCall(h http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func putBody(puzzle string, replace bool) string {
	b, _ := json.Marshal(map[string]any{"puzzle": json.RawMessage(puzzle), "replace": replace})
	return string(b)
}

func TestAuthorOffByDefault(t *testing.T) {
	dir := t.TempDir()
	s := New(config.Config{Location: time.UTC, PuzzlesDir: dir}, WithPuzzles(os.DirFS(dir)))
	h := s.Handler()
	for _, c := range []struct{ method, path string }{
		{"GET", "/author.html"},
		{"GET", "/api/author/queue"},
		{"GET", "/api/author/puzzles/group-the-words/2026-03-10"},
		{"PUT", "/api/author/puzzles/group-the-words/2026-03-10"},
	} {
		if rec := authorCall(h, c.method, c.path, authorToken, ""); rec.Code != 404 {
			t.Errorf("%s %s: got %d", c.method, c.path, rec.Code)
		}
	}
	on, _ := authorServer(t)
	if rec := authorCall(on.Handler(), "GET", "/author.html", "", ""); rec.Code != 200 {
		t.Fatalf("page while on: %d", rec.Code)
	}
}

func TestAuthorNeedsToken(t *testing.T) {
	s, _ := authorServer(t)
	h := s.Handler()
	for _, tok := range []string{"", "wrong", authorToken + "x", strings.ToUpper(authorToken)} {
		rec := authorCall(h, "GET", "/api/author/queue", tok, "")
		if rec.Code != 401 || !strings.Contains(rec.Body.String(), errUnauthorized) || rec.Header().Get("WWW-Authenticate") == "" {
			t.Errorf("token %q: got %d %s", tok, rec.Code, rec.Body.String())
		}
	}
	// Two headers, or the token without the scheme, are refused.
	req := httptest.NewRequest("GET", "/api/author/queue", nil)
	req.Header.Add("Authorization", "Bearer "+authorToken)
	req.Header.Add("Authorization", "Bearer "+authorToken)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 401 {
		t.Errorf("two headers: %d", rec.Code)
	}
	req = httptest.NewRequest("GET", "/api/author/queue", nil)
	req.Header.Set("Authorization", authorToken)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 401 {
		t.Errorf("no scheme: %d", rec.Code)
	}
	// The token in the query string is not accepted.
	if rec := authorCall(h, "GET", "/api/author/queue?token="+authorToken, "", ""); rec.Code != 401 {
		t.Errorf("query token: %d", rec.Code)
	}
	req = httptest.NewRequest("GET", "/api/author/queue", nil)
	req.Header.Set("Authorization", "bearer "+authorToken)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Errorf("lower-case scheme: %d", rec.Code)
	}
}

func TestAuthorRateLimited(t *testing.T) {
	s, _ := authorServer(t)
	h := s.Handler()
	limited := false
	for range 40 {
		if rec := authorCall(h, "GET", "/api/author/queue", "wrong", ""); rec.Code == 429 {
			limited = rec.Header().Get("Retry-After") != ""
			break
		}
	}
	if !limited {
		t.Fatal("wrong tokens were never rate limited")
	}
}

func TestAuthorQueueListsFutureDays(t *testing.T) {
	s, _ := authorServer(t)
	h := s.Handler()
	if rec := authorCall(h, "PUT", "/api/author/puzzles/group-the-words/2026-04-01", authorToken, putBody(gtwPuzzle, false)); rec.Code != 201 {
		t.Fatalf("write: %d %s", rec.Code, rec.Body.String())
	}
	rec := authorCall(h, "GET", "/api/author/queue", authorToken, "")
	var body struct {
		Today string
		Games []authorGame
	}
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &body) != nil {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	if body.Today != authorToday || len(body.Games) != 4 || body.Games[0].Slug != "group-the-words" {
		t.Fatalf("got %+v", body)
	}
	if got := strings.Join(body.Games[0].Dates, ","); got != "2026-03-01,2026-04-01" {
		t.Fatalf("dates %s", got)
	}
	if body.Games[1].Dates == nil {
		t.Fatal("empty game should list []")
	}
	// The public archive still hides the future day.
	arch := archiveOf(t, s)
	if got := strings.Join(datesFor(arch, "group-the-words"), ","); got != "2026-03-01" {
		t.Fatalf("archive %s", got)
	}
}

func TestAuthorWriteThenPlay(t *testing.T) {
	s, dir := authorServer(t)
	h := s.Handler()
	path := "/api/author/puzzles/group-the-words/" + authorToday
	if rec := authorCall(h, "PUT", path, authorToken, putBody(gtwPuzzle, false)); rec.Code != 201 {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
	// The loader reads from disk on every request, so today's game is live.
	if rec := call(h, "GET", "/api/group-the-words/"+authorToday, ""); rec.Code != 200 {
		t.Fatalf("play: %d %s", rec.Code, rec.Body.String())
	}
	// No overwrite without replace.
	other := strings.Replace(gtwPuzzle, "Git commands", "Git verbs", 1)
	if rec := authorCall(h, "PUT", path, authorToken, putBody(other, false)); rec.Code != 409 || !strings.Contains(rec.Body.String(), errExists) {
		t.Fatalf("overwrite: %d %s", rec.Code, rec.Body.String())
	}
	if rec := authorCall(h, "PUT", path, authorToken, putBody(other, true)); rec.Code != 200 {
		t.Fatalf("replace: %d %s", rec.Code, rec.Body.String())
	}
	rec := authorCall(h, "GET", "/api/author/puzzles/group-the-words/"+authorToday, authorToken, "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Git verbs") {
		t.Fatalf("read back: %d %s", rec.Code, rec.Body.String())
	}
	entries, _ := os.ReadDir(filepath.Join(dir, "group-the-words"))
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".tmp") {
			t.Errorf("temporary file left: %s", e.Name())
		}
	}
	if rec := authorCall(h, "GET", "/api/author/puzzles/group-the-words/2026-05-05", authorToken, ""); rec.Code != 404 {
		t.Fatalf("missing: %d", rec.Code)
	}
}

func TestAuthorWriteRefusals(t *testing.T) {
	s, dir := authorServer(t)
	h := s.Handler()
	denied := strings.Replace(gtwPuzzle, "Board games", "Shit games", 1)
	badCross := `{"rows":["#OPTS","FLARE","LINEN","EVENT","WELD#"],"across":{"1":"a"},"down":{}}`
	cases := []struct {
		path, body string
		code       int
		err        string
	}{
		{"/api/author/puzzles/group-the-words/2026-03-09", putBody(gtwPuzzle, true), 400, errDateOutOfRange},
		{"/api/author/puzzles/group-the-words/2031-01-01", putBody(gtwPuzzle, true), 400, errDateOutOfRange},
		{"/api/author/puzzles/group-the-words/2026-02-30", putBody(gtwPuzzle, true), 400, errBadDate},
		{"/api/author/puzzles/group-the-words/..%2f..%2fx", putBody(gtwPuzzle, true), 400, errBadDate},
		{"/api/author/puzzles/guess-the-word/2026-03-11", putBody(`{"answer":"MERGE"}`, true), 404, errNotFound},
		{"/api/author/puzzles/word-hunt/2026-03-11", putBody(`{}`, true), 404, errNotFound},
		{"/api/author/puzzles/group-the-words/2026-03-11", putBody(`{"groups":[]}`, true), 400, errBadPuzzle},
		{"/api/author/puzzles/group-the-words/2026-03-11", `{"replace":true}`, 400, errBadPuzzle},
		{"/api/author/puzzles/group-the-words/2026-03-11", `{"puzzle":[1],"replace":true}`, 400, errBadPuzzle},
		{"/api/author/puzzles/group-the-words/2026-03-11", `{"puzzle":{},"extra":1}`, 400, errBadJSON},
		{"/api/author/puzzles/group-the-words/2026-03-11", putBody(denied, true), 400, errNotWorksafe},
		{"/api/author/puzzles/mini-crossword/2026-03-11", putBody(badCross, true), 400, errBadPuzzle},
	}
	for _, c := range cases {
		rec := authorCall(h, "PUT", c.path, authorToken, c.body)
		if rec.Code != c.code || !strings.Contains(rec.Body.String(), c.err) {
			t.Errorf("%s %s: got %d %s", c.path, c.body, rec.Code, rec.Body.String())
		}
	}
	// Wrong content type.
	req := httptest.NewRequest("PUT", "/api/author/puzzles/group-the-words/2026-03-11", strings.NewReader(putBody(gtwPuzzle, false)))
	req.Header.Set("Authorization", "Bearer "+authorToken)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 415 {
		t.Errorf("content type: %d", rec.Code)
	}
	if rec := authorCall(h, "DELETE", "/api/author/puzzles/group-the-words/2026-03-11", authorToken, ""); rec.Code != 405 {
		t.Errorf("delete: %d", rec.Code)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Errorf("refused writes made files: %v", entries)
	}
}

func TestAuthorCrosswordDownWordChecked(t *testing.T) {
	s, _ := authorServer(t)
	// The across entries are clean words; a down entry spells SHIT.
	cross := `{"rows":["SAT##","HOE##","IRE##","TEA##","#####"],"across":{"1":"a","4":"b","5":"c","6":"d"},"down":{"1":"e","2":"f","3":"g"}}`
	rec := authorCall(s.Handler(), "PUT", "/api/author/puzzles/mini-crossword/2026-03-11", authorToken, putBody(cross, false))
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), errNotWorksafe) {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
}

func TestAuthorEachGameAcceptsItsPuzzle(t *testing.T) {
	s, _ := authorServer(t)
	h := s.Handler()
	for game, puzzle := range map[string]string{
		"group-the-words":    gtwPuzzle,
		"crack-the-brackets": `{"text":"The [meeting held on your [body parts in shoes=FEET]=STANDUP] ran long."}`,
		"find-the-theme":     `{"theme":"On the call","grid":["RELGHA","AHADTN","SAMMUE","HGGSVI","COECDO","ETAHEN"],"words":["MUTE","ECHO","CHAT","LAG","SHARE","VIDEO"]}`,
		"mini-crossword":     `{"rows":["#OPTS","FLARE","LINEN","EVENT","WELD#"],"across":{"1":"a","5":"b","6":"c","7":"d","8":"e"},"down":{"1":"a","2":"b","3":"c","4":"d","5":"e"}}`,
	} {
		rec := authorCall(h, "PUT", "/api/author/puzzles/"+game+"/2026-03-12", authorToken, putBody(puzzle, false))
		if rec.Code != 201 {
			t.Errorf("%s: %d %s", game, rec.Code, rec.Body.String())
		}
	}
}
