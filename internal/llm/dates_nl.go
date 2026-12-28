package llm

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"task-app/internal/days"
)

var (
	deadlineHead = regexp.MustCompile(`(?i)\b(?:by|until|till|before)\s+(?:the\s+)?`)
	ordinalDay   = regexp.MustCompile(`(?i)\b(?:the\s+)?(\d{1,2})(?:st|nd|rd|th)\b`)
	relativeCnt  = regexp.MustCompile(`(?i)\bin\s+(?:a\s+)?(couple(?:\s+of)?|few|a|an|one|two|three|four|five|six|seven|eight|nine|ten|\d+)\s+(days?|weeks?)\b`)
	namedDays    = []struct {
		pattern *regexp.Regexp
		month   time.Month
		day     int
	}{
		{regexp.MustCompile(`(?i)\bchristmas\s+eve\b`), time.December, 24},
		{regexp.MustCompile(`(?i)\bchristmas(?:\s+day)?\b`), time.December, 25},
		{regexp.MustCompile(`(?i)\bhalloween\b`), time.October, 31},
		{regexp.MustCompile(`(?i)\bvalentine(?:'?s)?(?:\s+day)?\b`), time.February, 14},
		{regexp.MustCompile(`(?i)\b(?:july\s+4(?:th)?|independence\s+day)\b`), time.July, 4},
	}
)

func parseDeadlineWindow(text string, now time.Time) (string, string, bool) {
	loc := deadlineHead.FindStringIndex(text)
	if loc == nil {
		return "", "", false
	}
	rest := strings.TrimSpace(text[loc[1]:])
	if rest == "" || !startsWithDateLanguage(rest) {
		return "", "", false
	}
	end := deadlineEnd(rest, now)
	if end == "" {
		return "", "", false
	}
	start := days.LocalToday(now)
	if end < start {
		return "", "", false
	}
	return start, end, true
}

func deadlineDate(text string) bool {
	_, _, ok := parseDeadlineWindow(text, time.Now())
	return ok
}

func deadlineEnd(text string, now time.Time) string {
	if _, end, ok := parsePeriodRange(text, now); ok {
		return end
	}
	if _, end, ok := parseWeekend(text, now); ok {
		return end
	}
	found := findDays(text, now)
	if len(found) == 0 {
		return ""
	}
	return found[len(found)-1]
}

func parsePeriodRange(text string, now time.Time) (string, string, bool) {
	lower := strings.ToLower(text)
	loc := now.Location()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	switch {
	case strings.Contains(lower, "weekend"):
		return "", "", false
	case strings.Contains(lower, "this week"):
		end := today
		if today.Weekday() != time.Sunday {
			end = today.AddDate(0, 0, int(time.Saturday-today.Weekday())+1)
		}
		return today.Format("2006-01-02"), end.Format("2006-01-02"), true
	case strings.Contains(lower, "next week"):
		start := nextWeekday(today, time.Monday, true)
		end := start.AddDate(0, 0, 6)
		return start.Format("2006-01-02"), end.Format("2006-01-02"), true
	case strings.Contains(lower, "this month"):
		end := time.Date(today.Year(), today.Month()+1, 0, 0, 0, 0, 0, loc)
		return today.Format("2006-01-02"), end.Format("2006-01-02"), true
	case strings.Contains(lower, "next month"):
		start := time.Date(today.Year(), today.Month()+1, 1, 0, 0, 0, 0, loc)
		end := time.Date(start.Year(), start.Month()+1, 0, 0, 0, 0, 0, loc)
		return start.Format("2006-01-02"), end.Format("2006-01-02"), true
	case strings.Contains(lower, "end of the week") || strings.Contains(lower, "end of week") || containsWord(lower, "eow"):
		end := today
		if today.Weekday() != time.Sunday {
			end = today.AddDate(0, 0, int(time.Saturday-today.Weekday())+1)
		}
		return end.Format("2006-01-02"), end.Format("2006-01-02"), true
	case strings.Contains(lower, "end of the month") || strings.Contains(lower, "end of month") || containsWord(lower, "eom"):
		end := time.Date(today.Year(), today.Month()+1, 0, 0, 0, 0, 0, loc)
		return end.Format("2006-01-02"), end.Format("2006-01-02"), true
	case strings.Contains(lower, "end of the year") || strings.Contains(lower, "end of year") || containsWord(lower, "eoy"):
		end := time.Date(today.Year(), time.December, 31, 0, 0, 0, 0, loc)
		if end.Before(today) {
			end = end.AddDate(1, 0, 0)
		}
		return end.Format("2006-01-02"), end.Format("2006-01-02"), true
	}
	return "", "", false
}

