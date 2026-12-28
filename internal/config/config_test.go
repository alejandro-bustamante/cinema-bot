package config

import (
	"strings"
	"testing"
	"time"
)

func lookup(values map[string]string) Env {
	return func(key string) (string, bool) {
		v, ok := values[key]
		return v, ok
	}
}

func validEnv() map[string]string {
	return map[string]string{
		"TARGET_DATE": "2026-12-31",
		"NTFY_TOPIC":  "cinema-bot-test",
	}
}

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load(lookup(validEnv()))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := cfg.TargetDate.Format("2006-01-02"); got != "2026-12-31" {
		t.Errorf("TargetDate = %s", got)
	}
	if cfg.PollInterval != time.Minute {
		t.Errorf("PollInterval = %s, want 1m", cfg.PollInterval)
	}
	if cfg.ShowtimesURL != DefaultShowtimesURL {
		t.Errorf("ShowtimesURL = %s", cfg.ShowtimesURL)
	}
	if cfg.SiteURL != DefaultSiteURL {
		t.Errorf("SiteURL = %s", cfg.SiteURL)
	}
	if cfg.NtfyServer != "https://ntfy.sh" {
		t.Errorf("NtfyServer = %s", cfg.NtfyServer)
	}
	if cfg.StateFile != "state.json" {
		t.Errorf("StateFile = %s", cfg.StateFile)
	}
}

func TestLoadOverridesURLs(t *testing.T) {
	env := validEnv()
	env["SHOWTIMES_URL"] = "http://127.0.0.1:8080/feed"
	env["SITE_URL"] = "https://example.test/"
	cfg, err := Load(lookup(env))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.ShowtimesURL != "http://127.0.0.1:8080/feed" {
		t.Errorf("ShowtimesURL = %s", cfg.ShowtimesURL)
	}
	if cfg.SiteURL != "https://example.test" {
		t.Errorf("SiteURL = %s", cfg.SiteURL)
	}
}

func TestLoadRejectsBadInput(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(map[string]string)
		wantErr string
	}{
		{"missing date", func(m map[string]string) { delete(m, "TARGET_DATE") }, "TARGET_DATE is required"},
		{"bad date", func(m map[string]string) { m["TARGET_DATE"] = "31/12/2026" }, "not YYYY-MM-DD"},
		{"missing topic", func(m map[string]string) { delete(m, "NTFY_TOPIC") }, "NTFY_TOPIC is required"},
		{"bad interval", func(m map[string]string) { m["POLL_INTERVAL"] = "soon" }, "not a duration"},
		{"too fast", func(m map[string]string) { m["POLL_INTERVAL"] = "5s" }, "minimum"},
		{"bad feed url", func(m map[string]string) { m["SHOWTIMES_URL"] = "beltron.primecinemas.com.bo/feed" }, "SHOWTIMES_URL"},
		{"bad site url", func(m map[string]string) { m["SITE_URL"] = "primecinemas.com.bo" }, "SITE_URL"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			env := validEnv()
			tc.mutate(env)
			_, err := Load(lookup(env))
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("error %q does not contain %q", err, tc.wantErr)
			}
		})
	}
}

func TestLoadReportsEveryProblem(t *testing.T) {
	_, err := Load(lookup(map[string]string{}))
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, want := range []string{"TARGET_DATE", "NTFY_TOPIC"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not mention %s: %v", want, err)
		}
	}
}

func TestLoadAcceptsLongInterval(t *testing.T) {
	env := validEnv()
	env["POLL_INTERVAL"] = "5m"
	cfg, err := Load(lookup(env))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.PollInterval != 5*time.Minute {
		t.Errorf("PollInterval = %s", cfg.PollInterval)
	}
}
