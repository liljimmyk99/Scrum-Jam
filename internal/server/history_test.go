package server

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"testing/fstest"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/config"
	"github.com/liljimmyk99/Scrum-Jam/internal/history"
)

// historyServer has Group the Words puzzles on 03-09, 03-10 (today) and
// 03-11 (not out yet), and history stored in a temporary directory.
func historyServer(t *testing.T, on bool, extra ...Option) http.Handler {
	t.Helper()
	puzzle := []byte(`{"groups":[
{"name":"Aset","words":["AA","AB","AC","AD"]},{"name":"Bset","words":["BA","BB","BC","BD"]},
{"name":"Cset","words":["CA","CB","CC","CD"]},{"name":"Dset","words":["DA","DB","DC","DD"]}]}`)
	fsys := fstest.MapFS{
		"group-the-words/2026-03-09.json": {Data: puzzle},
		"group-the-words/2026-03-10.json": {Data: puzzle},
		"group-the-words/2026-03-11.json": {Data: puzzle},
	}
	opts := []Option{WithPuzzles(fsys), WithClock(func() time.Time { return fixedNow }), WithRateLimit(60, 1000)}
	opts = append(opts, extra...)
	if on {
		st, err := history.Open(context.Background(), t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { st.Close() })
		opts = append(opts, WithHistory(st))
	}
	return New(config.Config{Location: time.UTC}, opts...).Handler()
}

func historyBody(t *testing.T, h http.Handler) historyResponse {
	t.Helper()
	rec := call(h, "GET", "/api/history", "")
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	var body historyResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return body
}

func TestHistoryOff(t *testing.T) {
	h := historyServer(t, false)
	if body := historyBody(t, h); body.Enabled || body.Results != nil {
		t.Fatalf("got %+v", body)
	}
	wantErr(t, call(h, "POST", "/api/group-the-words/2026-03-10/result", `{"solved":true,"score":0}`), 404, "not_found")
	// Without puzzles at all the route still answers.
	bare := New(config.Config{Location: time.UTC}).Handler()
	if rec := call(bare, "GET", "/api/history", ""); rec.Code != 200 || decode(t, rec)["enabled"] != false {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestResultRecordsAndStreaks(t *testing.T) {
	h := historyServer(t, true)
	url := "/api/group-the-words/2026-03-10/result"
	rec := call(h, "POST", url, `{"solved":true,"score":1}`)
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	var got resultResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if !got.Recorded || !got.Result.OnDay || got.Streaks.Team != 1 || got.Streaks.Games["group-the-words"] != 1 {
		t.Fatalf("got %+v", got)
	}
	// The first result stays.
	rec = call(h, "POST", url, `{"solved":false,"score":4}`)
	if rec.Code != 200 || decode(t, rec)["recorded"] != false {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	// A past day is history, not streak.
	rec = call(h, "POST", "/api/group-the-words/2026-03-09/result", `{"solved":true,"score":0}`)
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	body := historyBody(t, h)
	if !body.Enabled || body.Today != "2026-03-10" || body.Streaks.Team != 1 || len(body.Results) != 2 {
		t.Fatalf("got %+v", body)
	}
	first := body.Results[0]
	if first.Date != "2026-03-10" || first.Title != "Group the Words" || !first.Solved || first.Score != 1 || !first.OnDay {
		t.Fatalf("first %+v", first)
	}
	if body.Results[1].OnDay {
		t.Fatalf("archive play counted as on the day: %+v", body.Results[1])
	}
}

func TestResultRejects(t *testing.T) {
	h := historyServer(t, true, WithResultRateLimit(60, 1000))
	ok := `{"solved":true,"score":2}`
	wantErr(t, call(h, "POST", "/api/no-such-game/2026-03-10/result", ok), 404, "not_found")
	wantErr(t, call(h, "POST", "/api/group-the-words/2026-03-11/result", ok), 404, "not_found") // not out yet
	wantErr(t, call(h, "POST", "/api/group-the-words/2026-03-08/result", ok), 404, "not_found") // no puzzle
	wantErr(t, call(h, "POST", "/api/group-the-words/2026-02-30/result", ok), 400, "invalid_date")
	wantErr(t, call(h, "GET", "/api/group-the-words/2026-03-10/result", ""), 405, "method_not_allowed")
	url := "/api/group-the-words/2026-03-10/result"
	for _, body := range []string{
		`{"solved":true}`,
		`{"score":1}`,
		`{"solved":true,"score":-1}`,
		`{"solved":true,"score":100000}`,
	} {
		wantErr(t, call(h, "POST", url, body), 400, "invalid_result")
	}
	for _, body := range []string{
		`{"solved":"yes","score":1}`,
		`{"solved":true,"score":1.5}`,
		`{"solved":true,"score":1,"name":"Ann"}`,
		`{"solved":true,"score":1} {}`,
	} {
		wantErr(t, call(h, "POST", url, body), 400, "invalid_json")
	}
	if body := historyBody(t, h); len(body.Results) != 0 {
		t.Fatalf("stored a rejected result: %+v", body.Results)
	}
}

func TestResultRateLimited(t *testing.T) {
	h := historyServer(t, true)
	url := "/api/group-the-words/2026-03-10/result"
	var last int
	for range 10 {
		last = call(h, "POST", url, `{"solved":true,"score":1}`).Code
	}
	if last != http.StatusTooManyRequests {
		t.Fatalf("last status %d, want 429", last)
	}
}
