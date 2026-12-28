package llm

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"unicode/utf8"
)

const (
	maxExtractedTasks = 50
	maxTitleRunes     = 240
)

func ResponseSchema() map[string]any {
	task := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"title", "category", "priority", "time_phrase", "source_quote"},
		"properties": map[string]any{
			"title":        map[string]any{"type": "string"},
			"category":     map[string]any{"type": "string"},
			"priority":     map[string]any{"type": "string", "enum": []string{"low", "normal", "high"}},
			"time_phrase":  map[string]any{"type": "string"},
			"source_quote": map[string]any{"type": "string"},
			"subtasks": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type":                 "object",
					"additionalProperties": false,
					"required":             []string{"title", "category", "priority", "time_phrase", "source_quote"},
					"properties": map[string]any{
						"title":        map[string]any{"type": "string"},
						"category":     map[string]any{"type": "string"},
						"priority":     map[string]any{"type": "string", "enum": []string{"low", "normal", "high"}},
						"time_phrase":  map[string]any{"type": "string"},
						"source_quote": map[string]any{"type": "string"},
					},
				},
			},
		},
	}
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"tasks"},
		"properties": map[string]any{
			"tasks": map[string]any{
				"type":  "array",
				"items": task,
			},
		},
	}
}

func DecodeModelOutput(raw string) (ModelOutput, error) {
	dec := json.NewDecoder(bytes.NewReader([]byte(raw)))
	dec.DisallowUnknownFields()
	var out ModelOutput
	if err := dec.Decode(&out); err != nil {
		return ModelOutput{}, err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return ModelOutput{}, errors.New("trailing JSON content")
	}
	if out.Tasks == nil {
		out.Tasks = []ParsedTask{}
	}
	return out, nil
}

func encodeOutput(tasks []ParsedTask) (string, error) {
	data, err := json.Marshal(ModelOutput{Tasks: tasks})
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func ValidateExtracted(tasks []ParsedTask) error {
	if tasks == nil {
		return errors.New("extracted tasks are missing")
	}
	if len(tasks) > maxExtractedTasks {
		return errors.New("extracted too many tasks")
	}
	for i := range tasks {
		if err := validateParsed(&tasks[i], true); err != nil {
			return err
		}
	}
	return nil
}

func validateParsed(p *ParsedTask, allowSubtasks bool) error {
	if p == nil {
		return errors.New("empty parser result")
	}
	p.Title = strings.TrimSpace(p.Title)
	p.SourceQuote = strings.TrimSpace(p.SourceQuote)
	p.TimePhrase = strings.TrimSpace(p.TimePhrase)
	if p.Title == "" {
		return errors.New("parsed title is empty")
	}
	if utf8.RuneCountInString(p.Title) > maxTitleRunes {
		return errors.New("parsed title is too long")
	}
	switch p.Priority {
	case "", "low", "normal", "high":
		if p.Priority == "" {
			p.Priority = "normal"
		}
	default:
		return errors.New("parsed priority is invalid")
	}
	if p.Category == "" {
		p.Category = "Inbox"
	}
	if !allowSubtasks && len(p.Subtasks) > 0 {
		return errors.New("nested subtasks are not allowed")
	}
	for i := range p.Subtasks {
		if err := validateParsed(&p.Subtasks[i], false); err != nil {
			return err
		}
	}
	return nil
}
