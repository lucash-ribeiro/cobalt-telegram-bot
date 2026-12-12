// Package cobalt is a thin client for a self-hosted cobalt API instance.
package cobalt

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Kind is the media type of a resolved item.
type Kind string

const (
	KindVideo Kind = "video"
	KindPhoto Kind = "photo"
	KindGIF   Kind = "gif"
)

// Media is one downloadable item returned by cobalt.
type Media struct {
	URL      string
	Filename string
	Kind     Kind
}

// Client talks to the cobalt HTTP API.
type Client struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

// NewClient builds a Client. apiKey may be empty for unauthenticated instances.
func NewClient(baseURL, apiKey string, httpClient *http.Client) *Client {
	return &Client{baseURL: baseURL, apiKey: apiKey, http: httpClient}
}

type apiResponse struct {
	Status   string `json:"status"`
	URL      string `json:"url"`
	Filename string `json:"filename"`
	Picker   []struct {
		Type string `json:"type"`
		URL  string `json:"url"`
	} `json:"picker"`
	Error struct {
		Code string `json:"code"`
	} `json:"error"`
}

// Resolve asks cobalt for the downloadable media behind sourceURL.
// Example: items, err := c.Resolve(ctx, "https://youtu.be/abc")
func (c *Client) Resolve(ctx context.Context, sourceURL string) ([]Media, error) {
	resp, err := c.post(ctx, sourceURL)
	if err != nil {
		return nil, err
	}
	return toMedia(resp, sourceURL)
}

func (c *Client) post(ctx context.Context, sourceURL string) (*apiResponse, error) {
	payload, _ := json.Marshal(map[string]string{"url": sourceURL})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("building cobalt request for %q: %w", c.baseURL, err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Api-Key "+c.apiKey)
	}
	return c.do(req)
}

func (c *Client) do(req *http.Request) (*apiResponse, error) {
	res, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling cobalt at %q: %w", c.baseURL, err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode >= 500 {
		return nil, fmt.Errorf("cobalt returned HTTP %d, body %q", res.StatusCode, body)
	}
	var out apiResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("decoding cobalt response (HTTP %d) %q: %w", res.StatusCode, body, err)
	}
	return &out, nil
}

func toMedia(r *apiResponse, sourceURL string) ([]Media, error) {
	switch r.Status {
	case "tunnel", "redirect":
		return []Media{{URL: r.URL, Filename: r.Filename, Kind: KindVideo}}, nil
	case "picker":
		return pickerMedia(r), nil
	case "error":
		return nil, fmt.Errorf("cobalt rejected %q with code %q", sourceURL, r.Error.Code)
	}
	return nil, fmt.Errorf("cobalt returned unknown status %q for %q, want tunnel|redirect|picker|error", r.Status, sourceURL)
}

func pickerMedia(r *apiResponse) []Media {
	items := make([]Media, 0, len(r.Picker))
	for _, p := range r.Picker {
		items = append(items, Media{URL: p.URL, Kind: Kind(p.Type)})
	}
	return items
}
