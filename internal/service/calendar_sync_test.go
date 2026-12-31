package service

import (
	"context"
	"sync"
	"testing"

	"task-app/internal/platform"
	"task-app/internal/store/sqlcdb"
)

func stubCalendar(t *testing.T, status string) {
	t.Helper()
	calendarAccess = func() platform.CalendarAccess {
		return platform.CalendarAccess{Supported: true, Status: status, DefaultID: "cal"}
	}
	t.Cleanup(func() {
		calendarAccess = platform.CalendarSetup
		upsertCalendar = platform.UpsertCalendarEvent
		deleteCalendarTask = platform.DeleteCalendarTaskEvents
	})
}

func TestSyncCalendarSkipsSubtasksAndRemovesOldChildEvents(t *testing.T) {
	svc := openService(t)
	unpackWith(t, svc, treeParser{}, "Book flights. first compare fares. reserve hotel")
	parent := waitForTitle(t, svc, "Book flights")
	child := waitForTitle(t, svc, "Compare fares")
	hotel := waitForTitle(t, svc, "Reserve hotel")

	now := "2026-12-28T00:00:00Z"
	if err := svc.store.WriteQ.UpdateTaskExternalRefs(context.Background(), sqlcdb.UpdateTaskExternalRefsParams{
		ExternalRefs: `{"eventkit":"child-event"}`,
		UpdatedAt:    now,
		ID:           child.ID,
	}); err != nil {
		t.Fatal(err)
	}

	var upserted []string
	var deleted []string
	stubCalendar(t, "full")
	upsertCalendar = func(event platform.CalendarEvent) (string, error) {
		upserted = append(upserted, event.Title)
		if event.Notes != "" {
			t.Fatalf("notes = %q", event.Notes)
		}
		if event.TaskID == "" {
			t.Fatal("missing task id")
		}
		if event.ID != "" {
			return event.ID, nil
		}
		return "event-" + event.Title, nil
	}
	deleteCalendarTask = func(taskID, eventID string) error {
		if eventID != "" {
			deleted = append(deleted, eventID)
		}
		return nil
	}

	if err := SyncCalendar(context.Background(), svc.store, ""); err != nil {
		t.Fatal(err)
	}
	if len(upserted) != 2 {
		t.Fatalf("upserted = %#v", upserted)
	}
	got := map[string]bool{}
	for _, title := range upserted {
		got[title] = true
	}
	if !got[parent.Title] || !got[hotel.Title] || got[child.Title] {
		t.Fatalf("upserted = %#v", upserted)
	}
	if len(deleted) != 1 || deleted[0] != "child-event" {
		t.Fatalf("deleted = %#v", deleted)
	}
	updated, err := svc.store.ReadQ.GetTask(context.Background(), child.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.ExternalRefs != "{}" {
		t.Fatalf("child refs = %s", updated.ExternalRefs)
	}
}

func TestSyncCalendarReusesOneEventWhenTaskChanges(t *testing.T) {
	svc := openService(t)
	unpack(t, svc, "buy coffee beans")
	task := waitForTitle(t, svc, "buy coffee beans")

	events := map[string]platform.CalendarEvent{}
	created := 0
	stubCalendar(t, "full")
	upsertCalendar = func(event platform.CalendarEvent) (string, error) {
		if event.TaskID != task.ID {
			t.Fatalf("task id = %s", event.TaskID)
		}
		if event.ID != "" {
			if _, ok := events[event.ID]; !ok {
				t.Fatalf("updated missing event %s", event.ID)
			}
			events[event.ID] = event
			return event.ID, nil
		}
		created++
		id := "event-1"
		events[id] = event
		return id, nil
	}
	deleteCalendarTask = func(string, string) error { return nil }

	if err := SyncCalendar(context.Background(), svc.store, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UpdateTask(context.Background(), TaskEdit{ID: task.ID, Title: "buy oat milk"}); err != nil {
		t.Fatal(err)
	}
	if err := SyncCalendar(context.Background(), svc.store, ""); err != nil {
		t.Fatal(err)
	}
	if created != 1 {
		t.Fatalf("created = %d", created)
	}
	if len(events) != 1 {
		t.Fatalf("events = %#v", events)
	}
	if events["event-1"].Title != "buy oat milk" {
		t.Fatalf("updated title = %q", events["event-1"].Title)
	}
	stored, err := svc.store.ReadQ.GetTask(context.Background(), task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.ExternalRefs != `{"eventkit":"event-1"}` {
		t.Fatalf("refs = %s", stored.ExternalRefs)
	}
}

func TestSyncCalendarConcurrentRunsKeepOneEvent(t *testing.T) {
	svc := openService(t)
	unpack(t, svc, "call mom")
	task := waitForTitle(t, svc, "call mom")

	var mu sync.Mutex
	created := 0
	stubCalendar(t, "full")
	upsertCalendar = func(event platform.CalendarEvent) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		if event.ID != "" {
			return event.ID, nil
		}
		created++
		return "event-call-mom", nil
	}
	deleteCalendarTask = func(string, string) error { return nil }

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := SyncCalendar(context.Background(), svc.store, ""); err != nil {
				t.Errorf("sync: %v", err)
			}
		}()
	}
	wg.Wait()
	if created != 1 {
		t.Fatalf("created = %d", created)
	}
	stored, err := svc.store.ReadQ.GetTask(context.Background(), task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.ExternalRefs != `{"eventkit":"event-call-mom"}` {
		t.Fatalf("refs = %s", stored.ExternalRefs)
	}
}

func TestSyncCalendarWriteOnlyDoesNotCreateEvents(t *testing.T) {
	svc := openService(t)
	unpack(t, svc, "pay rent")
	waitForTitle(t, svc, "pay rent")

	created := 0
	stubCalendar(t, "write_only")
	upsertCalendar = func(event platform.CalendarEvent) (string, error) {
		created++
		return "event-rent", nil
	}
	deleteCalendarTask = func(string, string) error { return nil }

	if err := SyncCalendar(context.Background(), svc.store, ""); err != nil {
		t.Fatal(err)
	}
	if created != 0 {
		t.Fatalf("created = %d", created)
	}
}
