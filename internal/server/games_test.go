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
	"github.com/liljimmyk99/Scrum-Jam/internal/games"
)

func gamesServer() http.Handler {
	fsys := fstest.MapFS{"group-the-words/2026-03-10.json": {Data: []byte(`{"groups":[
{"name":"Aset","words":["AA","AB","AC","AD"]},{"name":"Bset","words":["BA","BB","BC","BD"]},
{"name":"Cset","words":["CA","CB","CC","CD"]},{"name":"Dset","words":["DA","DB","DC","DD"]}]}`)}}
	return New(config.Config{Location: time.UTC}, WithPuzzles(fsys), WithClock(func() time.Time { return fixedNow }), WithRateLimit(60, 1000)).Handler()
}

func call(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestGameListHasBlurbs(t *testing.T) {
	rec := call(gamesServer(), "GET", "/api/games", "")
	var body struct{ Games []gameLink }
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Games) != len(games.All())+1 {
		t.Fatalf("got %d games", len(body.Games))
	}
	for _, g := range body.Games {
		if g.Slug == "" || g.Title == "" || g.Blurb == "" {
			t.Errorf("incomplete list entry %+v", g)
		}
	}
}

func TestGameRoutes(t *testing.T) {
	h := gamesServer()
	rec := call(h, "GET", "/api/group-the-words/2026-03-10", "")
	if rec.Code != 200 || decode(t, rec)["date"] != "2026-03-10" || strings.Contains(rec.Body.String(), "set") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	move := "/api/group-the-words/2026-03-10/move"
	rec = call(h, "POST", move, `{"guesses":[["AA","AB","AC","AD"]]}`)
	if rec.Code != 200 || decode(t, rec)["status"] != "playing" {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	wantErr(t, call(h, "POST", move, `{"guesses":[["AA"]]}`), 400, "invalid_guess")
	wantErr(t, call(h, "POST", move, `{"x":1}`), 400, "invalid_move")
	wantErr(t, call(h, "POST", move, `{"guesses":[]} {}`), 400, "invalid_json")
	wantErr(t, call(h, "POST", move, `{"guesses":"`+strings.Repeat("a", maxMoveBody)+`"}`), 413, "body_too_large")
	wantErr(t, call(h, "GET", move, ""), 405, "method_not_allowed")
	wantErr(t, call(h, "GET", "/api/nope/2026-03-10", ""), 404, "not_found")
	wantErr(t, call(h, "GET", "/api/group-the-words/2026-03-11", ""), 404, "not_found")
	wantErr(t, call(h, "GET", "/api/group-the-words/bad", ""), 400, "invalid_date")

	rec = call(h, "GET", "/api/games", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"group-the-words"`) || !strings.Contains(rec.Body.String(), `"guess-the-word"`) {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}
