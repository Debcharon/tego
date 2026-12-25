package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Debcharon/tego/internal/bot"
	"github.com/Debcharon/tego/internal/config"
	"github.com/Debcharon/tego/internal/store"
	"github.com/Debcharon/tego/internal/telegram"
)

var version = "v1.261225.0"

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))
	if err := run(); err != nil {
		slog.Error("Bot exited", "reason", err.Error())
		os.Exit(1)
	}
}

func run() error {
	dataDir := flag.String("data-dir", "data", "directory containing bot.db")
	flag.Parse()
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	db, err := store.Open(*dataDir)
	if err != nil {
		return errors.New("cannot open SQLite database")
	}
	defer db.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	client := telegram.New(cfg.Token)
	me, err := client.GetMe(ctx)
	if err != nil {
		return errors.New("Telegram getMe failed, check BOT_TOKEN and connectivity")
	}
	relay, err := bot.New(db, client, me.Username, cfg.AdminID, cfg.Verification, version)
	if err != nil {
		return errors.New("cannot load bot settings")
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: relay.LogLevel()})))
	if err := relay.Run(ctx, client); err != nil {
		return errors.New("polling stopped, check database and service logs")
	}
	return nil
}
