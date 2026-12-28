package primecinemas

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func fixture(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile("testdata/get_data2.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	return raw
}

func testServer(t *testing.T, body []byte, status int) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func newTestClient(t *testing.T, url string) *Client {
	t.Helper()
	return New(url, 5*time.Second, slog.New(slog.DiscardHandler))
}

func TestShowtimesParsesFeed(t *testing.T) {
	srv := testServer(t, fixture(t), http.StatusOK)

	shows, err := newTestClient(t, srv.URL).Showtimes(context.Background())
	if err != nil {
		t.Fatalf("Showtimes: %v", err)
	}
	if len(shows) != 3 {
		t.Fatalf("got %d showtimes, want 3: %+v", len(shows), shows)
	}

	// Sorted by start across programaciones, whatever the map order was.
	wantStarts := []string{
		"2026-12-27 19:20:00",
		"2026-12-31 16:10:00",
		"2026-12-31 19:20:00",
	}
	for i, want := range wantStarts {
		if got := shows[i].Start.Format(startLayout); got != want {
			t.Errorf("shows[%d].Start = %s, want %s", i, got, want)
		}
	}

	first := shows[0]
	if first.Movie != "AVENGERS: DOOMSDAY - 2D Sub." {
		t.Errorf("Movie = %q", first.Movie)
	}
	if first.Room != "3" || first.Format != "2D" {
		t.Errorf("Room/Format = %q/%q", first.Room, first.Format)
	}
	if shows[1].Room != "1" || shows[1].Format != "3D" {
		t.Errorf("shows[1] Room/Format = %q/%q", shows[1].Room, shows[1].Format)
	}
}

func TestShowtimesHandlesEmptyFeed(t *testing.T) {
	srv := testServer(t, []byte(`{}`), http.StatusOK)

	shows, err := newTestClient(t, srv.URL).Showtimes(context.Background())
	if err != nil {
		t.Fatalf("Showtimes: %v", err)
	}
	if len(shows) != 0 {
		t.Fatalf("got %d showtimes, want 0", len(shows))
	}
}

func TestShowtimesReportsHTTPStatus(t *testing.T) {
	srv := testServer(t, []byte("boom"), http.StatusInternalServerError)

	_, err := newTestClient(t, srv.URL).Showtimes(context.Background())
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Fatalf("err = %v", err)
	}
}

func TestShowtimesRejectsHTMLResponse(t *testing.T) {
	srv := testServer(t, []byte("<!DOCTYPE html><html></html>"), http.StatusOK)

	_, err := newTestClient(t, srv.URL).Showtimes(context.Background())
	if err == nil || !strings.Contains(err.Error(), "HTML instead of JSON") {
		t.Fatalf("err = %v", err)
	}
}

func TestShowtimesRejectsMalformedJSON(t *testing.T) {
	srv := testServer(t, []byte(`{"3462":`), http.StatusOK)

	_, err := newTestClient(t, srv.URL).Showtimes(context.Background())
	if err == nil || !strings.Contains(err.Error(), "decode showtimes feed") {
		t.Fatalf("err = %v", err)
	}
}

func TestShowtimesRejectsUnknownDatetime(t *testing.T) {
	body := []byte(`{"1":{"peliculas":{"2":{"datos_horario":{},"datos_pelicula":{"name":"M"},"horarios":{"3":{"datos_horario":{"id":"3","start_datetime":"31/12/2026 19:20"}}}}}}}`)
	srv := testServer(t, body, http.StatusOK)

	_, err := newTestClient(t, srv.URL).Showtimes(context.Background())
	if err == nil || !strings.Contains(err.Error(), "bad start_datetime") {
		t.Fatalf("err = %v", err)
	}
}