func resolveNamedDay(text string, now time.Time) (string, bool) {
	lower := strings.ToLower(text)
	loc := now.Location()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	if strings.Contains(lower, "thanksgiving") {
		candidate := thanksgivingDay(today.Year(), loc)
		if candidate.Before(today) {
			candidate = thanksgivingDay(today.Year()+1, loc)
		}
		return candidate.Format("2006-01-02"), true
	}
	for _, item := range namedDays {
		if !item.pattern.MatchString(text) {
			continue
		}
		candidate := time.Date(today.Year(), item.month, item.day, 0, 0, 0, 0, loc)
		if candidate.Before(today) {
			candidate = time.Date(today.Year()+1, item.month, item.day, 0, 0, 0, 0, loc)
		}
		return candidate.Format("2006-01-02"), true
	}
	return "", false
}

func thanksgivingDay(year int, loc *time.Location) time.Time {
	nov1 := time.Date(year, time.November, 1, 0, 0, 0, 0, loc)
	delta := (int(time.Thursday) - int(nov1.Weekday()) + 7) % 7
	return nov1.AddDate(0, 0, delta+21)
}

func resolveOrdinalDay(text string, now time.Time) (string, bool) {
	if monthDay.MatchString(text) {
		return "", false
	}
	match := ordinalDay.FindStringSubmatch(text)
	if match == nil {
		return "", false
	}
	day, err := strconv.Atoi(match[1])
	if err != nil || day < 1 || day > 31 {
		return "", false
	}
	loc := now.Location()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	candidate := time.Date(today.Year(), today.Month(), day, 0, 0, 0, 0, loc)
	if candidate.Month() != today.Month() || candidate.Before(today) {
		next := time.Date(today.Year(), today.Month()+1, 1, 0, 0, 0, 0, loc)
		candidate = time.Date(next.Year(), next.Month(), day, 0, 0, 0, 0, loc)
		if candidate.Month() != next.Month() {
			return "", false
		}
	}
	return candidate.Format("2006-01-02"), true
}

func resolveRelativeCount(text string, now time.Time) (string, bool) {
	match := relativeCnt.FindStringSubmatch(strings.ToLower(text))
	if match == nil {
		return "", false
	}
	n := countWord(match[1])
	if n <= 0 {
		return "", false
	}
	if strings.HasPrefix(match[2], "week") {
		n *= 7
	}
	loc := now.Location()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	return today.AddDate(0, 0, n).Format("2006-01-02"), true
}

func countWord(text string) int {
	switch strings.TrimSpace(text) {
	case "a", "an", "one":
		return 1
	case "two", "couple", "couple of":
		return 2
	case "three", "few":
		return 3
	case "four":
		return 4
	case "five":
		return 5
	case "six":
		return 6
	case "seven":
		return 7
	case "eight":
		return 8
	case "nine":
		return 9
	case "ten":
		return 10
	}
	n, _ := strconv.Atoi(text)
	return n
}

func startsWithDateLanguage(text string) bool {
	lower := strings.ToLower(strings.TrimSpace(text))
	if lower == "" {
		return false
	}
	prefixes := []string{
		"today", "tonight", "tomorrow", "tmrw", "tmr", "yesterday",
		"this weekend", "next weekend", "weekend",
		"this week", "next week", "this month", "next month",
		"end of", "eow", "eom", "eoy",
		"new year", "christmas", "halloween", "thanksgiving", "valentine",
		"july 4", "independence day",
	}
	for _, prefix := range prefixes {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	if isoDate.MatchString(lower) || monthDay.MatchString(text) || ordinalDay.MatchString(lower) || inDays.MatchString(lower) || relativeCnt.MatchString(lower) {
		return true
	}
	for _, item := range weekdayOrder {
		if strings.HasPrefix(lower, item.name) {
			return true
		}
	}
	return false
}

func recognizedDateLanguage(text string) bool {
	now := time.Now()
	today := days.LocalToday(now)
	span := ResolveTextDays(text, now, true)
	if span.Start != today || span.End != today {
		return true
	}
	lower := strings.ToLower(text)
	return strings.Contains(lower, "today") || strings.Contains(lower, "tonight") || strings.Contains(lower, "yesterday")
}
