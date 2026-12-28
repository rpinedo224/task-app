package days

import (
	"strings"
	"time"
)

func LocalToday(now time.Time) string {
	return now.In(now.Location()).Format("2006-01-02")
}

func LocalDay(value string, now time.Time) string {
	clean := strings.TrimSpace(value)
	if clean == "" {
		return ""
	}
	if day, err := time.ParseInLocation("2006-01-02", clean, now.Location()); err == nil && len(clean) == 10 {
		return day.Format("2006-01-02")
	}
	if stamp, err := time.Parse(time.RFC3339, clean); err == nil {
		return stamp.In(now.Location()).Format("2006-01-02")
	}
	if len(clean) >= 10 {
		if day, err := time.ParseInLocation("2006-01-02", clean[:10], now.Location()); err == nil {
			return day.Format("2006-01-02")
		}
	}
	return ""
}

func VisibleOnDay(start, end, finished, selected, today string, done bool) bool {
	if start == "" {
		start = today
	}
	if end == "" {
		end = start
	}
	if done {
		if selected >= start && selected <= end {
			return true
		}
		return finished != "" && selected == finished
	}
	if selected >= start && selected <= end {
		return true
	}
	return selected == today && end < today
}
