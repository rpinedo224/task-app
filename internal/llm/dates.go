package llm

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"task-app/internal/days"
)

var (
	isoDate      = regexp.MustCompile(`\b(\d{4}-\d{2}-\d{2})\b`)
	inDays       = regexp.MustCompile(`\bin\s+(\d+)\s+days?\b`)
	agoDays      = regexp.MustCompile(`\b(\d+)\s+days?\s+ago\b`)
	monthDay     = regexp.MustCompile(`(?i)\b(jan(?:uary)?|feb(?:ruary)?|mar(?:ch)?|apr(?:il)?|may|jun(?:e)?|jul(?:y)?|aug(?:ust)?|sep(?:t(?:ember)?)?|oct(?:ober)?|nov(?:ember)?|dec(?:ember)?)\s+(\d{1,2})(?:st|nd|rd|th)?\b`)
	newYearEve   = regexp.MustCompile(`(?i)\bnew\s+year(?:'?s)?\s+eve\b`)
	newYearDay   = regexp.MustCompile(`(?i)\bnew\s+year(?:'?s)?(?:\s+day)?\b`)
	rangeSplit = regexp.MustCompile(`(?i)\b(?:through|until|to)\b`)
	clockPhrase  = regexp.MustCompile(`\b(?:at\s+)?(\d{1,2})(?::(\d{2}))?\s*(am|pm)?\b`)
	weekdayOrder = []struct {
		name    string
		weekday time.Weekday
	}{
		{"sunday", time.Sunday}, {"sun", time.Sunday},
		{"monday", time.Monday}, {"mon", time.Monday},
		{"tuesday", time.Tuesday}, {"tue", time.Tuesday}, {"tues", time.Tuesday},
		{"wednesday", time.Wednesday}, {"wed", time.Wednesday},
		{"thursday", time.Thursday}, {"thu", time.Thursday}, {"thur", time.Thursday}, {"thurs", time.Thursday},
		{"friday", time.Friday}, {"fri", time.Friday},
		{"saturday", time.Saturday}, {"sat", time.Saturday},
	}
)

type DayRange struct {
	Start string
	End   string
}

func LocalToday(now time.Time) string {
	return days.LocalToday(now)
}

func LocalDay(value string, now time.Time) string {
	return days.LocalDay(value, now)
}

func ResolveDueAt(phrase string, now time.Time) (*string, error) {
	span := ResolveTextDays(phrase, now, false)
	if span.Start == "" {
		return nil, nil
	}
	out := span.End
	return &out, nil
}

func ResolveTasks(tasks []ParsedTask, now time.Time) error {
	for i := range tasks {
		source := tasks[i].TimePhrase
		if strings.TrimSpace(source) == "" {
			source = tasks[i].SourceQuote
		}
		if strings.TrimSpace(source) == "" {
			source = tasks[i].Title
		}
		if deadlineDate(tasks[i].SourceQuote) {
			source = tasks[i].SourceQuote
		}
		span := ResolveTextDays(source, now, true)
		start := span.Start
		end := span.End
		tasks[i].StartsAt = &start
		tasks[i].DueAt = &end
		for j := range tasks[i].Subtasks {
			childStart := span.Start
			childEnd := span.End
			tasks[i].Subtasks[j].StartsAt = &childStart
			tasks[i].Subtasks[j].DueAt = &childEnd
		}
	}
	return nil
}

func ResolveTextDays(text string, now time.Time, mixedToToday bool) DayRange {
	today := days.LocalToday(now)
	clean := strings.TrimSpace(text)
	if clean == "" {
		return DayRange{Start: today, End: today}
	}
	if start, end, ok := parseRange(clean, now); ok {
		if end < start {
			return DayRange{Start: today, End: today}
		}
		return DayRange{Start: start, End: end}
	}
	if start, end, ok := parseDeadlineWindow(clean, now); ok {
		return DayRange{Start: start, End: end}
	}
	if start, end, ok := parsePeriodRange(clean, now); ok {
		return DayRange{Start: start, End: end}
	}
	if start, end, ok := parseWeekend(clean, now); ok {
		return DayRange{Start: start, End: end}
	}
	found := findDays(clean, now)
	if len(found) == 0 {
		return DayRange{Start: today, End: today}
	}
	if mixedToToday && uniqueDays(found) > 1 {
		return DayRange{Start: today, End: today}
	}
	return DayRange{Start: found[0], End: found[0]}
}

func parseWeekend(text string, now time.Time) (string, string, bool) {
	lower := strings.ToLower(text)
	if !strings.Contains(lower, "weekend") {
		return "", "", false
	}
	loc := now.Location()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	next := strings.Contains(lower, "next")
	start := today
	switch today.Weekday() {
	case time.Saturday:
		if next {
			start = today.AddDate(0, 0, 7)
		}
	case time.Sunday:
		if next {
			start = today.AddDate(0, 0, 6)
		}
	default:
		delta := (int(time.Saturday) - int(today.Weekday()) + 7) % 7
		start = today.AddDate(0, 0, delta)
		if next {
			start = start.AddDate(0, 0, 7)
		}
	}
	end := start
	if start.Weekday() == time.Saturday {
		end = start.AddDate(0, 0, 1)
	}
	return start.Format("2006-01-02"), end.Format("2006-01-02"), true
}

