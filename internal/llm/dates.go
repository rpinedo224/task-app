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
	rangeSplit   = regexp.MustCompile(`(?i)\b(?:through|until|to)\b`)
	clockToken   = regexp.MustCompile(`(?i)(?:\b(from|at)\s+)?\b(\d{1,2})(?::(\d{2}))?(?:\s*(am|pm))?\b`)
	clockRange   = regexp.MustCompile(`(?i)\b(?:from\s+)?(\d{1,2})(?::(\d{2}))?\s*(am|pm)?\s*(?:-|–|to)\s*(\d{1,2})(?::(\d{2}))?\s*(am|pm)?\b`)
	namedClock   = regexp.MustCompile(`(?i)\b(noon|midnight)\b`)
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
		if start == end {
			clockSource := clockText(tasks[i])
			if clock, ok := ResolveClockSpan(clockSource); ok {
				start = days.CombineDayTime(span.Start, clock.StartHour, clock.StartMin, now)
				endStamp, _ := days.ParseStamp(start, now)
				if clock.HasEnd {
					end = days.CombineDayTime(span.Start, clock.EndHour, clock.EndMin, now)
					if endStampEnd, ok := days.ParseStamp(end, now); ok && !endStampEnd.After(endStamp) {
						end = endStampEnd.Add(24 * time.Hour).Format(time.RFC3339)
					}
				} else {
					end = endStamp.Add(time.Hour).Format(time.RFC3339)
				}
			}
		}
		tasks[i].StartsAt = &start
		tasks[i].DueAt = &end
		for j := range tasks[i].Subtasks {
			childStart := start
			childEnd := end
			tasks[i].Subtasks[j].StartsAt = &childStart
			tasks[i].Subtasks[j].DueAt = &childEnd
		}
	}
	return nil
}

type ClockSpan struct {
	StartHour int
	StartMin  int
	EndHour   int
	EndMin    int
	HasEnd    bool
}

func clockText(task ParsedTask) string {
	for _, value := range []string{task.TimePhrase, task.SourceQuote, task.Title} {
		if _, ok := ResolveClockSpan(value); ok {
			return value
		}
	}
	return task.TimePhrase
}

func ResolveClock(text string) (int, int, bool) {
	clock, ok := ResolveClockSpan(text)
	if !ok {
		return 0, 0, false
	}
	return clock.StartHour, clock.StartMin, true
}

func ResolveClockSpan(text string) (ClockSpan, bool) {
	clean := normalizeClockText(text)
	if clean == "" {
		return ClockSpan{}, false
	}
	if span, ok := parseClockRange(clean); ok {
		return span, true
	}
	if named := namedClock.FindStringSubmatchIndex(clean); named != nil {
		hour := 12
		if clean[named[2]:named[3]] == "midnight" {
			hour = 0
		}
		if clock, ok := firstClockToken(clean); ok {
			tokenAt := clockToken.FindStringIndex(clean)
			if tokenAt != nil && tokenAt[0] < named[0] {
				return ClockSpan{StartHour: clock.hour, StartMin: clock.minute}, true
			}
		}
		return ClockSpan{StartHour: hour, StartMin: 0}, true
	}
	clock, ok := firstClockToken(clean)
	if !ok {
		return ClockSpan{}, false
	}
	return ClockSpan{StartHour: clock.hour, StartMin: clock.minute}, true
}

type clockMatch struct {
	hour   int
	minute int
}

func normalizeClockText(text string) string {
	lower := strings.ToLower(strings.TrimSpace(text))
	lower = strings.ReplaceAll(lower, "a.m.", "am")
	lower = strings.ReplaceAll(lower, "p.m.", "pm")
	lower = strings.ReplaceAll(lower, "a.m", "am")
	lower = strings.ReplaceAll(lower, "p.m", "pm")
	return lower
}

func parseClockRange(text string) (ClockSpan, bool) {
	match := clockRange.FindStringSubmatch(text)
	if match == nil {
		return ClockSpan{}, false
	}
	startMeridiem := match[3]
	endMeridiem := match[6]
	if startMeridiem == "" && endMeridiem == "" && match[2] == "" && match[5] == "" {
		return ClockSpan{}, false
	}
	if startMeridiem == "" {
		startMeridiem = endMeridiem
	}
	startHour, startMin, ok := parseClockParts(match[1], match[2], startMeridiem, false, match[2] != "")
	if !ok {
		return ClockSpan{}, false
	}
	endHour, endMin, ok := parseClockParts(match[4], match[5], endMeridiem, false, match[5] != "")
	if !ok {
		return ClockSpan{}, false
	}
	if startMeridiem == "pm" && endMeridiem == "pm" && startHour > endHour {
		startHour -= 12
	}
	return ClockSpan{StartHour: startHour, StartMin: startMin, EndHour: endHour, EndMin: endMin, HasEnd: true}, true
}

func firstClockToken(text string) (clockMatch, bool) {
	indexes := clockToken.FindAllStringSubmatchIndex(text, -1)
	for _, index := range indexes {
		prefix := ""
		if index[2] >= 0 {
			prefix = text[index[2]:index[3]]
		}
		hourText := text[index[4]:index[5]]
		minuteText := ""
		if index[6] >= 0 {
			minuteText = text[index[6]:index[7]]
		}
		meridiem := ""
		if index[8] >= 0 {
			meridiem = text[index[8]:index[9]]
		}
		if meridiem == "" && minuteText == "" && prefix == "" {
			continue
		}
		if prefix == "at" && meridiem == "" && minuteText == "" && !clockFollowedByTimeContext(text[index[1]:]) {
			continue
		}
		hour, minute, ok := parseClockParts(hourText, minuteText, meridiem, prefix != "", minuteText != "")
		if !ok {
			continue
		}
		return clockMatch{hour: hour, minute: minute}, true
	}
	return clockMatch{}, false
}

func clockFollowedByTimeContext(rest string) bool {
	rest = strings.TrimSpace(rest)
	if rest == "" {
		return true
	}
	for _, word := range []string{"today", "tomorrow", "tonight", "on", "this", "next", "sharp"} {
		if rest == word || strings.HasPrefix(rest, word+" ") {
			return true
		}
	}
	for _, item := range weekdayOrder {
		if rest == item.name || strings.HasPrefix(rest, item.name+" ") {
			return true
		}
	}
	return false
}

func parseClockParts(hourText, minuteText, meridiem string, bareAt, hasColon bool) (int, int, bool) {
	hour, err := strconv.Atoi(hourText)
	if err != nil {
		return 0, 0, false
	}
	minute := 0
	if minuteText != "" {
		minute, err = strconv.Atoi(minuteText)
		if err != nil {
			return 0, 0, false
		}
	}
	if minute > 59 {
		return 0, 0, false
	}
	switch meridiem {
	case "am", "pm":
		if hour < 1 || hour > 12 {
			return 0, 0, false
		}
		if meridiem == "pm" && hour < 12 {
			hour += 12
		}
		if meridiem == "am" && hour == 12 {
			hour = 0
		}
		return hour, minute, true
	}
	if hasColon {
		if hour > 23 {
			return 0, 0, false
		}
		return hour, minute, true
	}
	if !bareAt {
		return 0, 0, false
	}
	if hour >= 13 && hour <= 23 {
		return hour, minute, true
	}
	if hour == 12 {
		return 12, minute, true
	}
	if hour >= 1 && hour <= 6 {
		return hour + 12, minute, true
	}
	if hour >= 7 && hour <= 11 {
		return hour, minute, true
	}
	return 0, 0, false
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
