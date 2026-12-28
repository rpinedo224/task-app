package llm

import (
	"context"
	"strings"

	"task-app/internal/config"
)

type ParsedTask struct {
	Title       string       `json:"title"`
	Category    string       `json:"category"`
	Priority    string       `json:"priority"`
	TimePhrase  string       `json:"time_phrase"`
	SourceQuote string       `json:"source_quote"`
	DueAt       *string      `json:"due_at,omitempty"`
	StartsAt    *string      `json:"starts_at,omitempty"`
	Subtasks    []ParsedTask `json:"subtasks,omitempty"`
}

type ModelOutput struct {
	Tasks []ParsedTask `json:"tasks"`
}

type ParseRequest struct {
	Raw               string
	Granularity       string
	AllowedCategories []string
	RepairError       string
	PreviousJSON      string
}

type ParseResult struct {
	Tasks     []ParsedTask
	RawJSON   string
	ModelJSON string
	Fallback  string
}

type Parser interface {
	ParseCapture(ctx context.Context, req ParseRequest) (ParseResult, error)
}

type StubParser struct{}

func (StubParser) ParseCapture(_ context.Context, req ParseRequest) (ParseResult, error) {
	raw := strings.TrimSpace(req.Raw)
	if raw == "" {
		return ParseResult{Tasks: []ParsedTask{}, RawJSON: `{"tasks":[]}`}, nil
	}
	var tasks []ParsedTask
	if req.Granularity == "coarse" {
		tasks = []ParsedTask{stubTask(raw)}
	} else {
		lines := splitLines(raw)
		if len(lines) <= 1 {
			tasks = []ParsedTask{stubTask(raw)}
		} else {
			tasks = make([]ParsedTask, 0, len(lines))
			for _, line := range lines {
				tasks = append(tasks, stubTask(line))
			}
		}
	}
	rawJSON, err := encodeOutput(tasks)
	if err != nil {
		return ParseResult{}, err
	}
	return ParseResult{Tasks: tasks, RawJSON: rawJSON}, nil
}

func stubTask(text string) ParsedTask {
	return ParsedTask{
		Title:       text,
		Category:    "Inbox",
		Priority:    "normal",
		SourceQuote: text,
	}
}

func splitLines(raw string) []string {
	parts := strings.Split(raw, "\n")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		line := strings.TrimSpace(part)
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

func ValidateLoopbackEndpoint(rawURL string, allowRemote bool) error {
	return config.ValidateLoopbackEndpoint(rawURL, allowRemote)
}
