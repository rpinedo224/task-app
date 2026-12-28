package service

import (
	"context"
	"path/filepath"
	"testing"

	"task-app/internal/llm"
	"task-app/internal/store"
)

func TestListBoardReturnsPendingCapture(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "task-app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	svc := NewTaskService(st, llm.StubParser{}, filepath.Join(dir, "widget-snapshot.json"), dir, filepath.Join(dir, "config.toml"), nil)
	empty, err := svc.ListBoard(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if empty.Pending == nil || empty.Tasks == nil || len(empty.Pending) != 0 || len(empty.Tasks) != 0 {
		t.Fatalf("empty = %#v", empty)
	}

	if _, err := svc.Capture(context.Background(), "ship tests"); err != nil {
		t.Fatal(err)
	}
	board, err := svc.ListBoard(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(board.Pending) != 1 || board.Pending[0].RawText != "ship tests" {
		t.Fatalf("board = %#v", board)
	}
}
