package primecinemas

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const showtimesJSON = `{
  "draw": 1,
  "recordsTotal": 2,
  "recordsFiltered": 2,
  "data": [
    ["15943", "Duna: Parte tres", "31/12/2026", "18:00", "<b>Sala 5</b>", "Doblada"],
    {"id": 7, "movie": "Hechizo", "date": "30/12/2026 &amp; 31/12/2026", "time": "20:30"}
  ]
}`

func testServer(t *testing.T, loginOK bool) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/wp-login.php" && r.Method == http.MethodPost:
			if !loginOK {
				http.Error(w, "bad password", http.StatusOK)
				return
			}
			_ = r.ParseForm()
			if r.Form.Get("log") != "bot" || r.Form.Get("pwd") != "pw" {
				http.Error(w, "bad credentials", http.StatusOK)
				return
			}
			http.SetCookie(w, &http.Cookie{Name: "wordpress_logged_in_abc", Value: "1", Path: "/"})
			http.Redirect(w, r, "/wp-admin/", http.StatusFound)
		case r.URL.Path == "/wp-admin/":
			_, _ = w.Write([]byte("<html>dashboard</html>"))
		case r.URL.Path == "/wp-admin/admin-ajax.php":
			if r.URL.Query().Get("action") != "datatables_tickets" {
				http.Error(w, "unknown action", http.StatusBadRequest)
				return
			}
			if _, err := r.Cookie("wordpress_logged_in_abc"); err != nil {
				w.Header().Set("Content-Type", "text/html")
				_, _ = w.Write([]byte("<html>login</html>"))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(showtimesJSON))
		default:
			http.NotFound(w, r)
		}
	}))
}

func newTestClient(t *testing.T, baseURL string) *Client {
	t.Helper()
	c, err := New(baseURL, "bot", "pw", 5*time.Second, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c
}

func TestShowtimesLogsInAndParsesRows(t *testing.T) {
	srv := testServer(t, true)
	defer srv.Close()

	rows, err := newTestClient(t, srv.URL).Showtimes(context.Background())
	if err != nil {
		t.Fatalf("Showtimes: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2: %q", len(rows), rows)
	}
	if !strings.Contains(rows[0], "31/12/2026") || !strings.Contains(rows[0], "Sala 5") {
		t.Errorf("row 0 = %q", rows[0])
	}
	if strings.Contains(rows[0], "<b>") {
		t.Errorf("row 0 still has HTML: %q", rows[0])
	}
	if !strings.Contains(rows[1], "Hechizo") || !strings.Contains(rows[1], "&") {
		t.Errorf("row 1 = %q", rows[1])
	}
}

func TestShowtimesFailsWithoutSessionCookie(t *testing.T) {
	srv := testServer(t, false)
	defer srv.Close()

	_, err := newTestClient(t, srv.URL).Showtimes(context.Background())
	if err == nil || !strings.Contains(err.Error(), "no session cookie") {
		t.Fatalf("err = %v", err)
	}
}

func TestShowtimesRejectsHTMLResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/wp-login.php" {
			http.SetCookie(w, &http.Cookie{Name: "wordpress_logged_in_x", Value: "1", Path: "/"})
			return
		}
		_, _ = w.Write([]byte("<!DOCTYPE html><html></html>"))
	}))
	defer srv.Close()

	_, err := newTestClient(t, srv.URL).Showtimes(context.Background())
	if err == nil || !strings.Contains(err.Error(), "HTML instead of JSON") {
		t.Fatalf("err = %v", err)
	}
}

func TestShowtimesReportsHTTPStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/wp-login.php" {
			http.SetCookie(w, &http.Cookie{Name: "wordpress_logged_in_x", Value: "1", Path: "/"})
			return
		}
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()

	_, err := newTestClient(t, srv.URL).Showtimes(context.Background())
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Fatalf("err = %v", err)
	}
}
