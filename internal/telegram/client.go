// Package telegram is a minimal Telegram Bot API client (long polling + sends).
package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
)

// FileKind selects which Bot API send method is used for an upload.
type FileKind string

const (
	FileVideo    FileKind = "video"
	FilePhoto    FileKind = "photo"
	FileDocument FileKind = "document"
)

var sendMethods = map[FileKind]string{
	FileVideo: "sendVideo", FilePhoto: "sendPhoto", FileDocument: "sendDocument",
}

// Update is one incoming Bot API update.
type Update struct {
	UpdateID int64    `json:"update_id"`
	Message  *Message `json:"message"`
}

// Message is the subset of a Telegram message this bot needs.
type Message struct {
	Chat struct {
		ID int64 `json:"id"`
	} `json:"chat"`
	Text string `json:"text"`
}

// Client calls the Telegram Bot API.
type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

// NewClient builds a Client; baseURL is normally https://api.telegram.org.
func NewClient(baseURL, token string, httpClient *http.Client) *Client {
	return &Client{baseURL: baseURL, token: token, http: httpClient}
}

type envelope struct {
	OK          bool            `json:"ok"`
	Description string          `json:"description"`
	Result      json.RawMessage `json:"result"`
}

func (c *Client) endpoint(method string) string {
	return fmt.Sprintf("%s/bot%s/%s", c.baseURL, c.token, method)
}

// GetUpdates long-polls for updates with update_id >= offset.
func (c *Client) GetUpdates(ctx context.Context, offset int64, timeoutSec int) ([]Update, error) {
	q := url.Values{"offset": {strconv.FormatInt(offset, 10)}, "timeout": {strconv.Itoa(timeoutSec)}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.endpoint("getUpdates")+"?"+q.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("building getUpdates request: %w", err)
	}
	raw, err := c.call(req, "getUpdates")
	if err != nil {
		return nil, err
	}
	var updates []Update
	if err := json.Unmarshal(raw, &updates); err != nil {
		return nil, fmt.Errorf("decoding getUpdates result %q: %w", raw, err)
	}
	return updates, nil
}

// SendMessage sends a plain text message to chatID.
func (c *Client) SendMessage(ctx context.Context, chatID int64, text string) error {
	form := url.Values{"chat_id": {strconv.FormatInt(chatID, 10)}, "text": {text}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint("sendMessage"), bytes.NewBufferString(form.Encode()))
	if err != nil {
		return fmt.Errorf("building sendMessage request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	_, err = c.call(req, "sendMessage")
	return err
}

// SendFile uploads content to chatID using the method matching kind.
// Example: c.SendFile(ctx, id, telegram.FileVideo, "a.mp4", reader)
func (c *Client) SendFile(ctx context.Context, chatID int64, kind FileKind, filename string, content io.Reader) error {
	method, ok := sendMethods[kind]
	if !ok {
		return fmt.Errorf("unsupported file kind %q, want video|photo|document", kind)
	}
	body, contentType, err := multipartBody(chatID, string(kind), filename, content)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint(method), body)
	if err != nil {
		return fmt.Errorf("building %s request: %w", method, err)
	}
	req.Header.Set("Content-Type", contentType)
	_, err = c.call(req, method)
	return err
}

func multipartBody(chatID int64, field, filename string, content io.Reader) (io.Reader, string, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("chat_id", strconv.FormatInt(chatID, 10))
	part, err := w.CreateFormFile(field, filename)
	if err != nil {
		return nil, "", fmt.Errorf("creating multipart field %q: %w", field, err)
	}
	if _, err := io.Copy(part, content); err != nil {
		return nil, "", fmt.Errorf("copying %q into multipart body: %w", filename, err)
	}
	if err := w.Close(); err != nil {
		return nil, "", fmt.Errorf("closing multipart body: %w", err)
	}
	return &buf, w.FormDataContentType(), nil
}

func (c *Client) call(req *http.Request, method string) (json.RawMessage, error) {
	res, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling Telegram %s: %w", method, err)
	}
	defer res.Body.Close()
	var env envelope
	if err := json.NewDecoder(res.Body).Decode(&env); err != nil {
		return nil, fmt.Errorf("decoding Telegram %s response (HTTP %d): %w", method, res.StatusCode, err)
	}
	if !env.OK {
		return nil, fmt.Errorf("telegram %s failed (HTTP %d): %s", method, res.StatusCode, env.Description)
	}
	return env.Result, nil
}
