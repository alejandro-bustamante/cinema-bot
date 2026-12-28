// Package config reads the bot's settings from the command-line dates and the environment.
package config

import (
	"fmt"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"
)

// MinPollInterval is the politeness floor for polling the cinema feed.
const MinPollInterval = 30 * time.Second

// DefaultShowtimesURL is the feed the site's ecommerce page reads its showtimes
// from. It needs no account.
const DefaultShowtimesURL = "https://beltron.primecinemas.com.bo/gomm_cinema/online/get_data2"

// DefaultSiteURL is the public site, used for the link in the notification.
const DefaultSiteURL = "https://primecinemas.com.bo"

// NtfyTopic is the owner's ntfy topic, built into the binary. It is a public
// topic, so the phone and the bot need no per-run configuration for it.
const NtfyTopic = "02juylfa0s"

// Config holds every setting the bot needs to run.
type Config struct {
	TargetDates  []time.Time
	PollInterval time.Duration
	ShowtimesURL string
	SiteURL      string
	NtfyServer   string
	NtfyTopic    string
	NtfyToken    string
	StateFile    string
}

// Env is the subset of os.LookupEnv this package needs, so tests can inject values.
type Env func(string) (string, bool)

// Load builds a Config from the -dates flag values and the environment. It
// returns every problem it finds at once, so a misconfigured run fails in one
// start instead of many.
func Load(lookup Env, rawDates []string) (Config, error) {
	var problems []string

	get := func(key, fallback string) string {
		if v, ok := lookup(key); ok {
			if v = strings.TrimSpace(v); v != "" {
				return v
			}
		}
		return fallback
	}

	var cfg Config
	cfg.TargetDates = parseDates(rawDates, &problems)

	cfg.PollInterval = time.Minute
	if raw := get("POLL_INTERVAL", ""); raw != "" {
		d, err := time.ParseDuration(raw)
		switch {
		case err != nil:
			problems = append(problems, fmt.Sprintf("POLL_INTERVAL %q is not a duration", raw))
		case d < MinPollInterval:
			problems = append(problems, fmt.Sprintf("POLL_INTERVAL %q is below the %s minimum", raw, MinPollInterval))
		default:
			cfg.PollInterval = d
		}
	}

	cfg.ShowtimesURL = get("SHOWTIMES_URL", DefaultShowtimesURL)
	if u, err := url.Parse(cfg.ShowtimesURL); err != nil || u.Scheme == "" || u.Host == "" {
		problems = append(problems, fmt.Sprintf("SHOWTIMES_URL %q is not an absolute URL", cfg.ShowtimesURL))
	}

	cfg.SiteURL = strings.TrimRight(get("SITE_URL", DefaultSiteURL), "/")
	if u, err := url.Parse(cfg.SiteURL); err != nil || u.Scheme == "" || u.Host == "" {
		problems = append(problems, fmt.Sprintf("SITE_URL %q is not an absolute URL", cfg.SiteURL))
	}

	cfg.NtfyServer = strings.TrimRight(get("NTFY_SERVER", "https://ntfy.sh"), "/")
	cfg.NtfyTopic = NtfyTopic
	cfg.NtfyToken = get("NTFY_TOKEN", "")

	cfg.StateFile = get("STATE_FILE", "state.json")

	if len(problems) > 0 {
		return Config{}, fmt.Errorf("invalid configuration:\n  - %s", strings.Join(problems, "\n  - "))
	}
	return cfg, nil
}

// parseDates reads the -dates flag values. Each value may hold one date or a
// comma-separated list. Dates are deduplicated and sorted.
func parseDates(rawDates []string, problems *[]string) []time.Time {
	if len(rawDates) == 0 {
		*problems = append(*problems, "-dates is required (YYYY-MM-DD, comma-separated for several)")
		return nil
	}
	seen := map[string]bool{}
	var dates []time.Time
	for _, raw := range rawDates {
		for _, part := range strings.Split(raw, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				*problems = append(*problems, fmt.Sprintf("-dates contains an empty date in %q", raw))
				continue
			}
			d, err := time.Parse("2006-01-02", part)
			if err != nil {
				*problems = append(*problems, fmt.Sprintf("-dates %q is not YYYY-MM-DD", part))
				continue
			}
			key := d.Format("2006-01-02")
			if seen[key] {
				continue
			}
			seen[key] = true
			dates = append(dates, d)
		}
	}
	sort.Slice(dates, func(i, j int) bool { return dates[i].Before(dates[j]) })
	return dates
}

// FromOS is Load backed by the real process environment.
func FromOS(rawDates []string) (Config, error) {
	return Load(os.LookupEnv, rawDates)
}
