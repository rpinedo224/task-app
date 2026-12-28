package service

import (
	"context"
	"path/filepath"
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
