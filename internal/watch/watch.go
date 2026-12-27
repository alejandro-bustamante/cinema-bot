// Package watch decides whether the target date needs a notification.
package watch

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"cinema-bot/internal/state"
)

// Decision is the outcome of one poll for the target date.
type Decision struct {
	// Notify is true when the date is on sale and the previous poll did not see it.
	Notify bool
	// Entry is what should be stored for this date.
	Entry state.Entry
	// Samples are the first few matching rows, for the notification text.
	Samples []string
}

var dateLayouts = []string{
	"02/01/2006",
	"2/1/2006",
	"2006-01-02",
	"02-01-2006",
	"2-1-2006",
	"02/01/06",
	"2/1/06",
	"02.01.2006",
	"2.1.2006",
}

var monthNames = []string{
	"enero", "febrero", "marzo", "abril", "mayo", "junio",
	"julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre",
}

// Evaluate decides what to do with rows (one text per showtime) for date, given
// what the previous poll stored.
func Evaluate(rows []string, date time.Time, now time.Time, prev state.Entry) Decision {
	var samples []string
	count := 0
	for _, row := range rows {
		if !TextHasDate(row, date) {
			continue
		}
		count++
		if len(samples) < 5 {
			samples = append(samples, truncate(strings.Join(strings.Fields(row), " "), 140))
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

// TextHasDate reports whether text contains date in any format the site uses.
func TextHasDate(text string, date time.Time) bool {
	for _, layout := range dateLayouts {
		if strings.Contains(text, date.Format(layout)) {
			return true
		}
	}
	month := monthNames[date.Month()-1]
	patterns := []string{
		fmt.Sprintf(`(?i)(^|\D)%d\s+de\s+%s`, date.Day(), month),
		fmt.Sprintf(`(?i)(^|\D)%s\s+%d(\D|$)`, month, date.Day()),
	}
	for _, p := range patterns {
		re, err := regexp.Compile(p)
		if err != nil {
			continue
		}
		if re.MatchString(text) {
			return true
		}
	}
	return false
}

func truncate(s string, n int) string {
	if len([]rune(s)) <= n {
		return s
	}
	return string([]rune(s)[:n]) + "…"
}
