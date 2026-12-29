package service

import (
	"context"
	"testing"
	"time"

	"task-app/internal/days"
	"task-app/internal/llm"
	"task-app/internal/store"
	"task-app/internal/store/sqlcdb"
)

type treeParser struct{}

func (treeParser) ParseCapture(_ context.Context, req llm.ParseRequest) (llm.ParseResult, error) {
	tasks := []llm.ParsedTask{
		{Title: "Book flights", Category: "Inbox", Priority: "normal", SourceQuote: "Book flights", Subtasks: []llm.ParsedTask{
			{Title: "Compare fares", Category: "Inbox", Priority: "normal", SourceQuote: "compare fares"},
		}},
		{Title: "Reserve hotel", Category: "Inbox", Priority: "normal", SourceQuote: "reserve hotel"},
	}
	return llm.ParseResult{Tasks: tasks, RawJSON: `{"tasks":[]}`}, nil
}

func waitForTitle(t *testing.T, svc *TaskService, title string) sqlcdb.Task {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		board, err := svc.ListBoard(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		for _, task := range board.Tasks {
			if task.Title == title {
				return task
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("task %q not created", title)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestCaptureDateRules(t *testing.T) {
	svc := openService(t)
	now := time.Now()
	cases := []struct {
		text  string
		start string
		end   string
	}{
		{"buy milk", days.LocalToday(now), days.LocalToday(now)},
		{"call mom tomorrow", llm.ResolveTextDays("tomorrow", now, true).Start, llm.ResolveTextDays("tomorrow", now, true).End},
		{"paint Monday through Wednesday", llm.ResolveTextDays("Monday through Wednesday", now, true).Start, llm.ResolveTextDays("Monday through Wednesday", now, true).End},
		{"buy milk today and call mom Friday", days.LocalToday(now), days.LocalToday(now)},
		{"paint Wednesday through Monday", llm.ResolveTextDays("Wednesday through Monday", now, true).Start, llm.ResolveTextDays("Wednesday through Monday", now, true).End},
	}
	for _, item := range cases {
		unpack(t, svc, item.text)
		task := waitForTitle(t, svc, item.text)
		if task.StartsAt.String != item.start || task.DueAt.String != item.end {
			t.Fatalf("%q dates = %s %s, want %s %s", item.text, task.StartsAt.String, task.DueAt.String, item.start, item.end)
		}
		if task.StateID.String == "" {
			t.Fatalf("%q missing state", item.text)
		}
	}
}

func TestParentChildStateAndDates(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(dir + "/task-app.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	svc := NewTaskService(st, treeParser{}, dir+"/widget-snapshot.json", dir, dir+"/config.toml", nil)
	unpackWith(t, svc, treeParser{}, "Book flights. first compare fares. reserve hotel")
	deadline := time.Now().Add(2 * time.Second)
	var parent sqlcdb.Task
	for {
		board, err := svc.ListBoard(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if len(board.Tasks) == 3 {
			for _, task := range board.Tasks {
				if task.Title == "Book flights" {
					parent = task
				}
			}
			if parent.ID != "" {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("subtasks not created")
		}
		time.Sleep(20 * time.Millisecond)
	}

	board, err := svc.ListBoard(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var child sqlcdb.Task
	for _, task := range board.Tasks {
		if task.ParentTaskID.Valid && task.ParentTaskID.String == parent.ID {
			child = task
		}
		if task.StartsAt.String != parent.StartsAt.String || task.DueAt.String != parent.DueAt.String {
			t.Fatalf("child dates drifted: %#v parent %#v", task, parent)
		}
	}
	if child.ID == "" {
		t.Fatal("missing child")
	}

	if _, err := svc.MoveTaskState(context.Background(), parent.ID, board.States[1].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.MoveTaskState(context.Background(), child.ID, board.States[2].ID); err != nil {
		t.Fatal(err)
	}
	child, err = svc.store.ReadQ.GetTask(context.Background(), child.ID)
	if err != nil {
		t.Fatal(err)
	}
	parent, err = svc.store.ReadQ.GetTask(context.Background(), parent.ID)
	if err != nil {
		t.Fatal(err)
	}
	if child.StateID.String != board.States[2].ID || parent.StateID.String != board.States[1].ID {
		t.Fatalf("split failed child=%s parent=%s", child.StateID.String, parent.StateID.String)
	}
	if _, err := svc.MoveTaskState(context.Background(), child.ID, board.States[0].ID); err == nil {
		t.Fatal("expected subtask above parent to fail")
	}

	if _, err := svc.MoveTaskState(context.Background(), parent.ID, board.States[2].ID); err != nil {
		t.Fatal(err)
	}
	board, err = svc.ListBoard(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, task := range board.Tasks {
		if task.ID == parent.ID || (task.ParentTaskID.Valid && task.ParentTaskID.String == parent.ID) {
			if task.StateID.String != board.States[2].ID || !task.FinishedAt.Valid {
				t.Fatalf("parent done did not finish tree: %#v", task)
			}
		}
	}
	if _, err := svc.MoveTaskState(context.Background(), parent.ID, board.States[1].ID); err != nil {
		t.Fatal(err)
	}
	board, err = svc.ListBoard(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	parent, err = svc.store.ReadQ.GetTask(context.Background(), parent.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, task := range board.Tasks {
		if task.ID == parent.ID || (task.ParentTaskID.Valid && task.ParentTaskID.String == parent.ID) {
			if task.StateID.String != board.States[1].ID || task.FinishedAt.Valid {
				t.Fatalf("parent leave done did not restore tree: %#v", task)
			}
		}
	}

	start := "2026-12-28"
	end := "2026-12-30"
	if _, err := svc.UpdateTask(context.Background(), TaskEdit{
		ID: parent.ID, Title: parent.Title, StartsAt: &start, DueAt: &end, Description: parent.Description, StateID: parent.StateID.String,
	}); err != nil {
		t.Fatal(err)
	}
	child, err = svc.store.ReadQ.GetTask(context.Background(), child.ID)
	if err != nil {
		t.Fatal(err)
	}
	if child.StartsAt.String != start || child.DueAt.String != end {
		t.Fatalf("child dates = %#v", child)
	}

	if err := svc.DeleteTask(context.Background(), parent.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.store.ReadQ.GetTask(context.Background(), child.ID); err == nil {
		t.Fatal("expected child to be deleted with parent")
	}
}

func TestEditorRejectsInvertedRange(t *testing.T) {
	svc := openService(t)
	unpack(t, svc, "buy milk")
	task := waitForTitle(t, svc, "buy milk")
	start := "2026-12-28"
	end := "2026-12-26"
	if _, err := svc.UpdateTask(context.Background(), TaskEdit{
		ID: task.ID, Title: task.Title, StartsAt: &start, DueAt: &end, Description: task.Description, StateID: task.StateID.String,
	}); err == nil {
		t.Fatal("expected inverted range to fail")
	}
}

func TestDeleteStateReassignsAndKeepsLocked(t *testing.T) {
	svc := openService(t)
	created, err := svc.CreateState(context.Background(), "Review")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteState(context.Background(), created.ID); err != nil {
		t.Fatal(err)
	}
	states, err := svc.ListStates(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(states) != 3 || states[0].Name != "Not started" || states[2].Name != "Done" {
		t.Fatalf("states = %#v", states)
	}
}
