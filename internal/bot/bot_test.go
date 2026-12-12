package bot

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/lucash-ribeiro/cobalt-telegram-bot/internal/cobalt"
	"github.com/lucash-ribeiro/cobalt-telegram-bot/internal/telegram"
)

type fakeResolver struct {
	items []cobalt.Media
	err   error
	asked string
}

func (f *fakeResolver) Resolve(_ context.Context, u string) ([]cobalt.Media, error) {
	f.asked = u
	return f.items, f.err
}

type fakeDownloader struct{ err error }

func (f fakeDownloader) Download(_ context.Context, _ string) (io.ReadCloser, error) {
	if f.err != nil {
		return nil, f.err
	}
	return io.NopCloser(strings.NewReader("data")), nil
}

type sentFile struct {
	kind     telegram.FileKind
	filename string
}

type fakeMessenger struct {
	texts []string
	files []sentFile
}

func (f *fakeMessenger) SendMessage(_ context.Context, _ int64, text string) error {
	f.texts = append(f.texts, text)
	return nil
}

func (f *fakeMessenger) SendFile(_ context.Context, _ int64, k telegram.FileKind, name string, _ io.Reader) error {
	f.files = append(f.files, sentFile{k, name})
	return nil
}

func newBot(r *fakeResolver, d fakeDownloader, m *fakeMessenger) *Bot {
	return New(r, d, m, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func message(text string) telegram.Message {
	var m telegram.Message
	m.Text = text
	m.Chat.ID = 1
	return m
}

func TestHandleMessageWithoutLinkAsksForOne(t *testing.T) {
	m := &fakeMessenger{}
	newBot(&fakeResolver{}, fakeDownloader{}, m).HandleMessage(context.Background(), message("hello"))
	if len(m.texts) != 1 || !strings.Contains(m.texts[0], "link") {
		t.Fatalf("texts=%v, want a prompt asking for a link", m.texts)
	}
}

func TestHandleMessageSendsResolvedVideo(t *testing.T) {
	r := &fakeResolver{items: []cobalt.Media{{URL: "http://x/v", Filename: "v.mp4", Kind: cobalt.KindVideo}}}
	m := &fakeMessenger{}
	newBot(r, fakeDownloader{}, m).HandleMessage(context.Background(), message("look https://youtu.be/abc now"))
	if r.asked != "https://youtu.be/abc" {
		t.Fatalf("resolver asked %q, want the extracted URL", r.asked)
	}
	if len(m.files) != 1 || m.files[0] != (sentFile{telegram.FileVideo, "v.mp4"}) {
		t.Fatalf("files=%v, want one video v.mp4", m.files)
	}
}

func TestHandleMessageMapsPhotoKind(t *testing.T) {
	r := &fakeResolver{items: []cobalt.Media{{URL: "http://x/p", Kind: cobalt.KindPhoto}}}
	m := &fakeMessenger{}
	newBot(r, fakeDownloader{}, m).HandleMessage(context.Background(), message("https://x.com/p"))
	if len(m.files) != 1 || m.files[0].kind != telegram.FilePhoto {
		t.Fatalf("files=%v, want one photo", m.files)
	}
}

func TestHandleMessageReportsResolveFailure(t *testing.T) {
	r := &fakeResolver{err: errors.New("cobalt rejected")}
	m := &fakeMessenger{}
	newBot(r, fakeDownloader{}, m).HandleMessage(context.Background(), message("https://x.com/p"))
	if len(m.files) != 0 || len(m.texts) != 1 || !strings.Contains(m.texts[0], "Couldn't") {
		t.Fatalf("texts=%v files=%v, want one failure notice and no files", m.texts, m.files)
	}
}

func TestHandleMessageReportsDownloadFailure(t *testing.T) {
	r := &fakeResolver{items: []cobalt.Media{{URL: "http://x/v", Kind: cobalt.KindVideo}}}
	m := &fakeMessenger{}
	newBot(r, fakeDownloader{err: errors.New("boom")}, m).HandleMessage(context.Background(), message("https://x.com/v"))
	if len(m.files) != 0 || len(m.texts) != 1 {
		t.Fatalf("texts=%v files=%v, want one failure notice and no files", m.texts, m.files)
	}
}
