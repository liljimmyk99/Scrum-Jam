package server

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/config"
)

func TestTodayUsesConfiguredZone(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip("no tzdata")
	}
	// 02:00 UTC on the 11th is still the 10th in New York.
	now := time.Date(2026, 12, 11, 2, 0, 0, 0, time.UTC)
	h := New(config.Config{Port: "0", Location: ny}, WithClock(func() time.Time { return now })).Handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/today", nil))
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
	if got := decode(t, rec)["date"]; got != "2026-12-10" {
		t.Fatalf("date %v", got)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/today", nil))
	if rec.Code != 405 {
		t.Fatalf("POST status %d", rec.Code)
	}
}
