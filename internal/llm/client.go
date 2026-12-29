package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	ProbeTimeout = 300 * time.Millisecond
	ChatTimeout  = 18 * time.Second
	ReadyTTL     = 30 * time.Second
)

type Client struct {
	Endpoint string
	Model    string
	APIKey   string
	HTTP     *http.Client
}

type chatRequest struct {
	Model              string          `json:"model"`
	Messages           []chatMessage   `json:"messages"`
	Temperature        float64         `json:"temperature"`
	Seed               int             `json:"seed"`
	TopK               int             `json:"top_k"`
	ResponseFormat     responseFormat  `json:"response_format"`
	ChatTemplateKwargs map[string]bool `json:"chat_template_kwargs"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type responseFormat struct {
	Type       string     `json:"type"`
	JSONSchema jsonSchema `json:"json_schema"`
}

type jsonSchema struct {
	Name   string         `json:"name"`
	Strict bool           `json:"strict"`
	Schema map[string]any `json:"schema"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
}

func localHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func NewClient(endpoint, model string) *Client {
	return &Client{
		Endpoint: strings.TrimRight(endpoint, "/"),
		Model:    model,
		HTTP:     localHTTPClient(ChatTimeout),
	}
}

func (c *Client) ParseCapture(ctx context.Context, req ParseRequest) (ParseResult, error) {
	user := UserPrompt(req.Raw, req.Granularity, req.AllowedCategories)
	if req.RepairError != "" {
		user = RepairPrompt(req.Raw, req.Granularity, req.PreviousJSON, req.RepairError, req.AllowedCategories)
	}
	messages := []chatMessage{{Role: "system", Content: SystemPrompt}}
	for _, example := range FewShotMessages() {
		messages = append(messages, chatMessage{Role: example.Role, Content: example.Content})
	}
	messages = append(messages, chatMessage{Role: "user", Content: user})
	payload := chatRequest{
		Model:       c.Model,
		Messages:    messages,
		Temperature: 0,
		Seed:        42,
		TopK:        1,
		ResponseFormat: responseFormat{
			Type: "json_schema",
			JSONSchema: jsonSchema{
				Name:   "capture_tasks",
				Strict: true,
				Schema: ResponseSchema(),
			},
		},
		ChatTemplateKwargs: map[string]bool{"enable_thinking": false},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return ParseResult{}, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Endpoint+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return ParseResult{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if c.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.APIKey)
	}
	resp, err := c.HTTP.Do(httpReq)
	if err != nil {
		return ParseResult{}, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return ParseResult{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ParseResult{}, fmt.Errorf("llm status %d", resp.StatusCode)
	}
	var decoded chatResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		return ParseResult{}, err
	}
	if len(decoded.Choices) == 0 {
		return ParseResult{}, fmt.Errorf("llm returned no choices")
	}
	raw := strings.TrimSpace(decoded.Choices[0].Message.Content)
	out, err := DecodeModelOutput(raw)
	if err != nil {
		return ParseResult{RawJSON: raw}, err
	}
	canonical, err := encodeOutput(out.Tasks)
	if err != nil {
		return ParseResult{}, err
	}
	return ParseResult{Tasks: out.Tasks, RawJSON: canonical}, nil
}

func IsUnavailable(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		return true
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return true
	}
	msg := err.Error()
	return strings.Contains(msg, "llm status 503") || strings.Contains(msg, "connection refused")
}
