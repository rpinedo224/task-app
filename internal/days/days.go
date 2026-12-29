package days

import (
	"strings"
	"time"
)

func LocalToday(now time.Time) string {
	return now.In(now.Location()).Format("2006-01-02")
}

func HasTime(value string) bool {
	clean := strings.TrimSpace(value)
	if len(clean) <= 10 {
		return false
	}
	if _, err := time.Parse(time.RFC3339, clean); err == nil {
		return true
	}
	if _, err := time.ParseInLocation("2006-01-02T15:04:05", clean, time.Local); err == nil {
		return true
	}
	return false
}

func ParseStamp(value string, now time.Time) (time.Time, bool) {
	clean := strings.TrimSpace(value)
	if clean == "" {
		return time.Time{}, false
	}
	if stamp, err := time.Parse(time.RFC3339, clean); err == nil {
		return stamp.In(now.Location()), true
	}
	if stamp, err := time.ParseInLocation("2006-01-02T15:04:05", clean, now.Location()); err == nil {
		return stamp, true
	}
	if day, err := time.ParseInLocation("2006-01-02", clean, now.Location()); err == nil && len(clean) == 10 {
		return day, true
	}
	return time.Time{}, false
}

func CombineDayTime(day string, hour, minute int, now time.Time) string {
	base, err := time.ParseInLocation("2006-01-02", day, now.Location())
	if err != nil {
		return day
	}
	stamp := time.Date(base.Year(), base.Month(), base.Day(), hour, minute, 0, 0, now.Location())
	return stamp.Format(time.RFC3339)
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
