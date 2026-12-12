package bot

import (
	"context"
	"fmt"
	"io"
	"net/http"
)

// HTTPDownloader fetches media bytes over HTTP.
type HTTPDownloader struct {
	client *http.Client
}

// NewHTTPDownloader builds a Downloader backed by client.
func NewHTTPDownloader(client *http.Client) *HTTPDownloader {
	return &HTTPDownloader{client: client}
}

// Download opens mediaURL; the caller must close the returned body.
func (d *HTTPDownloader) Download(ctx context.Context, mediaURL string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, mediaURL, nil)
	if err != nil {
		return nil, fmt.Errorf("building download request for %q: %w", mediaURL, err)
	}
	res, err := d.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("downloading %q: %w", mediaURL, err)
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, fmt.Errorf("downloading %q returned HTTP %d, want 200", mediaURL, res.StatusCode)
	}
	return res.Body, nil
}
