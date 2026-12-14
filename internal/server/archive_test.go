package server

import (
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/config"
)

const gtwFile = `{"answer":"MERGE"}`

func archiveServer(t *testing.T, loc *time.Location, now time.Time) *Server {
	t.Helper()
	fsys := fstest.MapFS{
		"guess-the-word/2026-03-08.json":  {Data: []byte(gtwFile)},
		"guess-the-word/2026-03-09.json":  {Data: []byte(gtwFile)},
		"guess-the-word/2026-03-10.json":  {Data: []byte(gtwFile)},
		"guess-the-word/2026-03-11.json":  {Data: []byte(gtwFile)},
		"guess-the-word/readme.txt":       {Data: []byte("x")},
		"group-the-words/2026-03-01.json": {Data: []byte(`{}`)},
	}
	return New(config.Config{Location: loc}, WithPuzzles(fsys), WithClock(func() time.Time { return now }), WithRateLimit(60, 1000))
}

func archiveOf(t *testing.T, s *Server) archiveResponse {
	t.Helper()
	rec := call(s.Handler(), "GET", "/api/archive", "")
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	var body archiveResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return body
}

func datesFor(body archiveResponse, slug string) []string {
	for _, g := range body.Games {
		if g.Slug == slug {
			return g.Dates
		}
	}
	return nil
}

func TestArchiveListsOnlyPastDays(t *testing.T) {
	body := archiveOf(t, archiveServer(t, time.UTC, fixedNow))
	if body.Today != "2026-03-10" {
		t.Fatalf("today %q", body.Today)
	}
	if got := strings.Join(datesFor(body, "guess-the-word"), ","); got != "2026-03-09,2026-03-08" {
		t.Fatalf("guess-the-word dates %q", got)
	}
	if got := datesFor(body, "group-the-words"); len(got) != 1 || got[0] != "2026-03-01" {
		t.Fatalf("group-the-words dates %v", got)
	}
	for _, g := range body.Games {
		if g.Dates == nil || g.Title == "" {
			t.Errorf("incomplete entry %+v", g)
		}
	}
}

func TestArchiveUsesConfiguredZone(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip("no tzdata")
	}
	// 02:00 UTC on the 11th is still the 10th in New York: the 10th is today,
	// so it is not in the archive, and the 11th is still in the future.
	s := archiveServer(t, ny, time.Date(2026, 3, 11, 2, 0, 0, 0, time.UTC))
	if got := strings.Join(datesFor(archiveOf(t, s), "guess-the-word"), ","); got != "2026-03-09,2026-03-08" {
		t.Fatalf("dates %q", got)
	}
	h := s.Handler()
	if rec := call(h, "GET", "/api/guess-the-word/2026-03-08", ""); rec.Code != 200 {
		t.Fatalf("past day: %d", rec.Code)
	}
	wantErr(t, call(h, "GET", "/api/guess-the-word/2026-03-11", ""), 404, "not_found")
	wantErr(t, call(h, "POST", "/api/guess-the-word/2026-03-11/guess", `{"guess":"MERGE","attempt":1}`), 404, "not_found")
}

func TestArchiveMethod(t *testing.T) {
	wantErr(t, call(archiveServer(t, time.UTC, fixedNow).Handler(), "POST", "/api/archive", ""), 405, "method_not_allowed")
}

func TestPastDates(t *testing.T) {
	if got := pastDates(nil, "2026-03-10"); got == nil || len(got) != 0 {
		t.Fatalf("got %v", got)
	}
	var many []string
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := range maxArchiveDays + 10 {
		many = append(many, start.AddDate(0, 0, i).Format(time.DateOnly))
	}
	got := pastDates(many, "2099-01-01")
	if len(got) != maxArchiveDays || got[0] != many[len(many)-1] {
		t.Fatalf("len %d first %s", len(got), got[0])
	}
}
