// Package watch decides whether the target date needs a notification.
package watch

import (
	"fmt"
	"strings"
	"time"

	"cinema-bot/internal/primecinemas"
	"cinema-bot/internal/state"
)

// Decision is the outcome of one poll for the target date.
type Decision struct {
	// Notify is true when the date is on sale and the previous poll did not see it.
	Notify bool
	// Entry is what should be stored for this date.
	Entry state.Entry
	// Samples are the first few matching showtimes, for the notification text.
	Samples []string
}

// dateLayout is the day key used for the target date and for comparing a
// showtime's day.
const dateLayout = "2006-01-02"

// Evaluate decides what to do with showtimes for date, given what the previous
// poll stored.
func Evaluate(showtimes []primecinemas.Showtime, date time.Time, now time.Time, prev state.Entry) Decision {
	day := date.Format(dateLayout)
	var samples []string
	count := 0
	for _, s := range showtimes {
		if s.Start.Format(dateLayout) != day {
			continue
		}
		count++
		if len(samples) < 5 {
			samples = append(samples, truncate(describe(s), 140))
		}
	}
	onSale := count > 0
	entry := state.Entry{OnSale: onSale, Count: count, NotifiedAt: prev.NotifiedAt}
	d := Decision{Notify: onSale && !prev.OnSale, Entry: entry, Samples: samples}
	if d.Notify {
		d.Entry.NotifiedAt = now
	}
	return d
}

func describe(s primecinemas.Showtime) string {
	text := fmt.Sprintf("%s %s", s.Movie, s.Start.Format("15:04"))
	if s.Room != "" {
		text += " (sala " + s.Room + ")"
	}
	if s.Format != "" {
		text += " " + s.Format
	}
	return strings.Join(strings.Fields(text), " ")
}

func truncate(s string, n int) string {
	if len([]rune(s)) <= n {
		return s
	}
	return string([]rune(s)[:n]) + "…"
}
