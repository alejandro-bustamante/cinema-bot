package watch

import (
	"testing"
	"time"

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

func TestEvaluate(t *testing.T) {
	target := day(t, "2026-12-31")
	now := time.Date(2026, 12, 26, 18, 0, 0, 0, time.UTC)
	notified := state.Entry{OnSale: true, Count: 3, NotifiedAt: now.Add(-time.Hour)}

	tests := []struct {
		name       string
		rows       []string
		prev       state.Entry
		wantNotify bool
		wantCount  int
	}{
		{
			name:       "first appearance notifies",
			rows:       []string{"Duna 31/12/2026 18:00", "Otra 30/12/2026 20:00"},
			wantNotify: true,
			wantCount:  1,
		},
		{
			name:      "repeat is silent",
			rows:      []string{"Duna 31/12/2026 18:00"},
			prev:      notified,
			wantCount: 1,
		},
		{
			name:      "other date only is silent",
			rows:      []string{"Duna 01/01/2027 18:00", "Otra 2026-12-25 15:00"},
			wantCount: 0,
		},
		{
			name:       "reappearance notifies again",
			rows:       []string{"Duna 31-12-2026 18:00"},
			prev:       state.Entry{OnSale: false, Count: 0, NotifiedAt: now.Add(-time.Hour)},
			wantNotify: true,
			wantCount:  1,
		},
		{
			name:       "spanish long date matches",
			rows:       []string{"Duna 31 de diciembre de 2026"},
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

func TestTextHasDateRejectsPartialDayNumbers(t *testing.T) {
	target := day(t, "2026-01-02")
	if TextHasDate("Funcion 12 de enero de 2026", target) {
		t.Error("day 2 matched inside day 12")
	}
	if !TextHasDate("Funcion 2 de enero de 2026", target) {
		t.Error("day 2 did not match")
	}
}

func TestTextHasDateAcceptsCommonFormats(t *testing.T) {
	target := day(t, "2026-12-31")
	for _, text := range []string{
		"31/12/2026", "31/12/26", "2026-12-31", "31-12-2026", "31.12.2026",
		"31 de diciembre", "diciembre 31",
	} {
		if !TextHasDate(text, target) {
			t.Errorf("%q did not match", text)
		}
	}
}
