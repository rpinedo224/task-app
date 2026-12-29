package llm

import (
	"testing"
	"time"

	"task-app/internal/days"
)

func TestResolveClockFiftyCases(t *testing.T) {
	cases := []struct {
		text      string
		ok        bool
		hour      int
		minute    int
		endHour   int
		endMinute int
		hasEnd    bool
	}{
		{"3pm", true, 15, 0, 0, 0, false},
		{"3 pm", true, 15, 0, 0, 0, false},
		{"3:00pm", true, 15, 0, 0, 0, false},
		{"3:30pm", true, 15, 30, 0, 0, false},
		{"3:30 pm", true, 15, 30, 0, 0, false},
		{"3PM", true, 15, 0, 0, 0, false},
		{"3 p.m.", true, 15, 0, 0, 0, false},
		{"3p.m.", true, 15, 0, 0, 0, false},
		{"at 3pm", true, 15, 0, 0, 0, false},
		{"at 3:15pm", true, 15, 15, 0, 0, false},
		{"9am", true, 9, 0, 0, 0, false},
		{"9:05am", true, 9, 5, 0, 0, false},
		{"12pm", true, 12, 0, 0, 0, false},
		{"12am", true, 0, 0, 0, 0, false},
		{"12:00pm", true, 12, 0, 0, 0, false},
		{"12:30am", true, 0, 30, 0, 0, false},
		{"noon", true, 12, 0, 0, 0, false},
		{"at noon", true, 12, 0, 0, 0, false},
		{"midnight", true, 0, 0, 0, 0, false},
		{"15:00", true, 15, 0, 0, 0, false},
		{"15:30", true, 15, 30, 0, 0, false},
		{"09:00", true, 9, 0, 0, 0, false},
		{"00:00", true, 0, 0, 0, 0, false},
		{"23:59", true, 23, 59, 0, 0, false},
		{"at 15:00", true, 15, 0, 0, 0, false},
		{"tomorrow at 3pm", true, 15, 0, 0, 0, false},
		{"Friday at 9am", true, 9, 0, 0, 0, false},
		{"January 4 at 2pm", true, 14, 0, 0, 0, false},
		{"3pm tomorrow", true, 15, 0, 0, 0, false},
		{"call at 4", true, 16, 0, 0, 0, false},
		{"meet at 10", true, 10, 0, 0, 0, false},
		{"at 8am", true, 8, 0, 0, 0, false},
		{"8:00 AM", true, 8, 0, 0, 0, false},
		{"8 a.m.", true, 8, 0, 0, 0, false},
		{"11:59pm", true, 23, 59, 0, 0, false},
		{"1pm", true, 13, 0, 0, 0, false},
		{"1am", true, 1, 0, 0, 0, false},
		{"7:45pm", true, 19, 45, 0, 0, false},
		{"from 3pm to 4pm", true, 15, 0, 16, 0, true},
		{"3-4pm", true, 15, 0, 16, 0, true},
		{"buy milk", false, 0, 0, 0, 0, false},
		{"print 3 copies", false, 0, 0, 0, 0, false},
		{"in 2 days", false, 0, 0, 0, 0, false},
		{"January 4", false, 0, 0, 0, 0, false},
		{"look at 3 options", false, 0, 0, 0, 0, false},
		{"chapter 3", false, 0, 0, 0, 0, false},
		{"2026-12-28", false, 0, 0, 0, 0, false},
		{"pay rent by the 31st", false, 0, 0, 0, 0, false},
		{"3 copies tomorrow", false, 0, 0, 0, 0, false},
		{"room 12", false, 0, 0, 0, 0, false},
	}
	if len(cases) != 50 {
		t.Fatalf("expected 50 time cases, got %d", len(cases))
	}
	for _, item := range cases {
		clock, ok := ResolveClockSpan(item.text)
		if ok != item.ok {
			t.Fatalf("%q ok=%v want %v (%#v)", item.text, ok, item.ok, clock)
		}
		if !item.ok {
			continue
		}
		if clock.StartHour != item.hour || clock.StartMin != item.minute {
			t.Fatalf("%q start=%02d:%02d want %02d:%02d", item.text, clock.StartHour, clock.StartMin, item.hour, item.minute)
		}
		if clock.HasEnd != item.hasEnd {
			t.Fatalf("%q hasEnd=%v want %v", item.text, clock.HasEnd, item.hasEnd)
		}
		if item.hasEnd && (clock.EndHour != item.endHour || clock.EndMin != item.endMinute) {
			t.Fatalf("%q end=%02d:%02d want %02d:%02d", item.text, clock.EndHour, clock.EndMin, item.endHour, item.endMinute)
		}
	}
}

func TestResolveTasksUsesQuoteClockWhenPhraseHasOnlyDate(t *testing.T) {
	now := time.Date(2026, 12, 25, 9, 0, 0, 0, time.Local)
	tasks := []ParsedTask{{
		Title: "Call the dentist", TimePhrase: "tomorrow", SourceQuote: "call the dentist tomorrow at 3pm",
	}}
	if err := ResolveTasks(tasks, now); err != nil {
		t.Fatal(err)
	}
	stamp, ok := days.ParseStamp(*tasks[0].StartsAt, now)
	if !ok || stamp.Hour() != 15 || days.LocalDay(*tasks[0].StartsAt, now) != "2026-12-26" {
		t.Fatalf("start = %s", *tasks[0].StartsAt)
	}
}

func TestResolveTasksKeepsDateOnlyWithoutClock(t *testing.T) {
	now := time.Date(2026, 12, 25, 9, 0, 0, 0, time.Local)
	tasks := []ParsedTask{{
		Title: "Print 3 copies", TimePhrase: "tomorrow", SourceQuote: "print 3 copies tomorrow",
	}}
	if err := ResolveTasks(tasks, now); err != nil {
		t.Fatal(err)
	}
	if *tasks[0].StartsAt != "2026-12-26" || *tasks[0].DueAt != "2026-12-26" {
		t.Fatalf("got %s %s", *tasks[0].StartsAt, *tasks[0].DueAt)
	}
}
