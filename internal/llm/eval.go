package llm

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
)

type EvalReport struct {
	Total            int     `json:"total"`
	VerifierPasses   int     `json:"verifier_passes"`
	VerifierPassRate float64 `json:"verifier_pass_rate"`
	CountMatches     int     `json:"count_matches"`
	CountMatchRate   float64 `json:"count_match_rate"`
}

func EvalFile(ctx context.Context, parser Parser, path string) (EvalReport, error) {
	f, err := os.Open(path)
	if err != nil {
		return EvalReport{}, err
	}
	defer f.Close()
	engine := NewEngine(parser)
	var report EvalReport
	scan := bufio.NewScanner(f)
	scan.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for scan.Scan() {
		line := scan.Bytes()
		if len(line) == 0 {
			continue
		}
		var row chatRow
		if err := json.Unmarshal(line, &row); err != nil {
			return EvalReport{}, err
		}
		raw, expected := evalParts(row)
		report.Total++
		got, err := engine.ParseCapture(ctx, ParseRequest{Raw: raw, Granularity: "normal", AllowedCategories: []string{"Inbox"}})
		if err != nil {
			continue
		}
		report.VerifierPasses++
		want, err := DecodeModelOutput(expected)
		if err != nil {
			continue
		}
		if len(got.Tasks) == len(want.Tasks) && categoriesMatch(got.Tasks, want.Tasks) {
			report.CountMatches++
		}
	}
	if err := scan.Err(); err != nil {
		return EvalReport{}, err
	}
	if report.Total > 0 {
		report.VerifierPassRate = float64(report.VerifierPasses) / float64(report.Total)
		report.CountMatchRate = float64(report.CountMatches) / float64(report.Total)
	}
	return report, nil
}

func evalParts(row chatRow) (string, string) {
	var raw, expected string
	for _, msg := range row.Messages {
		switch msg.Role {
		case "user":
			raw = msg.Content
			if i := indexText(raw); i >= 0 {
				raw = raw[i:]
			}
		case "assistant":
			expected = msg.Content
		}
	}
	return raw, expected
}

func indexText(user string) int {
	const marker = "text:\n"
	for i := 0; i+len(marker) <= len(user); i++ {
		if user[i:i+len(marker)] == marker {
			return i + len(marker)
		}
	}
	return -1
}

func categoriesMatch(got, want []ParsedTask) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i].Category != want[i].Category {
			return false
		}
	}
	return true
}
