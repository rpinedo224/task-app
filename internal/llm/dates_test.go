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
		{"renew passport next week", "2026-12-28", "2026-12-28"},
	}
	for _, item := range cases {
		got := ResolveTextDays(item.text, now, true)
		if got.Start != item.start || got.End != item.end {
			t.Fatalf("%q = %#v", item.text, got)
		}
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
}
