package telegram

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return NewClient(srv.URL, "TOKEN", srv.Client())
}

func TestGetUpdatesParsesMessages(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/botTOKEN/getUpdates" || r.URL.Query().Get("offset") != "7" {
			t.Errorf("unexpected request %s", r.URL.String())
		}
		_, _ = w.Write([]byte(`{"ok":true,"result":[{"update_id":7,"message":{"chat":{"id":42},"text":"hi"}}]}`))
	})
	got, err := c.GetUpdates(context.Background(), 7, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0].UpdateID != 7 || got[0].Message.Chat.ID != 42 || got[0].Message.Text != "hi" {
		t.Fatalf("got %+v", got)
	}
}

func TestGetUpdatesSurfacesAPIError(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"ok":false,"description":"Unauthorized"}`))
	})
	_, err := c.GetUpdates(context.Background(), 0, 0)
	if err == nil || !strings.Contains(err.Error(), "Unauthorized") {
		t.Fatalf("got %v, want error containing Unauthorized", err)
	}
}

func TestSendMessagePostsChatAndText(t *testing.T) {
	var chat, text string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		chat, text = r.Form.Get("chat_id"), r.Form.Get("text")
		_, _ = w.Write([]byte(`{"ok":true,"result":{}}`))
	})
	if err := c.SendMessage(context.Background(), 42, "hello"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if chat != "42" || text != "hello" {
		t.Fatalf("chat=%q text=%q", chat, text)
	}
}

func TestSendFileUploadsMultipartToMethodForKind(t *testing.T) {
	var path, filename string
	var content []byte
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		f, hdr, err := r.FormFile("video")
		if err != nil {
			t.Errorf("missing video part: %v", err)
			return
		}
		filename = hdr.Filename
		content, _ = io.ReadAll(f)
		_, _ = w.Write([]byte(`{"ok":true,"result":{}}`))
	})
	err := c.SendFile(context.Background(), 42, FileVideo, "a.mp4", strings.NewReader("bytes"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if path != "/botTOKEN/sendVideo" || filename != "a.mp4" || string(content) != "bytes" {
		t.Fatalf("path=%q filename=%q content=%q", path, filename, content)
	}
}
