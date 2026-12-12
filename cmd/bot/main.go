// Command bot runs the cobalt Telegram bot.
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

	"github.com/lucash-ribeiro/cobalt-telegram-bot/internal/bot"
	"github.com/lucash-ribeiro/cobalt-telegram-bot/internal/cobalt"
	"github.com/lucash-ribeiro/cobalt-telegram-bot/internal/telegram"
)

const telegramAPI = "https://api.telegram.org"

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("fatal", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	token, cobaltURL, err := readConfig()
	if err != nil {
		return err
	}
	httpClient := &http.Client{Timeout: 5 * time.Minute}
	tg := telegram.NewClient(telegramAPI, token, httpClient)
	cb := cobalt.NewClient(cobaltURL, os.Getenv("COBALT_API_KEY"), httpClient)
	b := bot.New(cb, bot.NewHTTPDownloader(httpClient), tg, log)
	// Fail closed: the bot spends paid proxy bandwidth, so it never starts open to everyone.
	allowed, err := bot.ParseChatIDs(os.Getenv("ALLOWED_CHAT_IDS"))
	if err != nil {
		return fmt.Errorf("reading ALLOWED_CHAT_IDS: %w", err)
	}
	b.RestrictTo(allowed)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	log.Info("bot started")
	bot.Run(ctx, tg, b.HandleMessage)
	return nil
}

func readConfig() (token, cobaltURL string, err error) {
	token, cobaltURL = os.Getenv("TELEGRAM_TOKEN"), os.Getenv("COBALT_API_URL")
	if token == "" || cobaltURL == "" {
		return "", "", fmt.Errorf("TELEGRAM_TOKEN and COBALT_API_URL must be set (token set=%t, url=%q)", token != "", cobaltURL)
	}
	return token, cobaltURL, nil
}
