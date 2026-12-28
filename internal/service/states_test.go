package service

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"task-app/internal/llm"
	"task-app/internal/store"
)

func waitForTask(t *testing.T, svc *TaskService) string {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		board, err := svc.ListBoard(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if len(board.Tasks) == 1 {
			return board.Tasks[0].ID
		}
		if time.Now().After(deadline) {
			t.Fatal("task not created")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestDefaultStateTagsAndDates(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "task-app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	svc := NewTaskService(st, llm.StubParser{}, filepath.Join(dir, "widget-snapshot.json"), dir, filepath.Join(dir, "config.toml"), nil)
	if _, err := svc.Capture(context.Background(), "buy milk"); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	worker := llm.NewWorker(st, llm.StubParser{}, svc.wakeCh, svc.snapshotPath, nil)
	go worker.Run(ctx)
	svc.wake()
	taskID := waitForTask(t, svc)

	board, err := svc.ListBoard(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(board.States) != 3 || board.States[0].Name != "Not started" {
		t.Fatalf("states = %#v", board.States)
	}
	if !board.Tasks[0].StateID.Valid || board.Tasks[0].StateID.String != board.States[0].ID {
		t.Fatalf("state = %#v", board.Tasks[0].StateID)
	}
	if board.Tasks[0].Description != "buy milk" {
		t.Fatalf("description = %q", board.Tasks[0].Description)
	}

	start := "2026-12-26"
	end := "2026-12-28"
	updated, err := svc.UpdateTask(context.Background(), TaskEdit{
		ID:          taskID,
		Title:       "buy oat milk",
		StateID:     board.States[1].ID,
		Description: "buy milk",
		StartsAt:    &start,
		DueAt:       &end,
		Tags:        []string{"errands", "home"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.StateID.String != board.States[1].ID || updated.StartsAt.String != start || updated.DueAt.String != end {
		t.Fatalf("updated = %#v", updated)
	}
	board, err = svc.ListBoard(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got := board.Tags[taskID]; len(got) != 2 || got[0] != "errands" || got[1] != "home" {
		t.Fatalf("tags = %#v", board.Tags)
	}
}

func TestRenameAndReorderStates(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "task-app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	svc := NewTaskService(st, llm.StubParser{}, filepath.Join(dir, "widget-snapshot.json"), dir, filepath.Join(dir, "config.toml"), nil)
	states, err := svc.ListStates(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RenameState(context.Background(), states[0].ID, "Inbox"); err == nil {
		t.Fatal("expected locked rename to fail")
	}
	renamed, err := svc.RenameState(context.Background(), states[1].ID, "Inbox")
	if err != nil {
		t.Fatal(err)
	}
	if renamed.Name != "Inbox" {
		t.Fatalf("name = %q", renamed.Name)
	}
	if err := svc.ReorderStates(context.Background(), []string{states[2].ID, states[0].ID, states[1].ID}); err == nil {
		t.Fatal("expected locked reorder to fail")
	}
	extra, err := svc.CreateState(context.Background(), "Review")
	if err != nil {
		t.Fatal(err)
	}
	states, err = svc.ListStates(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if states[len(states)-2].ID != extra.ID || states[len(states)-1].Name != "Done" {
		t.Fatalf("states = %#v", states)
	}
	if err := svc.ReorderStates(context.Background(), []string{states[0].ID, extra.ID, states[1].ID, states[3].ID}); err != nil {
		t.Fatal(err)
	}
	states, err = svc.ListStates(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if states[0].Name != "Not started" || states[1].Name != "Review" || states[2].Name != "Inbox" || states[3].Name != "Done" {
		t.Fatalf("states = %#v", states)
	}
}

func TestSkipDeleteConfirmPersists(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "task-app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	svc := NewTaskService(st, llm.StubParser{}, filepath.Join(dir, "widget-snapshot.json"), dir, filepath.Join(dir, "config.toml"), nil)
	skip, err := svc.SkipDeleteConfirm(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if skip {
		t.Fatal("expected confirm by default")
	}
	if err := svc.SetSkipDeleteConfirm(context.Background(), true); err != nil {
		t.Fatal(err)
	}
	skip, err = svc.SkipDeleteConfirm(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !skip {
		t.Fatal("expected skip to persist")
	}
}

func TestSetCalendarIDPersists(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "task-app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	svc := NewTaskService(st, llm.StubParser{}, filepath.Join(dir, "widget-snapshot.json"), dir, filepath.Join(dir, "config.toml"), nil)
	setup, err := svc.SetCalendarID(context.Background(), "cal-home")
	if err != nil {
		t.Fatal(err)
	}
	if setup.SelectedID != "cal-home" && setup.Status != "full" {
		t.Fatalf("setup = %#v", setup)
	}
	again, err := svc.CalendarStatus(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if again.SelectedID != "cal-home" && again.Status != "full" {
		t.Fatalf("status = %#v", again)
	}
}
