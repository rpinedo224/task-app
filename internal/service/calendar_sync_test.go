package service

import (
	"context"
	"testing"

	"task-app/internal/platform"
	"task-app/internal/store/sqlcdb"
)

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
	calendarAccess = func() platform.CalendarAccess {
		return platform.CalendarAccess{Supported: true, Status: "full", DefaultID: "cal"}
	}
	upsertCalendar = func(event platform.CalendarEvent) (string, error) {
		upserted = append(upserted, event.Title)
		if event.Notes != "" {
			t.Fatalf("notes = %q", event.Notes)
		}
		if event.ID != "" {
			return event.ID, nil
		}
		return "event-" + event.Title, nil
	}
	deleteCalendar = func(id string) error {
		deleted = append(deleted, id)
		return nil
	}
	t.Cleanup(func() {
		calendarAccess = platform.CalendarSetup
		upsertCalendar = platform.UpsertCalendarEvent
		deleteCalendar = platform.DeleteCalendarEvent
	})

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
