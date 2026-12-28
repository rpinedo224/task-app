package llm

import (
	"context"
	"encoding/json"
	"math/rand"
	"os"
	"path/filepath"
	"time"

	"database/sql"

	"task-app/internal/store"
	"task-app/internal/store/sqlcdb"
)

type chatRow struct {
	Messages []chatMessage `json:"messages"`
}

func ExportTraining(ctx context.Context, st *store.Store, dir string, now time.Time) (int, int, error) {
	edited, err := st.ReadQ.ListEditedTrainingCaptures(ctx)
	if err != nil {
		return 0, 0, err
	}
	cutoff := now.UTC().Add(-48 * time.Hour).Format(time.RFC3339)
	accepted, err := st.ReadQ.ListAcceptedTrainingCaptures(ctx, cutoff)
	if err != nil {
		return 0, 0, err
	}
	limit := len(edited)
	if limit == 0 {
		limit = len(accepted)
	}
	if len(accepted) > limit*2 {
		accepted = sampleCaptures(accepted, limit*2)
	}
	rows := make([]chatRow, 0, len(edited)+len(accepted))
	ids := make([]string, 0, len(edited)+len(accepted))
	for _, capture := range append(edited, accepted...) {
		row, err := trainingRow(ctx, st, capture)
		if err != nil {
			return 0, 0, err
		}
		rows = append(rows, row)
		ids = append(ids, capture.ID)
	}
	rand.Shuffle(len(rows), func(i, j int) {
		rows[i], rows[j] = rows[j], rows[i]
		ids[i], ids[j] = ids[j], ids[i]
	})
	split := len(rows) * 85 / 100
	if split == 0 && len(rows) > 1 {
		split = 1
	}
	if err := writeJSONL(filepath.Join(dir, "train.jsonl"), rows[:split]); err != nil {
		return 0, 0, err
	}
	if err := writeJSONL(filepath.Join(dir, "valid.jsonl"), rows[split:]); err != nil {
		return 0, 0, err
	}
	stamp := now.UTC().Format(time.RFC3339)
	for _, id := range ids {
		if err := st.WriteQ.MarkCaptureExported(ctx, sqlcdb.MarkCaptureExportedParams{UpdatedAt: stamp, ID: id}); err != nil {
			return 0, 0, err
		}
	}
	return split, len(rows) - split, nil
}

func trainingRow(ctx context.Context, st *store.Store, capture sqlcdb.Capture) (chatRow, error) {
	tasks, err := st.ReadQ.ListTasksByCapture(ctx, sql.NullString{String: capture.ID, Valid: true})
	if err != nil {
		return chatRow{}, err
	}
	output, err := reconstructOutput(tasks)
	if err != nil {
		return chatRow{}, err
	}
	return chatRow{Messages: []chatMessage{
		{Role: "system", Content: SystemPrompt},
		{Role: "user", Content: UserPrompt(capture.RawText, capture.Granularity, []string{"Inbox"})},
		{Role: "assistant", Content: output},
	}}, nil
}

func reconstructOutput(tasks []sqlcdb.Task) (string, error) {
	byParent := map[string][]sqlcdb.Task{}
	roots := make([]sqlcdb.Task, 0)
	for _, task := range tasks {
		if task.ParentTaskID.Valid {
			byParent[task.ParentTaskID.String] = append(byParent[task.ParentTaskID.String], task)
			continue
		}
		roots = append(roots, task)
	}
	out := make([]ParsedTask, 0, len(roots))
	for _, task := range roots {
		item := taskToParsed(task)
		for _, child := range byParent[task.ID] {
			item.Subtasks = append(item.Subtasks, taskToParsed(child))
		}
		out = append(out, item)
	}
	return encodeOutput(out)
}

func taskToParsed(task sqlcdb.Task) ParsedTask {
	quote := task.SourceQuote
	if quote == "" {
		quote = task.Title
	}
	return ParsedTask{
		Title:       task.Title,
		Category:    task.Category,
		Priority:    task.Priority,
		TimePhrase:  task.TimePhrase,
		SourceQuote: quote,
	}
}

func sampleCaptures(in []sqlcdb.Capture, n int) []sqlcdb.Capture {
	if n >= len(in) {
		return in
	}
	out := append([]sqlcdb.Capture(nil), in...)
	rand.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out[:n]
}

func writeJSONL(path string, rows []chatRow) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	for _, row := range rows {
		if err := enc.Encode(row); err != nil {
			return err
		}
	}
	return os.Chmod(path, 0o600)
}
