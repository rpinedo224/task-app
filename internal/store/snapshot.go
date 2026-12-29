package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"task-app/internal/days"
	"task-app/internal/platform"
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
	Today     string         `json:"today"`
	OpenCount int            `json:"open_count"`
	Tasks     []SnapshotTask `json:"tasks"`
}

func WriteWidgetSnapshot(ctx context.Context, q *sqlcdb.Queries, path string) error {
	tasks, err := q.ListVisibleTasks(ctx)
	if err != nil {
		return err
	}
	first, err := q.GetFirstState(ctx)
	if err != nil {
		return err
	}
	now := time.Now()
	today := days.LocalToday(now)
	snap := WidgetSnapshot{
		UpdatedAt: now.UTC().Format(time.RFC3339),
		Today:     today,
		Tasks:     make([]SnapshotTask, 0, snapshotLimit),
	}
	for _, task := range tasks {
		if !notStartedToday(task, first.ID, today, now) {
			continue
		}
		snap.OpenCount++
		if len(snap.Tasks) >= snapshotLimit {
			continue
		}
		item := SnapshotTask{
			ID:       task.ID,
			Title:    task.Title,
			Priority: task.Priority,
		}
		if task.DueAt.Valid {
			due := days.LocalDay(task.DueAt.String, now)
			item.DueAt = &due
		}
		snap.Tasks = append(snap.Tasks, item)
	}

	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}
	if err := writeSnapshotFile(path, data); err != nil {
		return err
	}
	if strings.Contains(path, string(filepath.Separator)+"Application Support"+string(filepath.Separator)+"task-app"+string(filepath.Separator)) {
		for _, group := range platform.WidgetGroupSnapshotPaths() {
			if group == "" || group == path {
				continue
			}
			if err := writeSnapshotFile(group, data); err != nil {
				slog.Error("write widget group snapshot", "path", group, "err", err)
			}
		}
	}
	platform.ReloadTodayWidget()
	return nil
}

func notStartedToday(task sqlcdb.Task, firstState, today string, now time.Time) bool {
	state := firstState
	if task.StateID.Valid && task.StateID.String != "" {
		state = task.StateID.String
	}
	if state != firstState {
		return false
	}
	start := today
	if task.StartsAt.Valid {
		if day := days.LocalDay(task.StartsAt.String, now); day != "" {
			start = day
		}
	}
	end := start
	if task.DueAt.Valid {
		if day := days.LocalDay(task.DueAt.String, now); day != "" {
			end = day
		}
	}
	return days.VisibleOnDay(start, end, "", today, today, false)
}

func writeSnapshotFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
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
