// Package bot turns incoming Telegram messages into cobalt downloads.
package bot

import (
	"context"
	"io"
	"log/slog"
	"regexp"

	"github.com/lucash-ribeiro/cobalt-telegram-bot/internal/cobalt"
	"github.com/lucash-ribeiro/cobalt-telegram-bot/internal/telegram"
)

const (
	promptForLink = "Send me a link and I'll download the media."
	failureNotice = "Couldn't download that link. It may be unsupported or private."
)

var urlPattern = regexp.MustCompile(`https?://\S+`)

// Resolver turns a source URL into downloadable media.
type Resolver interface {
	Resolve(ctx context.Context, sourceURL string) ([]cobalt.Media, error)
}

// Downloader streams the bytes behind a media URL.
type Downloader interface {
	Download(ctx context.Context, mediaURL string) (io.ReadCloser, error)
}

// Messenger sends replies back to a Telegram chat.
type Messenger interface {
	SendMessage(ctx context.Context, chatID int64, text string) error
	SendFile(ctx context.Context, chatID int64, kind telegram.FileKind, filename string, content io.Reader) error
}

// Bot wires the resolver, downloader and messenger together.
type Bot struct {
	resolver   Resolver
	downloader Downloader
	messenger  Messenger
	log        *slog.Logger
	allowed    map[int64]struct{} // nil means every chat is served
}

// New builds a Bot from its collaborators.
func New(r Resolver, d Downloader, m Messenger, log *slog.Logger) *Bot {
	return &Bot{resolver: r, downloader: d, messenger: m, log: log}
}

// HandleMessage downloads the first link in msg and sends the media back.
func (b *Bot) HandleMessage(ctx context.Context, msg telegram.Message) {
	if !b.permits(msg.Chat.ID) {
		return
	}
	link := urlPattern.FindString(msg.Text)
	if link == "" {
		b.reply(ctx, msg.Chat.ID, promptForLink)
		return
	}
	items, err := b.resolver.Resolve(ctx, link)
	if err != nil {
		b.fail(ctx, msg.Chat.ID, err)
		return
	}
	for _, item := range items {
		if err := b.deliver(ctx, msg.Chat.ID, item); err != nil {
			b.fail(ctx, msg.Chat.ID, err)
			return
		}
	}
}

func (b *Bot) deliver(ctx context.Context, chatID int64, item cobalt.Media) error {
	body, err := b.downloader.Download(ctx, item.URL)
	if err != nil {
		return err
	}
	defer body.Close()
	return b.messenger.SendFile(ctx, chatID, fileKind(item.Kind), filenameFor(item), body)
}

func fileKind(k cobalt.Kind) telegram.FileKind {
	if k == cobalt.KindPhoto {
		return telegram.FilePhoto
	}
	return telegram.FileVideo
}

func filenameFor(item cobalt.Media) string {
	if item.Filename != "" {
		return item.Filename
	}
	if item.Kind == cobalt.KindPhoto {
		return "media.jpg"
	}
	return "media.mp4"
}

func (b *Bot) fail(ctx context.Context, chatID int64, err error) {
	b.log.Error("download failed", "chat_id", chatID, "error", err)
	b.reply(ctx, chatID, failureNotice)
}

func (b *Bot) reply(ctx context.Context, chatID int64, text string) {
	if err := b.messenger.SendMessage(ctx, chatID, text); err != nil {
		b.log.Error("reply failed", "chat_id", chatID, "error", err)
	}
}
