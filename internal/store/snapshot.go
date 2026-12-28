package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"task-app/internal/store/sqlcdb"
)

const snapshotLimit = 20

type SnapshotTask struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	DueAt    *string `json:"due_at"`
	Priority string  `json:"priority"`
}

type WidgetSnapshot struct {
	UpdatedAt string         `json:"updated_at"`
	OpenCount int            `json:"open_count"`
	Tasks     []SnapshotTask `json:"tasks"`
}

func WriteWidgetSnapshot(ctx context.Context, q *sqlcdb.Queries, path string) error {
	pending, err := q.ListOpenCaptures(ctx)
	if err != nil {
		return err
	}
	tasks, err := q.ListVisibleTasks(ctx)
	if err != nil {
		return err
	}
	if pending == nil {
		pending = []sqlcdb.Capture{}
	}
	if tasks == nil {
		tasks = []sqlcdb.Task{}
	}
	snap := WidgetSnapshot{
		UpdatedAt: time.Now().UTC().Format(time.RFC3339),
		OpenCount: len(pending) + len(tasks),
		Tasks:     make([]SnapshotTask, 0, snapshotLimit),
	}
	for _, capture := range pending {
		if len(snap.Tasks) >= snapshotLimit {
			break
		}
		title := "Unpacking brain dump..."
		if capture.AiStatus == "failed" {
			title = capture.RawText
		}
		snap.Tasks = append(snap.Tasks, SnapshotTask{
			ID:       capture.ID,
			Title:    title,
			Priority: "normal",
		})
	}
	for _, task := range tasks {
		if len(snap.Tasks) >= snapshotLimit {
			break
		}
		item := SnapshotTask{
			ID:       task.ID,
			Title:    task.Title,
			Priority: task.Priority,
		}
		if task.DueAt.Valid {
			due := task.DueAt.String
			item.DueAt = &due
		}
		snap.Tasks = append(snap.Tasks, item)
	}

	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, "widget-snapshot-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	return os.Chmod(path, 0o600)
}

func NullString(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	s := v.String
	return &s
}
