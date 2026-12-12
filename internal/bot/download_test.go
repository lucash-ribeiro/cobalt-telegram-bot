package bot

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPDownloaderReturnsBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("payload"))
	}))
	defer srv.Close()
	body, err := NewHTTPDownloader(srv.Client()).Download(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer body.Close()
	got, _ := io.ReadAll(body)
	if string(got) != "payload" {
		t.Fatalf("got %q, want payload", got)
	}
}

func TestHTTPDownloaderRejectsNon200(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()
	if _, err := NewHTTPDownloader(srv.Client()).Download(context.Background(), srv.URL); err == nil {
		t.Fatal("got nil error, want failure for HTTP 404")
	}
}
