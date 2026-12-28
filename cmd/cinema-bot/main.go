// Command cinema-bot polls the cinema site and pushes an ntfy notification when
// showtimes for a target date go on sale.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"cinema-bot/internal/config"
	"cinema-bot/internal/notify"
	"cinema-bot/internal/primecinemas"
	"cinema-bot/internal/state"
	"cinema-bot/internal/watch"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	if err := run(log, os.Args[1:]); err != nil {
		log.Error("stopped", "err", err)
		os.Exit(1)
	}
}

// dateArgs collects the -dates flag values. The flag can be comma-separated or
// repeated.
type dateArgs []string

func (d *dateArgs) String() string { return strings.Join(*d, ",") }

func (d *dateArgs) Set(v string) error {
	*d = append(*d, v)
	return nil
}

func run(log *slog.Logger, args []string) error {
	fs := flag.NewFlagSet("cinema-bot", flag.ContinueOnError)
	var rawDates dateArgs
	fs.Var(&rawDates, "dates", "date(s) to watch, YYYY-MM-DD; comma-separated or repeated")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected arguments: %s", strings.Join(fs.Args(), " "))
	}

	cfg, err := config.FromOS(rawDates)
	if err != nil {
		return err
	}
	store, err := state.Open(cfg.StateFile)
	if err != nil {
		return err
	}
	client := primecinemas.New(cfg.ShowtimesURL, 30*time.Second, log)
	ntfy := &notify.Ntfy{
		Server: cfg.NtfyServer,
		Topic:  cfg.NtfyTopic,
		Token:  cfg.NtfyToken,
		HTTP:   &http.Client{Timeout: 30 * time.Second},
	}

	days := make([]string, len(cfg.TargetDates))
	for i, d := range cfg.TargetDates {
		days[i] = d.Format("2006-01-02")
	}
	clickURL := cfg.SiteURL + "/ecommerce/"
	log.Info("watching",
		"dates", days,
		"topic", cfg.NtfyTopic,
		"interval", cfg.PollInterval,
		"feed", cfg.ShowtimesURL,
		"state_file", cfg.StateFile,
	)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	poll := func() {
		pollCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		shows, err := client.Showtimes(pollCtx)
		if err != nil {
			log.Error("poll failed", "dates", days, "err", err)
			return
		}
		now := time.Now()
		for _, date := range cfg.TargetDates {
			day := date.Format("2006-01-02")
			decision := watch.Evaluate(shows, date, now, store.Get(day))
			attrs := []any{
				"date", day,
				"rows", len(shows),
				"matches", decision.Entry.Count,
				"on_sale", decision.Entry.OnSale,
			}
			if len(shows) > 0 {
				attrs = append(attrs, "earliest", shows[0].Start.Format("2006-01-02 15:04"))
			}
			log.Info("poll", attrs...)

			if decision.Notify {
				title := fmt.Sprintf("Showtimes on sale for %s", day)
				if err := ntfy.Send(pollCtx, title, notificationBody(date, decision, clickURL), clickURL); err != nil {
					log.Error("notify failed", "date", day, "err", err)
					continue
				}
				log.Info("notified", "date", day, "matches", decision.Entry.Count)
			}
			if err := store.Put(day, decision.Entry); err != nil {
				log.Error("save state failed", "date", day, "err", err)
			}
		}
	}

	poll()
	ticker := time.NewTicker(cfg.PollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			poll()
		}
	}
}

func notificationBody(date time.Time, decision watch.Decision, clickURL string) string {
	body := fmt.Sprintf("%d showtime(s) for %s are on sale.\n\nBuy: %s",
		decision.Entry.Count, date.Format("2006-01-02"), clickURL)
	if len(decision.Samples) > 0 {
		body += "\n\nExamples:"
		for _, sample := range decision.Samples {
			body += "\n- " + sample
		}
	}
	return body
}
