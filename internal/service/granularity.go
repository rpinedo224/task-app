package service

import "strings"

func splitGranularity(raw string) (string, string) {
	text := strings.TrimSpace(raw)
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return "", "normal"
	}
	switch fields[0] {
	case "/coarse", "/normal", "/micro":
		rest := strings.TrimSpace(strings.TrimPrefix(text, fields[0]))
		return rest, strings.TrimPrefix(fields[0], "/")
	default:
		return text, "normal"
	}
}
