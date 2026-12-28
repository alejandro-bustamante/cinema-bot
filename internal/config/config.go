// Package config reads the bot's settings from the environment.
package config

import (
	"fmt"
	"net/url"
	"os"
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

// Config holds every setting the bot needs to run.
type Config struct {
	TargetDate   time.Time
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

// Load builds a Config from the environment. It returns every problem it finds at
// once, so a misconfigured container fails in one restart instead of many.
func Load(lookup Env) (Config, error) {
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

	rawDate := get("TARGET_DATE", "")
	if rawDate == "" {
		problems = append(problems, "TARGET_DATE is required (YYYY-MM-DD)")
	} else if d, err := time.Parse("2006-01-02", rawDate); err != nil {
		problems = append(problems, fmt.Sprintf("TARGET_DATE %q is not YYYY-MM-DD", rawDate))
	} else {
		cfg.TargetDate = d
	}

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
	cfg.NtfyTopic = get("NTFY_TOPIC", "")
	if cfg.NtfyTopic == "" {
		problems = append(problems, "NTFY_TOPIC is required")
	}
	cfg.NtfyToken = get("NTFY_TOKEN", "")

	cfg.StateFile = get("STATE_FILE", "state.json")

	if len(problems) > 0 {
		return Config{}, fmt.Errorf("invalid configuration:\n  - %s", strings.Join(problems, "\n  - "))
	}
	return cfg, nil
}

// FromOS is Load backed by the real process environment.
func FromOS() (Config, error) {
	return Load(os.LookupEnv)
}
