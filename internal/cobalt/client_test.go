package cobalt

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newServer(t *testing.T, status int, body string, inspect func(*http.Request)) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if inspect != nil {
			inspect(r)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return NewClient(srv.URL, "", srv.Client())
}

func TestResolveTunnelReturnsSingleMedia(t *testing.T) {
	c := newServer(t, 200, `{"status":"tunnel","url":"http://x/f.mp4","filename":"f.mp4"}`, nil)
	got, err := c.Resolve(context.Background(), "https://youtu.be/abc")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0].URL != "http://x/f.mp4" || got[0].Filename != "f.mp4" {
		t.Fatalf("got %+v, want one item f.mp4", got)
	}
}

func TestResolvePickerReturnsAllItems(t *testing.T) {
	body := `{"status":"picker","picker":[{"type":"photo","url":"http://x/1.jpg"},{"type":"video","url":"http://x/2.mp4"}]}`
	c := newServer(t, 200, body, nil)
	got, err := c.Resolve(context.Background(), "https://example.com/p")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 2 || got[0].Kind != KindPhoto || got[1].Kind != KindVideo {
		t.Fatalf("got %+v, want photo then video", got)
	}
}

func TestResolveErrorStatusIncludesCode(t *testing.T) {
	c := newServer(t, 200, `{"status":"error","error":{"code":"error.api.link.unsupported"}}`, nil)
	_, err := c.Resolve(context.Background(), "https://nope")
	if err == nil || !strings.Contains(err.Error(), "error.api.link.unsupported") {
		t.Fatalf("got %v, want error containing the cobalt code", err)
	}
}

func TestResolveHTTPFailureIncludesStatus(t *testing.T) {
	c := newServer(t, 500, `boom`, nil)
	_, err := c.Resolve(context.Background(), "https://x")
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Fatalf("got %v, want error mentioning HTTP 500", err)
	}
}

func TestResolveSendsURLAndAPIKey(t *testing.T) {
	var gotAuth, gotURL string
	c := newServer(t, 200, `{"status":"redirect","url":"http://x/a"}`, func(r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		var in map[string]any
		_ = json.NewDecoder(r.Body).Decode(&in)
		gotURL, _ = in["url"].(string)
	})
	c.apiKey = "secret"
	if _, err := c.Resolve(context.Background(), "https://src"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotAuth != "Api-Key secret" || gotURL != "https://src" {
		t.Fatalf("auth=%q url=%q, want Api-Key secret / https://src", gotAuth, gotURL)
	}
}
