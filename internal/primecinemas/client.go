// Package primecinemas reads the cinema site's public showtimes feed.
package primecinemas

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"time"
)

// DefaultURL is the feed the site's ecommerce page reads its showtimes from.
const DefaultURL = "https://beltron.primecinemas.com.bo/gomm_cinema/online/get_data2"

// maxBody caps how much of the feed response is read. The real feed is a few
// hundred kilobytes.
const maxBody = 8 << 20

// startLayout is how the feed writes a datetime: 2026-12-27 19:20:00.
const startLayout = "2006-01-02 15:04:05"

// Showtime is one scheduled function: a movie at a time in a room.
type Showtime struct {
	Movie  string
	Start  time.Time
	Room   string
	Format string
}

// Client reads the showtimes feed without any session or credentials.
type Client struct {
	url  string
	http *http.Client
	log  *slog.Logger
}

// New builds a Client for feedURL.
func New(feedURL string, timeout time.Duration, log *slog.Logger) *Client {
	if log == nil {
		log = slog.Default()
	}
	return &Client{
		url:  feedURL,
		http: &http.Client{Timeout: timeout},
		log:  log,
	}
}

// Showtimes returns every showtime the feed lists, sorted by start time. It makes
// exactly one request.
func (c *Client) Showtimes(ctx context.Context) ([]Showtime, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url, nil)
	if err != nil {
		return nil, fmt.Errorf("build showtimes request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("showtimes request: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return nil, fmt.Errorf("read showtimes response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("showtimes: status %s", resp.Status)
	}
	return parseFeed(body)
}

// The feed is an object keyed by programación id. A programación is one day that
// has functions; it holds its movies, and each movie holds its showtimes.
type programacion struct {
	Peliculas map[string]struct {
		DatosPelicula struct {
			Name string `json:"name"`
		} `json:"datos_pelicula"`
		Horarios map[string]struct {
			DatosHorario struct {
				ID           string `json:"id"`
				CinemaRoomID string `json:"cinema_room_id"`
				StartDate    string `json:"start_datetime"`
				Type         string `json:"tipo"`
			} `json:"datos_horario"`
		} `json:"horarios"`
	} `json:"peliculas"`
}

func parseFeed(body []byte) ([]Showtime, error) {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) > 0 && trimmed[0] == '<' {
		return nil, errors.New("showtimes: the site returned HTML instead of JSON (feed address changed or blocked)")
	}
	var feed map[string]programacion
	if err := json.Unmarshal(trimmed, &feed); err != nil {
		return nil, fmt.Errorf("decode showtimes feed: %w", err)
	}

	shows := make([]Showtime, 0)
	for prgID, prg := range feed {
		for _, movie := range prg.Peliculas {
			name := strings.TrimSpace(movie.DatosPelicula.Name)
			for _, horario := range movie.Horarios {
				h := horario.DatosHorario
				start, err := time.Parse(startLayout, strings.TrimSpace(h.StartDate))
				if err != nil {
					return nil, fmt.Errorf("showtime %s in programación %s: bad start_datetime %q: %w", h.ID, prgID, h.StartDate, err)
				}
				shows = append(shows, Showtime{
					Movie:  name,
					Start:  start,
					Room:   strings.TrimSpace(h.CinemaRoomID),
					Format: strings.TrimSpace(h.Type),
				})
			}
		}
	}
	sort.Slice(shows, func(i, j int) bool {
		if !shows[i].Start.Equal(shows[j].Start) {
			return shows[i].Start.Before(shows[j].Start)
		}
		return shows[i].Movie < shows[j].Movie
	})
	return shows, nil
}
