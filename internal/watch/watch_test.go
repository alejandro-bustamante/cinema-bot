package watch

import (
	"testing"
	"time"

	"cinema-bot/internal/primecinemas"
	"cinema-bot/internal/state"
)

func day(t *testing.T, s string) time.Time {
	t.Helper()
	d, err := time.Parse("2006-01-02", s)
	if err != nil {
		t.Fatalf("parse %s: %v", s, err)
	}
	return d
}

func show(t *testing.T, movie, start, room string) primecinemas.Showtime {
	t.Helper()
	at, err := time.Parse("2006-01-02 15:04", start)
	if err != nil {
		t.Fatalf("parse %s: %v", start, err)
	}
	return primecinemas.Showtime{Movie: movie, Start: at, Room: room, Format: "2D"}
}

func TestEvaluate(t *testing.T) {
	target := day(t, "2026-12-31")
	now := time.Date(2026, 12, 26, 18, 0, 0, 0, time.UTC)
	notified := state.Entry{OnSale: true, Count: 3, NotifiedAt: now.Add(-time.Hour)}

	tests := []struct {
		name       string
		rows       []primecinemas.Showtime
		prev       state.Entry
		wantNotify bool
		wantCount  int
	}{
		{
			name: "first appearance notifies",
			rows: []primecinemas.Showtime{
				show(t, "Duna", "2026-12-31 18:00", "2"),
				show(t, "Otra", "2026-12-30 20:00", "1"),
			},
			wantNotify: true,
			wantCount:  1,
		},
		{
			name:      "repeat is silent",
			rows:      []primecinemas.Showtime{show(t, "Duna", "2026-12-31 18:00", "2")},
			prev:      notified,
			wantCount: 1,
		},
		{
			name: "other date only is silent",
			rows: []primecinemas.Showtime{
				show(t, "Duna", "2027-01-01 18:00", "2"),
				show(t, "Otra", "2026-12-25 15:00", "1"),
			},
			prev: notified,
		},
		{
			name:       "reappearance notifies again",
			rows:       []primecinemas.Showtime{show(t, "Duna", "2026-12-31 18:00", "2")},
			prev:       state.Entry{OnSale: false, Count: 0, NotifiedAt: now.Add(-time.Hour)},
			wantNotify: true,
			wantCount:  1,
		},
		{
			name:      "empty list is silent",
			rows:      nil,
			prev:      notified,
			wantCount: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := Evaluate(tc.rows, target, now, tc.prev)
			if d.Notify != tc.wantNotify {
				t.Errorf("Notify = %v, want %v", d.Notify, tc.wantNotify)
			}
			if d.Entry.Count != tc.wantCount {
				t.Errorf("Count = %d, want %d", d.Entry.Count, tc.wantCount)
			}
			if d.Entry.OnSale != (tc.wantCount > 0) {
				t.Errorf("OnSale = %v", d.Entry.OnSale)
			}
			if d.Notify && !d.Entry.NotifiedAt.Equal(now) {
				t.Errorf("NotifiedAt = %s, want %s", d.Entry.NotifiedAt, now)
			}
			if !d.Notify && !d.Entry.NotifiedAt.Equal(tc.prev.NotifiedAt) {
				t.Errorf("NotifiedAt changed without a notification")
			}
		})
	}
}

func TestEvaluateSamplesDescribeShowtime(t *testing.T) {
	target := day(t, "2026-12-31")
	rows := []primecinemas.Showtime{show(t, "JUMANJI: OPEN WORLD - 2D Sub.", "2026-12-31 19:20", "2")}

	d := Evaluate(rows, target, time.Now(), state.Entry{})
	if len(d.Samples) != 1 {
		t.Fatalf("Samples = %v", d.Samples)
	}
	if got := d.Samples[0]; got != "JUMANJI: OPEN WORLD - 2D Sub. 19:20 (sala 2) 2D" {
		t.Errorf("sample = %q", got)
	}
}

func TestEvaluateCountsEveryShowtimeOfTheDate(t *testing.T) {
	target := day(t, "2026-12-31")
	rows := []primecinemas.Showtime{
		show(t, "A", "2026-12-31 14:00", "1"),
		show(t, "A", "2026-12-31 18:00", "2"),
		show(t, "B", "2026-12-31 23:55", "3"),
		show(t, "C", "2027-01-01 00:10", "4"),
	}

	d := Evaluate(rows, target, time.Now(), state.Entry{})
	if d.Entry.Count != 3 {
		t.Errorf("Count = %d, want 3", d.Entry.Count)
	}
	if len(d.Samples) != 3 {
		t.Errorf("Samples = %d, want 3", len(d.Samples))
	}
}