func resolveNewYear(text string, now time.Time) (string, bool) {
	loc := now.Location()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	if newYearEve.MatchString(text) {
		candidate := time.Date(today.Year(), time.December, 31, 0, 0, 0, 0, loc)
		if candidate.Before(today) {
			candidate = candidate.AddDate(1, 0, 0)
		}
		return candidate.Format("2006-01-02"), true
	}
	if newYearDay.MatchString(text) {
		candidate := time.Date(today.Year(), time.January, 1, 0, 0, 0, 0, loc)
		if candidate.Before(today) {
			candidate = candidate.AddDate(1, 0, 0)
		}
		return candidate.Format("2006-01-02"), true
	}
	return "", false
}

func parseRange(text string, now time.Time) (string, string, bool) {
	parts := rangeSplit.Split(text, 2)
	if len(parts) != 2 {
		return "", "", false
	}
	left := findDays(parts[0], now)
	right := findDays(parts[1], now)
	if len(left) == 0 || len(right) == 0 {
		return "", "", false
	}
	return left[len(left)-1], right[0], true
}

func findDays(text string, now time.Time) []string {
	lower := strings.ToLower(text)
	out := make([]string, 0)
	for _, match := range isoDate.FindAllStringSubmatch(lower, -1) {
		out = append(out, match[1])
	}
	for _, match := range monthDay.FindAllStringSubmatch(text, -1) {
		if day, ok := resolveMonthDay(match[1], match[2], now); ok {
			out = append(out, day)
		}
	}
	loc := now.Location()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	if strings.Contains(lower, "yesterday") {
		out = append(out, today.AddDate(0, 0, -1).Format("2006-01-02"))
	}
	if strings.Contains(lower, "today") || strings.Contains(lower, "tonight") {
		out = append(out, today.Format("2006-01-02"))
	}
	if strings.Contains(lower, "tomorrow") || containsWord(lower, "tmrw") || containsWord(lower, "tmr") {
		out = append(out, today.AddDate(0, 0, 1).Format("2006-01-02"))
	}
	if start, end, ok := parseWeekend(text, now); ok {
		out = append(out, start)
		if end != start {
			out = append(out, end)
		}
	}
	if start, end, ok := parsePeriodRange(text, now); ok {
		out = append(out, start)
		if end != start {
			out = append(out, end)
		}
	}
	if day, ok := resolveNewYear(text, now); ok {
		out = append(out, day)
	}
	if day, ok := resolveNamedDay(text, now); ok {
		out = append(out, day)
	}
	if day, ok := resolveOrdinalDay(text, now); ok {
		out = append(out, day)
	}
	if day, ok := resolveRelativeCount(text, now); ok {
		out = append(out, day)
	}
	if match := inDays.FindStringSubmatch(lower); match != nil {
		n, _ := strconv.Atoi(match[1])
		out = append(out, today.AddDate(0, 0, n).Format("2006-01-02"))
	}
	if match := agoDays.FindStringSubmatch(lower); match != nil {
		n, _ := strconv.Atoi(match[1])
		out = append(out, today.AddDate(0, 0, -n).Format("2006-01-02"))
	}
	seenWeekday := map[time.Weekday]struct{}{}
	for _, item := range weekdayOrder {
		if !containsWord(lower, item.name) {
			continue
		}
		if _, ok := seenWeekday[item.weekday]; ok {
			continue
		}
		seenWeekday[item.weekday] = struct{}{}
		forceNext := strings.Contains(lower, "next")
		last := strings.Contains(lower, "last")
		day := nextWeekday(today, item.weekday, forceNext)
		if last {
			day = prevWeekday(today, item.weekday)
		}
		out = append(out, day.Format("2006-01-02"))
	}
	return out
}

func uniqueDays(days []string) int {
	seen := map[string]struct{}{}
	for _, day := range days {
		seen[day] = struct{}{}
	}
	return len(seen)
}

func resolveMonthDay(monthName, dayText string, now time.Time) (string, bool) {
	month := monthNumber(monthName)
	day, err := strconv.Atoi(dayText)
	if month == 0 || err != nil || day < 1 || day > 31 {
		return "", false
	}
	loc := now.Location()
	candidate := time.Date(now.Year(), time.Month(month), day, 0, 0, 0, 0, loc)
	if candidate.Month() != time.Month(month) {
		return "", false
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	if candidate.Before(today) {
		candidate = time.Date(now.Year()+1, time.Month(month), day, 0, 0, 0, 0, loc)
	}
	return candidate.Format("2006-01-02"), true
}

func monthNumber(name string) int {
	switch strings.ToLower(name) {
	case "jan", "january":
		return 1
	case "feb", "february":
		return 2
	case "mar", "march":
		return 3
	case "apr", "april":
		return 4
	case "may":
		return 5
	case "jun", "june":
		return 6
	case "jul", "july":
		return 7
	case "aug", "august":
		return 8
	case "sep", "sept", "september":
		return 9
	case "oct", "october":
		return 10
	case "nov", "november":
		return 11
	case "dec", "december":
		return 12
	}
	return 0
}

func containsWord(text, word string) bool {
	return regexp.MustCompile(`\b` + regexp.QuoteMeta(word) + `\b`).MatchString(text)
}

func nextWeekday(from time.Time, weekday time.Weekday, forceNext bool) time.Time {
	delta := (int(weekday) - int(from.Weekday()) + 7) % 7
	if delta == 0 && forceNext {
		delta = 7
	}
	return from.AddDate(0, 0, delta)
}

func prevWeekday(from time.Time, weekday time.Weekday) time.Time {
	delta := (int(from.Weekday()) - int(weekday) + 7) % 7
	if delta == 0 {
		delta = 7
	}
	return from.AddDate(0, 0, -delta)
}

func VisibleOnDay(start, end, finished, selected, today string, done bool) bool {
	return days.VisibleOnDay(start, end, finished, selected, today, done)
}
