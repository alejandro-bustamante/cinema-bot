// Command cinema-bot polls the cinema site and pushes an ntfy notification when
// showtimes for the target date go on sale.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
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
	if err := run(log); err != nil {
		log.Error("stopped", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := config.FromOS()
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

	dateKey := cfg.TargetDate.Format("2006-01-02")
	clickURL := cfg.SiteURL + "/ecommerce/"
	log.Info("watching",
		"date", dateKey,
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
			log.Error("poll failed", "date", dateKey, "err", err)
			return
		}
		decision := watch.Evaluate(shows, cfg.TargetDate, time.Now(), store.Get(dateKey))
		attrs := []any{
			"date", dateKey,
			"rows", len(shows),
			"matches", decision.Entry.Count,
			"on_sale", decision.Entry.OnSale,
		}
		if len(shows) > 0 {
			attrs = append(attrs, "earliest", shows[0].Start.Format("2006-01-02 15:04"))
		}
		log.Info("poll", attrs...)

		if decision.Notify {
			title := fmt.Sprintf("Showtimes on sale for %s", dateKey)
			if err := ntfy.Send(pollCtx, title, notificationBody(cfg.TargetDate, decision, clickURL), clickURL); err != nil {
				log.Error("notify failed", "date", dateKey, "err", err)
				return
			}
			log.Info("notified", "date", dateKey, "matches", decision.Entry.Count)
		}
		if err := store.Put(dateKey, decision.Entry); err != nil {
			log.Error("save state failed", "date", dateKey, "err", err)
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
