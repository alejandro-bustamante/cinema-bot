// Package primecinemas logs in to the cinema site and reads its showtimes.
package primecinemas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// sessionCookiePrefix marks a logged-in WordPress session.
const sessionCookiePrefix = "wordpress_logged_in"

// showtimeColumns is how many DataTables columns the request declares. The site's
// exact schema is undocumented; the rows are read as text, not by column name.
const showtimeColumns = 10

// Client reads showtimes from the site with a dedicated account.
type Client struct {
	baseURL  string
	user     string
	password string
	http     *http.Client
	log      *slog.Logger
}

// New builds a Client. It logs in on every call to Showtimes, so no session
// survives between polls.
func New(baseURL, user, password string, timeout time.Duration, log *slog.Logger) (*Client, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, fmt.Errorf("create cookie jar: %w", err)
	}
	if log == nil {
		log = slog.Default()
	}
	return &Client{
		baseURL:  strings.TrimRight(baseURL, "/"),
		user:     user,
		password: password,
		http:     &http.Client{Jar: jar, Timeout: timeout},
		log:      log,
	}, nil
}

// Showtimes returns one text per showtime currently on sale. It makes exactly two
// requests: a login, then the showtimes query.
func (c *Client) Showtimes(ctx context.Context) ([]string, error) {
	if err := c.login(ctx); err != nil {
		return nil, err
	}
	return c.fetchShowtimes(ctx)
}

func (c *Client) login(ctx context.Context) error {
	form := url.Values{
		"log":         {c.user},
		"pwd":         {c.password},
		"wp-submit":   {"Log In"},
		"redirect_to": {c.baseURL + "/wp-admin/"},
		"testcookie":  {"1"},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/wp-login.php", strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("build login request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("login request: %w", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))

	base, err := url.Parse(c.baseURL)
	if err != nil {
		return fmt.Errorf("parse base URL: %w", err)
	}
	for _, cookie := range c.http.Jar.Cookies(base) {
		if strings.HasPrefix(cookie.Name, sessionCookiePrefix) {
			return nil
		}
	}
	return errors.New("login failed: no session cookie returned (check the account and password)")
}

func (c *Client) fetchShowtimes(ctx context.Context) ([]string, error) {
	query := url.Values{
		"action":           {"datatables_tickets"},
		"draw":             {"1"},
		"start":            {"0"},
		"length":           {"500"},
		"order[0][column]": {"0"},
		"order[0][dir]":    {"desc"},
		"search[value]":    {""},
		"search[regex]":    {"false"},
	}
	for i := range showtimeColumns {
		key := "columns[" + strconv.Itoa(i) + "]"
		query.Set(key+"[data]", strconv.Itoa(i))
		query.Set(key+"[name]", "")
		query.Set(key+"[searchable]", "true")
		query.Set(key+"[orderable]", "true")
		query.Set(key+"[search][value]", "")
		query.Set(key+"[search][regex]", "false")
	}

	endpoint := c.baseURL + "/wp-admin/admin-ajax.php?" + query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("build showtimes request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	req.Header.Set("Referer", c.baseURL+"/")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("showtimes request: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, fmt.Errorf("read showtimes response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("showtimes: status %s", resp.Status)
	}
	return parseRows(body)
}

// parseRows extracts the DataTables data array and turns each row into text.
func parseRows(body []byte) ([]string, error) {
	trimmed := strings.TrimSpace(string(body))
	if strings.HasPrefix(trimmed, "<") {
		return nil, errors.New("showtimes: the site returned HTML instead of JSON (session expired or endpoint changed)")
	}
	var payload struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("decode showtimes: %w", err)
	}
	rows := make([]string, 0, len(payload.Data))
	for _, raw := range payload.Data {
		var v any
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, fmt.Errorf("decode showtime row: %w", err)
		}
		rows = append(rows, CleanText(v))
	}
	return rows, nil
}

var tagPattern = strings.NewReplacer("<br>", " ", "<br/>", " ", "<br />", " ")

// CleanText flattens any JSON value into readable plain text.
func CleanText(v any) string {
	var b strings.Builder
	appendValue(&b, v)
	return squeeze(b.String())
}

func appendValue(b *strings.Builder, v any) {
	switch t := v.(type) {
	case nil:
	case string:
		b.WriteString(html.UnescapeString(stripTags(t)))
		b.WriteByte(' ')
	case float64:
		b.WriteString(strconv.FormatFloat(t, 'f', -1, 64))
		b.WriteByte(' ')
	case bool:
		b.WriteString(strconv.FormatBool(t))
		b.WriteByte(' ')
	case []any:
		for _, item := range t {
			appendValue(b, item)
		}
	case map[string]any:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			appendValue(b, t[k])
		}
	}
}

func stripTags(s string) string {
	if !strings.ContainsAny(s, "<>") {
		return s
	}
	s = tagPattern.Replace(s)
	var b strings.Builder
	depth := 0
	for _, r := range s {
		switch r {
		case '<':
			depth++
		case '>':
			if depth > 0 {
				depth--
			}
			b.WriteByte(' ')
		default:
			if depth == 0 {
				b.WriteRune(r)
			}
		}
	}
	return b.String()
}

func squeeze(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
