package llm

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"task-app/internal/store"
	"task-app/internal/store/sqlcdb"
)

type failParser struct{}

func (failParser) ParseCapture(context.Context, ParseRequest) (ParseResult, error) {
	return ParseResult{}, errors.New("parser down")
}

type multiParser struct{}

func (multiParser) ParseCapture(context.Context, ParseRequest) (ParseResult, error) {
	tasks := []ParsedTask{
		{Title: "Book flights", Category: "Inbox", Priority: "high", SourceQuote: "Book flights", Subtasks: []ParsedTask{
			{Title: "Compare fares", Category: "Inbox", Priority: "normal", SourceQuote: "compare fares"},
		}},
		{Title: "Reserve hotel", Category: "Inbox", Priority: "normal", SourceQuote: "reserve hotel"},
	}
	raw, err := encodeOutput(tasks)
	return ParseResult{Tasks: tasks, RawJSON: raw}, err
}

func insertCapture(t *testing.T, st *store.Store, id, raw string) sqlcdb.Capture {
	t.Helper()
	now := time.Now().UTC().Format(time.RFC3339)
	capture, err := st.WriteQ.InsertCapture(context.Background(), sqlcdb.InsertCaptureParams{
		ID:          id,
		RawText:     raw,
		Granularity: "normal",
		NextRunAt:   now,
		CreatedAt:   now,
		UpdatedAt:   now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return capture
}

func TestWorkerUnpacksCaptureIntoTasks(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "task-app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	snap := filepath.Join(dir, "widget-snapshot.json")
	insertCapture(t, st, "01900000-0000-7000-8000-000000000001", "call mom")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	wake := make(chan struct{}, 1)
	worker := NewWorker(st, StubParser{}, wake, snap, nil)
	go worker.Run(ctx)
	wake <- struct{}{}

	deadline := time.Now().Add(2 * time.Second)
	for {
		got, err := st.ReadQ.ListVisibleTasks(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		pending, err := st.ReadQ.ListOpenCaptures(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if len(got) == 1 && got[0].Title == "call mom" && got[0].CaptureID.String == "01900000-0000-7000-8000-000000000001" && len(pending) == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("capture not unpacked: tasks=%#v pending=%#v", got, pending)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestWorkerInsertsSubtasksAtomically(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "task-app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	snap := filepath.Join(dir, "widget-snapshot.json")
	insertCapture(t, st, "01900000-0000-7000-8000-000000000003", "Book flights. first compare fares. reserve hotel")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	wake := make(chan struct{}, 1)
	worker := NewWorker(st, multiParser{}, wake, snap, nil)
	go worker.Run(ctx)
	wake <- struct{}{}

	deadline := time.Now().Add(2 * time.Second)
	for {
		got, err := st.ReadQ.ListVisibleTasks(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if len(got) == 3 {
			var parent, child bool
			for _, task := range got {
				if task.Title == "Book flights" && !task.ParentTaskID.Valid {
					parent = true
				}
				if task.Title == "Compare fares" && task.ParentTaskID.Valid {
					child = true
				}
			}
			if parent && child {
				return
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("subtasks not inserted: %#v", got)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestWorkerRetriesOnParserFailure(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "task-app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	snap := filepath.Join(dir, "widget-snapshot.json")
	insertCapture(t, st, "01900000-0000-7000-8000-000000000002", "retry me")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	wake := make(chan struct{}, 1)
	worker := NewWorker(st, failParser{}, wake, snap, nil)
	go worker.Run(ctx)
	wake <- struct{}{}

	deadline := time.Now().Add(2 * time.Second)
	for {
		got, err := st.ReadQ.ListVisibleTasks(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		pending, err := st.ReadQ.ListOpenCaptures(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		capture, err := st.ReadQ.GetCapture(context.Background(), "01900000-0000-7000-8000-000000000002")
		if err != nil {
			t.Fatal(err)
		}
		if len(got) == 0 && len(pending) == 1 && capture.AiStatus == "pending" && capture.AiError.Valid && capture.AiError.String != "" {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("capture not retried: tasks=%#v pending=%#v capture=%#v", got, pending, capture)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
