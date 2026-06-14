package linq

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client talks to the Linq Partner API. Safe for concurrent use.
type Client struct {
	cfg  Config
	http *http.Client
	base string
}

// New constructs a Client. APIKey is required.
func New(cfg Config) (*Client, error) {
	if strings.TrimSpace(cfg.APIKey) == "" {
		return nil, &Error{Code: ErrConfig, Message: "APIKey is required"}
	}
	base := strings.TrimRight(cfg.BaseURL, "/")
	if base == "" {
		base = DefaultBaseURL
	}
	to := cfg.Timeout
	if to <= 0 {
		to = 20 * time.Second
	}
	return &Client{cfg: cfg, http: &http.Client{Timeout: to}, base: base}, nil
}

// DefaultFrom returns the configured sender number (trimmed), or "".
func (c *Client) DefaultFrom() string { return strings.TrimSpace(c.cfg.From) }

// DefaultTo returns the configured locked recipient (trimmed), or "".
func (c *Client) DefaultTo() string { return strings.TrimSpace(c.cfg.To) }

func textParts(text string) []Part { return []Part{{Type: "text", Value: text}} }

// SendMessage creates a chat and sends the first text message. from defaults to
// Config.From when empty. Returns the new chat id + message id.
func (c *Client) SendMessage(ctx context.Context, from, to, text string, preferredService string) (*SendResult, error) {
	from = strings.TrimSpace(firstNonEmpty(from, c.cfg.From))
	to = strings.TrimSpace(to)
	if from == "" {
		return nil, &Error{Code: ErrInvalidInput, Message: "no sender: set Config.From or pass from"}
	}
	if to == "" {
		return nil, &Error{Code: ErrInvalidInput, Message: "no recipient"}
	}
	if strings.TrimSpace(text) == "" {
		return nil, &Error{Code: ErrInvalidInput, Message: "empty message text"}
	}
	body := createChatRequest{
		From: from, To: []string{to},
		Message: messageContent{Parts: textParts(text), PreferredService: preferredService},
	}
	var resp chatResponse
	if err := c.do(ctx, http.MethodPost, "/chats", body, &resp); err != nil {
		return nil, err
	}
	return resp.result(), nil
}

// SendToChat posts a follow-up text message to an existing chat.
func (c *Client) SendToChat(ctx context.Context, chatID, text string, preferredService string) (*SendResult, error) {
	if strings.TrimSpace(chatID) == "" {
		return nil, &Error{Code: ErrInvalidInput, Message: "chat id is required"}
	}
	if strings.TrimSpace(text) == "" {
		return nil, &Error{Code: ErrInvalidInput, Message: "empty message text"}
	}
	body := sendMessageRequest{Message: messageContent{Parts: textParts(text), PreferredService: preferredService}}
	var resp chatResponse
	if err := c.do(ctx, http.MethodPost, "/chats/"+chatID+"/messages", body, &resp); err != nil {
		return nil, err
	}
	out := resp.result()
	if out.ChatID == "" {
		out.ChatID = chatID
	}
	return out, nil
}

// GetMessages reads a page of a chat's messages (most recent first). limit and
// cursor are optional (0 / "" use the server defaults).
func (c *Client) GetMessages(ctx context.Context, chatID string, limit int, cursor string) (*Messages, error) {
	if strings.TrimSpace(chatID) == "" {
		return nil, &Error{Code: ErrInvalidInput, Message: "chat id is required"}
	}
	path := "/chats/" + chatID + "/messages"
	q := make([]string, 0, 2)
	if limit > 0 {
		q = append(q, fmt.Sprintf("limit=%d", limit))
	}
	if strings.TrimSpace(cursor) != "" {
		q = append(q, "cursor="+cursor)
	}
	if len(q) > 0 {
		path += "?" + strings.Join(q, "&")
	}
	var out Messages
	if err := c.do(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (r chatResponse) result() *SendResult {
	out := &SendResult{ChatID: firstNonEmpty(r.ChatID, r.ID)}
	if r.Message != nil {
		out.MessageID, out.Service = r.Message.ID, r.Message.Service
	} else if r.LastMessage != nil {
		out.MessageID, out.Service = r.LastMessage.ID, r.LastMessage.Service
	}
	return out
}

func (c *Client) do(ctx context.Context, method, path string, body, out any) error {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return &Error{Code: ErrTransport, Message: "encode request: " + err.Error()}
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, rdr)
	if err != nil {
		return &Error{Code: ErrTransport, Message: err.Error()}
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return &Error{Code: ErrTransport, Message: err.Error()}
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return httpError(resp.StatusCode, data)
	}
	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return &Error{Code: ErrTransport, Message: "decode response: " + err.Error()}
		}
	}
	return nil
}

func httpError(status int, body []byte) *Error {
	msg := strings.TrimSpace(string(body))
	if len(msg) > 300 {
		msg = msg[:300]
	}
	code := ErrUpstream
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden:
		code = ErrUnauthorized
	case http.StatusTooManyRequests:
		code = ErrRateLimited
	}
	return &Error{Code: code, Message: fmt.Sprintf("HTTP %d: %s", status, msg)}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
