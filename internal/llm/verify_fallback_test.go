package llm

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"task-app/internal/store"
)

type badQuoteParser struct{}

func (badQuoteParser) ParseCapture(context.Context, ParseRequest) (ParseResult, error) {
	return ParseResult{
		Tasks: []ParsedTask{{
			Title:       "invented",
			Category:    "Inbox",
			Priority:    "normal",
			SourceQuote: "not in the capture",
		}},
		RawJSON: `{"tasks":[{"title":"invented","category":"Inbox","priority":"normal","time_phrase":"","source_quote":"not in the capture"}]}`,
	}, nil
}

func TestWorkerFallsBackAfterFailedVerify(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "task-app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	insertCapture(t, st, "01900000-0000-7000-8000-000000000004", "buy milk")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	wake := make(chan struct{}, 1)
	worker := NewWorker(st, badQuoteParser{}, wake, filepath.Join(dir, "widget-snapshot.json"), nil)
	go worker.Run(ctx)
	wake <- struct{}{}

	deadline := time.Now().Add(2 * time.Second)
	for {
		got, err := st.ReadQ.ListVisibleTasks(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		capture, err := st.ReadQ.GetCapture(context.Background(), "01900000-0000-7000-8000-000000000004")
		if err != nil {
			t.Fatal(err)
		}
		if len(got) == 0 && capture.AiStatus == "pending" && capture.AiError.Valid {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("verify retry failed: tasks=%#v capture=%#v", got, capture)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
