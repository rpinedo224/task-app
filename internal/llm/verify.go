package llm

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
)

func Verify(raw string, tasks []ParsedTask) error {
	if err := ValidateExtracted(tasks); err != nil {
		return err
	}
	quotes := make([]string, 0)
	collectQuotes(tasks, &quotes)
	for _, quote := range quotes {
		if quote == "" {
			return errors.New("source_quote is empty")
		}
		if !strings.Contains(raw, quote) {
			return fmt.Errorf("source_quote %q is not in the capture", quote)
		}
	}
	for _, clause := range majorClauses(raw, quotes, tasks) {
		if !covered(clause, quotes, tasks) {
			return fmt.Errorf("major clause %q was dropped", clause)
		}
	}
	for _, task := range flatten(tasks) {
		if task.DueAt != nil && *task.DueAt != "" {
			if _, err := time.Parse("2006-01-02", *task.DueAt); err != nil {
				if _, rfcErr := time.Parse(time.RFC3339, *task.DueAt); rfcErr != nil {
					return fmt.Errorf("due_at %q is invalid", *task.DueAt)
				}
			}
		}
	}
	return nil
}

func collectQuotes(tasks []ParsedTask, out *[]string) {
	for _, task := range tasks {
		*out = append(*out, task.SourceQuote)
		collectQuotes(task.Subtasks, out)
	}
}

func flatten(tasks []ParsedTask) []ParsedTask {
	out := make([]ParsedTask, 0, len(tasks))
	for _, task := range tasks {
		out = append(out, task)
		out = append(out, flatten(task.Subtasks)...)
	}
	return out
}

func majorClauses(raw string, quotes []string, tasks []ParsedTask) []string {
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == '\n' || r == '.' || r == ';' || r == '!' || r == '?'
	})
	out := make([]string, 0, len(fields))
	for _, field := range fields {
		field = stripDatePrefix(field)
		if covered(strings.TrimSpace(field), quotes, tasks) {
			continue
		}
		for _, part := range splitActionClause(field) {
			clause := strings.TrimSpace(part)
			if len([]rune(clause)) >= 12 && hasLetter(clause) && !isContextClause(clause) {
				out = append(out, clause)
			}
		}
	}
	return out
}

func splitActionClause(field string) []string {
	lower := strings.ToLower(field)
	seps := []string{" and then ", " then ", " and "}
	for _, sep := range seps {
		if i := strings.Index(lower, sep); i >= 0 {
			left := strings.TrimSpace(field[:i])
			right := strings.TrimSpace(field[i+len(sep):])
			if len([]rune(left)) >= 12 && len([]rune(right)) >= 12 {
				return append(splitActionClause(left), splitActionClause(right)...)
			}
		}
	}
	return []string{field}
}

func covered(clause string, quotes []string, tasks []ParsedTask) bool {
	needle := strings.ToLower(clause)
	for _, quote := range quotes {
		q := strings.ToLower(quote)
		if strings.Contains(q, needle) || strings.Contains(needle, q) {
			return true
		}
	}
	for _, task := range flatten(tasks) {
		if strings.Contains(needle, strings.ToLower(task.Title)) {
			return true
		}
	}
	return false
}

func stripDatePrefix(field string) string {
	colon := strings.Index(field, ":")
	if colon <= 0 {
		return field
	}
	prefix := strings.TrimSpace(field[:colon])
	if dateSpan(prefix) == "" {
		return field
	}
	return strings.TrimSpace(field[colon+1:])
}

func isContextClause(clause string) bool {
	lower := strings.ToLower(clause)
	if strings.Contains(lower, " to ") || strings.Contains(lower, "need ") || strings.Contains(lower, "have to") {
		return false
	}
	return strings.Contains(lower, " is ") || strings.Contains(lower, " was ") || strings.Contains(lower, " are ") || strings.Contains(lower, " were ")
}

func hasLetter(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}
