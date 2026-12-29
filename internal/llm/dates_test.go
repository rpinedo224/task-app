package llm

import (
	"testing"
	"time"
)

func TestResolveTextDays(t *testing.T) {
	now := time.Date(2026, 12, 25, 9, 0, 0, 0, time.Local)
	cases := []struct {
		text  string
		start string
		end   string
	}{
		{"buy milk", "2026-12-25", "2026-12-25"},
		{"call mom Friday", "2026-12-25", "2026-12-25"},
		{"call mom tomorrow", "2026-12-26", "2026-12-26"},
		{"book the flight tmrw", "2026-12-26", "2026-12-26"},
		{"paint Monday through Wednesday", "2026-12-28", "2026-12-30"},
		{"buy milk today and call mom Friday", "2026-12-25", "2026-12-25"},
		{"paint Wednesday through Monday", "2026-12-25", "2026-12-25"},
		{"pack for the trip this weekend", "2026-12-26", "2026-12-27"},
		{"pay hoa on January 4", "2027-01-04", "2027-01-04"},
		{"book dentist for Jan 6", "2027-01-06", "2027-01-06"},
		{"renew passport next week", "2026-12-28", "2027-01-03"},
		{"Answer this emails by new year", "2026-12-25", "2027-01-01"},
		{"finish taxes by new year's day", "2026-12-25", "2027-01-01"},
		{"party on new year's eve", "2026-12-31", "2026-12-31"},
		{"call mom on new year", "2027-01-01", "2027-01-01"},
		{"finish taxes by Friday", "2026-12-25", "2026-12-25"},
		{"pay rent by the 31st", "2026-12-25", "2026-12-31"},
		{"file the report this week", "2026-12-25", "2026-12-27"},
		{"clean the garage this month", "2026-12-25", "2026-12-31"},
		{"book flights next month", "2027-01-01", "2027-01-31"},
		{"send cards by christmas", "2026-12-25", "2026-12-25"},
		{"buy gifts by christmas eve", "2026-12-25", "2027-12-24"},
		{"follow up in a week", "2027-01-01", "2027-01-01"},
		{"follow up in a couple days", "2026-12-27", "2026-12-27"},
		{"submit expenses by end of month", "2026-12-25", "2026-12-31"},
		{"wrap gifts by end of year", "2026-12-25", "2026-12-31"},
	}
	for _, item := range cases {
		got := ResolveTextDays(item.text, now, true)
		if got.Start != item.start || got.End != item.end {
			t.Fatalf("%q = %#v", item.text, got)
		}
	}
}

func TestNaturalLanguageDeadlineWindows(t *testing.T) {
	now := time.Date(2026, 12, 28, 9, 0, 0, 0, time.Local)
	cases := []struct {
		text  string
		start string
		end   string
	}{
		{"Answer this emails by new year", "2026-12-28", "2027-01-01"},
		{"finish taxes by Friday", "2026-12-28", "2027-01-01"},
		{"send the deck before standup tomorrow", "2026-12-29", "2026-12-29"},
		{"pay hoa by January 4", "2026-12-28", "2027-01-04"},
		{"call the clinic until Wednesday", "2026-12-28", "2026-12-30"},
		{"renew passport next week", "2027-01-04", "2027-01-10"},
	}
	for _, item := range cases {
		got := ResolveTextDays(item.text, now, true)
		if got.Start != item.start || got.End != item.end {
			t.Fatalf("%q = %#v", item.text, got)
		}
	}
}

func TestResolveTasksKeepsClockTimes(t *testing.T) {
	now := time.Date(2026, 12, 25, 9, 0, 0, 0, time.Local)
	tasks := []ParsedTask{{
		Title: "Call the dentist", TimePhrase: "tomorrow at 3pm", SourceQuote: "call the dentist tomorrow at 3pm",
	}}
	if err := ResolveTasks(tasks, now); err != nil {
		t.Fatal(err)
	}
	if tasks[0].StartsAt == nil || *tasks[0].StartsAt == "2026-12-26" {
		t.Fatalf("start = %#v", tasks[0].StartsAt)
	}
	stamp, err := time.Parse(time.RFC3339, *tasks[0].StartsAt)
	if err != nil {
		t.Fatal(err)
	}
	if stamp.Hour() != 15 || stamp.Minute() != 0 {
		t.Fatalf("clock = %s", stamp)
	}
}

func TestVisibleOnDay(t *testing.T) {
	if !VisibleOnDay("2026-12-23", "2026-12-23", "", "2026-12-25", "2026-12-25", false) {
		t.Fatal("expected overdue carry")
	}
	if VisibleOnDay("2026-12-26", "2026-12-26", "", "2026-12-25", "2026-12-25", false) {
		t.Fatal("friday task should stay on friday")
	}
	if !VisibleOnDay("2026-12-26", "2026-12-26", "2026-12-25", "2026-12-26", "2026-12-25", true) {
		t.Fatal("early done stays on due day")
	}
	if !VisibleOnDay("2026-12-28", "2027-01-01", "2026-12-28", "2026-12-28", "2026-12-28", true) {
		t.Fatal("done range stays visible on the start day")
	}
	if !VisibleOnDay("2026-12-28", "2027-01-01", "2026-12-28", "2026-12-30", "2026-12-28", true) {
		t.Fatal("done range stays visible through the due day")
	}
}
