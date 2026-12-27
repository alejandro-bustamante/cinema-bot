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
	client, err := primecinemas.New(cfg.BaseURL, cfg.User, cfg.Password, 30*time.Second, log)
	if err != nil {
		return err
	}
	ntfy := &notify.Ntfy{
		Server: cfg.NtfyServer,
		Topic:  cfg.NtfyTopic,
		Token:  cfg.NtfyToken,
		HTTP:   &http.Client{Timeout: 30 * time.Second},
	}

	dateKey := cfg.TargetDate.Format("2006-01-02")
	log.Info("watching",
		"date", dateKey,
		"interval", cfg.PollInterval,
		"site", cfg.BaseURL,
		"state_file", cfg.StateFile,
	)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	poll := func() {
		pollCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		rows, err := client.Showtimes(pollCtx)
		if err != nil {
			log.Error("poll failed", "date", dateKey, "err", err)
			return
		}
		decision := watch.Evaluate(rows, cfg.TargetDate, time.Now(), store.Get(dateKey))
		log.Info("poll",
			"date", dateKey,
			"rows", len(rows),
			"matches", decision.Entry.Count,
			"on_sale", decision.Entry.OnSale,
		)

		if decision.Notify {
			title := fmt.Sprintf("Tickets on sale for %s", dateKey)
			if err := ntfy.Send(pollCtx, title, notificationBody(cfg.TargetDate, decision), cfg.BaseURL+"/ecommerce/"); err != nil {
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

func notificationBody(date time.Time, decision watch.Decision) string {
	body := fmt.Sprintf("%d showtime(s) for %s are on sale.\n\nBuy: https://primecinemas.com.bo/ecommerce/",
		decision.Entry.Count, date.Format("2006-01-02"))
	if len(decision.Samples) > 0 {
		body += "\n\nExamples:"
		for _, sample := range decision.Samples {
			body += "\n- " + sample
		}
	}
	return body
}
