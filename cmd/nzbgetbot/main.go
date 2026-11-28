// Command nzbgetbot runs the Telegram bot that drives an NZBGet instance.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/avikekkk/nzbget-telegram-bot-go/internal/bot"
	"github.com/avikekkk/nzbget-telegram-bot-go/internal/config"
	"github.com/avikekkk/nzbget-telegram-bot-go/internal/nzbget"
	"github.com/avikekkk/nzbget-telegram-bot-go/internal/store"
)

// logFile mirrors bot.LogFilePath, which the /logs command uploads.
const logFile = bot.LogFilePath

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	logger, closeLogs, err := setupLogging()
	if err != nil {
		return err
	}
	defer closeLogs()

	cfg, err := config.Load()
	if err != nil {
		var configErr *config.Error
		if errors.As(err, &configErr) {
			return fmt.Errorf("Configuration error: %w", err)
		}
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	absLog, _ := filepath.Abs(logFile)
	logger.Info("Logging to " + absLog)

	nzb := nzbget.New(cfg.NZBGetURL)
	version, err := nzb.Version(ctx)
	if err != nil {
		return fmt.Errorf("failed to load NZBGet: %w", err)
	}
	logger.Info("Loaded NZBGet", "version", version)

	db, err := store.Open(cfg.DatabasePath)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()

	err = bot.New(cfg, logger, db, nzb).Run(ctx)
	logger.Info("Bot stopped")
	if err != nil && ctx.Err() == nil {
		return err
	}
	return nil
}

// setupLogging writes to the console and to a log file that starts fresh on
// every run, so /logs uploads only the current session.
func setupLogging() (*slog.Logger, func(), error) {
	if err := os.MkdirAll(filepath.Dir(logFile), 0o755); err != nil {
		return nil, nil, fmt.Errorf("create log directory: %w", err)
	}

	file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return nil, nil, fmt.Errorf("open log file: %w", err)
	}

	handler := slog.NewTextHandler(io.MultiWriter(os.Stdout, file), &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	logger := slog.New(handler)
	slog.SetDefault(logger)

	return logger, func() { _ = file.Close() }, nil
}
