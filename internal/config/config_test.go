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
	return map[string]string{}
}

func validDates() []string {
	return []string{"2026-12-31"}
}

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load(lookup(validEnv()), validDates())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(cfg.TargetDates) != 1 || cfg.TargetDates[0].Format("2006-01-02") != "2026-12-31" {
		t.Errorf("TargetDates = %v", cfg.TargetDates)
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
	if cfg.NtfyTopic != NtfyTopic || cfg.NtfyTopic == "" {
		t.Errorf("NtfyTopic = %q, want the built-in topic", cfg.NtfyTopic)
	}
	if cfg.StateFile != "state.json" {
		t.Errorf("StateFile = %s", cfg.StateFile)
	}
}

func TestParseDates(t *testing.T) {
	tests := []struct {
		name      string
		raw       []string
		wantDates []string
		wantErr   string
	}{
		{
			name:      "single date",
			raw:       []string{"2026-12-31"},
			wantDates: []string{"2026-12-31"},
		},
		{
			name:      "comma separated",
			raw:       []string{"2027-01-01, 2026-12-31"},
			wantDates: []string{"2026-12-31", "2027-01-01"},
		},
		{
			name:      "repeated flag and duplicates",
			raw:       []string{"2026-12-31", "2027-01-01,2026-12-31"},
			wantDates: []string{"2026-12-31", "2027-01-01"},
		},
		{
			name:    "missing",
			raw:     nil,
			wantErr: "-dates is required",
		},
		{
			name:    "bad date",
			raw:     []string{"31/12/2026"},
			wantErr: "not YYYY-MM-DD",
		},
		{
			name:    "empty entry",
			raw:     []string{"2026-12-31,"},
			wantErr: "empty date",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := Load(lookup(validEnv()), tc.raw)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatal("expected an error")
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Errorf("error %q does not contain %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			var got []string
			for _, d := range cfg.TargetDates {
				got = append(got, d.Format("2006-01-02"))
			}
			if strings.Join(got, ",") != strings.Join(tc.wantDates, ",") {
				t.Errorf("TargetDates = %v, want %v", got, tc.wantDates)
			}
		})
	}
}

func TestLoadOverridesURLs(t *testing.T) {
	env := validEnv()
	env["SHOWTIMES_URL"] = "http://127.0.0.1:8080/feed"
	env["SITE_URL"] = "https://example.test/"
	cfg, err := Load(lookup(env), validDates())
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
		{"bad interval", func(m map[string]string) { m["POLL_INTERVAL"] = "soon" }, "not a duration"},
		{"too fast", func(m map[string]string) { m["POLL_INTERVAL"] = "5s" }, "minimum"},
		{"bad feed url", func(m map[string]string) { m["SHOWTIMES_URL"] = "beltron.primecinemas.com.bo/feed" }, "SHOWTIMES_URL"},
		{"bad site url", func(m map[string]string) { m["SITE_URL"] = "primecinemas.com.bo" }, "SITE_URL"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			env := validEnv()
			tc.mutate(env)
			_, err := Load(lookup(env), validDates())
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
	env := map[string]string{"POLL_INTERVAL": "soon"}
	_, err := Load(lookup(env), []string{"bad-date"})
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, want := range []string{"-dates", "POLL_INTERVAL"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not mention %s: %v", want, err)
		}
	}
}

func TestLoadAcceptsLongInterval(t *testing.T) {
	env := validEnv()
	env["POLL_INTERVAL"] = "5m"
	cfg, err := Load(lookup(env), validDates())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.PollInterval != 5*time.Minute {
		t.Errorf("PollInterval = %s", cfg.PollInterval)
	}
}
