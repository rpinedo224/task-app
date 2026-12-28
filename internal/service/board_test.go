package service

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"task-app/internal/days"
	"task-app/internal/llm"
	"task-app/internal/store"
)

func openService(t *testing.T) *TaskService {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "task-app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return NewTaskService(st, llm.StubParser{}, filepath.Join(dir, "widget-snapshot.json"), dir, filepath.Join(dir, "config.toml"), nil)
}

func unpack(t *testing.T, svc *TaskService, text string) {
	t.Helper()
	unpackWith(t, svc, llm.StubParser{}, text)
}

func unpackWith(t *testing.T, svc *TaskService, parser llm.Parser, text string) {
	t.Helper()
	if _, err := svc.Capture(context.Background(), text); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	worker := llm.NewWorker(svc.store, parser, svc.wakeCh, svc.snapshotPath, nil)
	go worker.Run(ctx)
	svc.wake()
}

func TestCaptureDatesAndDefaults(t *testing.T) {
	svc := openService(t)
	unpack(t, svc, "call mom Friday")
	deadline := time.Now().Add(2 * time.Second)
	for {
		board, err := svc.ListBoard(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if len(board.Tasks) == 1 {
			today := days.LocalToday(time.Now())
			friday := llm.ResolveTextDays("call mom Friday", time.Now(), true)
			if board.Tasks[0].StartsAt.String != friday.Start || board.Tasks[0].DueAt.String != friday.End {
				t.Fatalf("dates = %#v today=%s", board.Tasks[0], today)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("task not created")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestMoveDoneAndSubtasks(t *testing.T) {
	svc := openService(t)
	unpack(t, svc, "buy milk")
	id := waitForTask(t, svc)
	board, err := svc.ListBoard(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	moved, err := svc.MoveTaskState(context.Background(), id, board.States[2].ID)
	if err != nil {
		t.Fatal(err)
	}
	if !moved.FinishedAt.Valid || moved.FinishedAt.String != days.LocalToday(time.Now()) {
		t.Fatalf("finished = %#v", moved.FinishedAt)
	}
	back, err := svc.MoveTaskState(context.Background(), id, board.States[1].ID)
	if err != nil {
		t.Fatal(err)
	}
	if back.FinishedAt.Valid {
		t.Fatalf("finished = %#v", back.FinishedAt)
	}
}

func TestLockedStatesAndInsert(t *testing.T) {
	svc := openService(t)
	states, err := svc.ListStates(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if states[0].Locked != 1 || states[2].Locked != 1 {
		t.Fatalf("states = %#v", states)
	}
	if err := svc.DeleteState(context.Background(), states[0].ID); err == nil {
		t.Fatal("expected locked delete to fail")
	}
	created, err := svc.CreateState(context.Background(), "Review")
	if err != nil {
		t.Fatal(err)
	}
	states, err = svc.ListStates(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if states[len(states)-2].ID != created.ID || states[len(states)-1].Name != "Done" {
		t.Fatalf("states = %#v", states)
	}
}
