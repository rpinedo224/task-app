package service

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"task-app/internal/llm"
	"task-app/internal/store"
)

func TestUpdateTaskMarksCaptureEdited(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "task-app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	svc := NewTaskService(st, llm.StubParser{}, filepath.Join(dir, "widget-snapshot.json"), dir, filepath.Join(dir, "config.toml"), nil)
	capture, err := svc.Capture(context.Background(), "buy milk")
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	worker := llm.NewWorker(st, llm.StubParser{}, svc.wakeCh, svc.snapshotPath, nil)
	go worker.Run(ctx)
	svc.wake()

	deadline := time.Now().Add(2 * time.Second)
	var taskID string
	for {
		board, err := svc.ListBoard(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if len(board.Tasks) == 1 {
			taskID = board.Tasks[0].ID
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("task not created")
		}
		time.Sleep(20 * time.Millisecond)
	}

	updated, err := svc.UpdateTask(context.Background(), TaskEdit{ID: taskID, Title: "buy oat milk"})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Title != "buy oat milk" {
		t.Fatalf("title = %q", updated.Title)
	}
	got, err := st.ReadQ.GetCapture(context.Background(), capture.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.UserEdited != 1 {
		t.Fatalf("user_edited = %d", got.UserEdited)
	}
}

func TestUpdateTaskSetsAndClearsClockTimes(t *testing.T) {
	svc := openService(t)
	unpack(t, svc, "call dentist")
	task := waitForTitle(t, svc, "call dentist")
	day := time.Now().Format("2006-01-02")
	start := day + "T15:00:00"
	end := day + "T16:00:00"
	updated, err := svc.UpdateTask(context.Background(), TaskEdit{
		ID: task.ID, Title: task.Title, StartsAt: &start, DueAt: &end, Description: task.Description, StateID: task.StateID.String,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(updated.StartsAt.String, "T15:00:00") {
		t.Fatalf("starts_at = %q, want 15:00", updated.StartsAt.String)
	}
	if !strings.Contains(updated.DueAt.String, "T16:00:00") {
		t.Fatalf("due_at = %q, want 16:00", updated.DueAt.String)
	}

	cleared, err := svc.UpdateTask(context.Background(), TaskEdit{
		ID: task.ID, Title: task.Title, StartsAt: &day, DueAt: &day, Description: task.Description, StateID: task.StateID.String,
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(cleared.StartsAt.String, "T") || strings.Contains(cleared.DueAt.String, "T") {
		t.Fatalf("cleared stamps = %q %q", cleared.StartsAt.String, cleared.DueAt.String)
	}
}
