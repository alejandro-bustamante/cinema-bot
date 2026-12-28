//go:build integration

package main

import (
	"bufio"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"cinema-bot/internal/notify"
	"cinema-bot/internal/primecinemas"
	"cinema-bot/internal/state"
	"cinema-bot/internal/watch"
)

// TestLiveShowtimes asks for a date, polls the real showtimes feed and, when
// showtimes exist, publishes the notification to ntfy.sh on NTFY_TEST_TOPIC.
// It prints the test topic before asking for the date so the phone can
// subscribe first. It never writes the state file.
//
// Run with: go test -count=1 -tags integration ./cmd/cinema-bot -run TestLiveShowtimes -v
func TestLiveShowtimes(t *testing.T) {
	topic := strings.TrimSpace(os.Getenv("NTFY_TEST_TOPIC"))
	if topic == "" {
		t.Fatal("NTFY_TEST_TOPIC is not set; load .env first: set -a; . ./.env; set +a")
	}
	server := strings.TrimSpace(os.Getenv("NTFY_SERVER"))
	if server == "" {
		server = "https://ntfy.sh"
	}
	token := strings.TrimSpace(os.Getenv("NTFY_TOKEN"))

	base := strings.TrimRight(server, "/")
	fmt.Printf("Test topic: %s\n", topic)
	fmt.Printf("Subscribe in the ntfy app (server %s) before you enter the date.\n\n", base)
	fmt.Printf("  https://ntfy.sh/%s\n\n", topic)

	var in *os.File
	if tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0); err == nil {
		defer tty.Close()
		in = tty
	} else {
		in = os.Stdin
	}
	reader := bufio.NewReader(in)
	var date time.Time
	for {
		fmt.Fprint(in, "Date to check (YYYY-MM-DD): ")
		line, err := reader.ReadString('\n')
		if err != nil && strings.TrimSpace(line) == "" {
			t.Fatalf("read date: %v", err)
		}
		raw := strings.TrimSpace(line)
		date, err = time.Parse("2006-01-02", raw)
		if err == nil {
			break
		}
		fmt.Fprintf(in, "%q is not YYYY-MM-DD, try again.\n", raw)
	}

	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	client := primecinemas.New(primecinemas.DefaultURL, 30*time.Second, log)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	shows, err := client.Showtimes(ctx)
	if err != nil {
		t.Fatalf("could not fetch showtimes: %v", err)
	}
	if len(shows) == 0 {
		t.Fatalf("showtimes feed is empty")
	}

	day := date.Format("2006-01-02")
	decision := watch.Evaluate(shows, date, time.Now(), state.Entry{})
	if decision.Entry.Count == 0 {
		fmt.Printf("No showtimes found for %s (feed has %d showtimes). No notification sent.\n", day, len(shows))
		return
	}

	title := fmt.Sprintf("Showtimes on sale for %s", day)
	clickURL := "https://primecinemas.com.bo/ecommerce/"
	ntfy := &notify.Ntfy{
		Server: base,
		Topic:  topic,
		Token:  token,
		HTTP:   &http.Client{Timeout: 30 * time.Second},
	}
	if err := ntfy.Send(ctx, title, notificationBody(date, decision, clickURL), clickURL); err != nil {
		t.Fatalf("could not publish to ntfy: %v", err)
	}

	fmt.Printf("\nSent to ntfy topic %s (%s/%s). Check the phone.\n", topic, base, topic)
	fmt.Printf("Title: %s\n\n%s\n", title, notificationBody(date, decision, clickURL))
}
