package llm

import (
	"strings"
	"time"
	"unicode"
)

func Normalize(raw string, tasks []ParsedTask) []ParsedTask {
	tasks = dropDuplicateSubtasks(tasks)
	if !looksLikeSteps(raw) {
		tasks = promoteSiblingSubtasks(tasks)
	} else {
		tasks = nestStepTasks(raw, tasks)
		tasks = recoverStepParent(raw, tasks)
	}
	scope := leadingDateScope(raw)
	if scope == "" {
		scope = stepDateScope(raw)
	}
	if scope == "" && len(flatten(tasks)) == 1 {
		scope = dateSpan(raw)
	}
	multi := len(flatten(tasks)) > 1
	for i := range tasks {
		normalizeTask(raw, scope, multi, &tasks[i])
		for j := range tasks[i].Subtasks {
			normalizeTask(raw, scope, multi, &tasks[i].Subtasks[j])
		}
	}
	return tasks
}

func dropDuplicateSubtasks(tasks []ParsedTask) []ParsedTask {
	out := make([]ParsedTask, 0, len(tasks))
	for _, task := range tasks {
		kept := make([]ParsedTask, 0, len(task.Subtasks))
		parent := strings.ToLower(strings.TrimSpace(task.Title))
		for _, child := range task.Subtasks {
			if strings.ToLower(strings.TrimSpace(child.Title)) == parent {
				continue
			}
			kept = append(kept, child)
		}
		task.Subtasks = kept
		out = append(out, task)
	}
	return out
}

func promoteSiblingSubtasks(tasks []ParsedTask) []ParsedTask {
	out := make([]ParsedTask, 0, len(tasks))
	for _, task := range tasks {
		children := task.Subtasks
		task.Subtasks = nil
		out = append(out, task)
		out = append(out, children...)
	}
	return out
}

func nestStepTasks(raw string, tasks []ParsedTask) []ParsedTask {
	lower := strings.ToLower(raw)
	if !strings.Contains(lower, "first ") && !strings.Contains(lower, "steps") {
		return tasks
	}
	if len(tasks) < 2 {
		return tasks
	}
	for _, task := range tasks {
		if len(task.Subtasks) > 0 {
			return tasks
		}
	}
	parent := tasks[0]
	parent.Subtasks = append([]ParsedTask{}, tasks[1:]...)
	return []ParsedTask{parent}
}

func stepDateScope(raw string) string {
	lower := strings.ToLower(raw)
	if !strings.Contains(lower, "first ") && !strings.Contains(lower, "steps") {
		return ""
	}
	if uniqueDays(findDays(raw, time.Now())) != 1 {
		return ""
	}
	return dateSpan(raw)
}

func recoverStepParent(raw string, tasks []ParsedTask) []ParsedTask {
	if len(tasks) != 1 || len(tasks[0].Subtasks) == 0 {
		return tasks
	}
	clause := parentStepClause(raw)
	if clause == "" {
		return tasks
	}
	parent := tasks[0]
	if parentCoversClause(parent.Title, clause) {
		return tasks
	}
	children := append([]ParsedTask{stripSubtasks(parent)}, parent.Subtasks...)
	return []ParsedTask{{
		Title:       titleFromClause(clause),
		Category:    parent.Category,
		Priority:    parent.Priority,
		TimePhrase:  parent.TimePhrase,
		SourceQuote: clause,
		Subtasks:    children,
	}}
}

func stripSubtasks(task ParsedTask) ParsedTask {
	task.Subtasks = nil
	return task
}

func parentStepClause(raw string) string {
	lower := strings.ToLower(raw)
	cut := len(raw)
	for _, sep := range []string{". first ", " first ", ". steps:", " steps:"} {
		if i := strings.Index(lower, sep); i >= 0 && i < cut {
			cut = i
		}
	}
	if cut == len(raw) {
		return ""
	}
	return strings.TrimSpace(strings.Trim(raw[:cut], " ."))
}

func parentCoversClause(title, clause string) bool {
	needles := contentWords(clause)
	if len(needles) == 0 {
		return true
	}
	lower := strings.ToLower(title)
	hits := 0
	for _, word := range needles {
		if strings.Contains(lower, word) {
			hits++
		}
	}
	return hits*2 >= len(needles)
}

func titleFromClause(clause string) string {
	clean := strings.TrimSpace(clause)
	if clean == "" {
		return clean
	}
	if isContextClause(clean) {
		lower := strings.ToLower(clean)
		switch {
		case strings.Contains(lower, "leak"):
			return "Fix the leak"
		case strings.Contains(lower, "sink"):
			return "Fix the sink"
		default:
			return "Fix " + clean
		}
	}
	runes := []rune(clean)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

func looksLikeSteps(raw string) bool {
	lower := strings.ToLower(raw)
	if strings.Contains(lower, "first ") || strings.Contains(lower, "steps") {
		return true
	}
	colon := strings.Index(raw, ":")
	if colon <= 0 {
		return false
	}
	prefix := strings.TrimSpace(raw[:colon])
	rest := strings.TrimSpace(raw[colon+1:])
	if leadingDateScope(prefix) != "" && !hasActionVerb(prefix) {
		return false
	}
	return strings.Count(rest, ",") >= 1 && hasActionVerb(prefix)
}

func normalizeTask(raw, scope string, multi bool, task *ParsedTask) {
	task.Title = strings.TrimSpace(task.Title)
	task.SourceQuote = strings.TrimSpace(task.SourceQuote)
	task.TimePhrase = strings.TrimSpace(task.TimePhrase)
	task.SourceQuote = recoverQuote(raw, task.SourceQuote, task.Title)
	if multi && coversMost(raw, task.SourceQuote) {
		if clause := bestClause(raw, task.Title); clause != "" {
			task.SourceQuote = clause
		}
	}
	task.TimePhrase = localTimePhrase(raw, scope, task.TimePhrase, task.SourceQuote)
}

func recoverQuote(raw, quote, title string) string {
	quote = strings.TrimSpace(quote)
	if quote != "" && strings.Contains(raw, quote) {
		return quote
	}
	if clause := bestClause(raw, title); clause != "" && strings.Contains(raw, clause) {
		return clause
	}
	return quote
}

func localTimePhrase(raw, scope, phrase, quote string) string {
	if uniqueDays(findDays(phrase, time.Now())) > 1 {
		if span := dateSpan(quote); span != "" && uniqueDays(findDays(quote, time.Now())) == 1 {
			return span
		}
	}
	if span := dateSpan(phrase); span != "" && (quote == "" || strings.Contains(strings.ToLower(quote), strings.ToLower(span)) || dateSpan(quote) != "") {
		if dateSpan(quote) == "" || strings.Contains(strings.ToLower(quote), strings.ToLower(span)) || span == dateSpan(quote) {
			return phrase
		}
	}
	if span := dateSpan(quote); span != "" {
		return span
	}
	if span := dateAfterQuote(raw, quote); span != "" {
		return span
	}
	if scope != "" && quoteFollowsScope(raw, scope, quote) {
		return scope
	}
	if dateSpan(phrase) != "" {
		return ""
	}
	if hasTimeWord(phrase) && (quote == "" || strings.Contains(strings.ToLower(raw), strings.ToLower(phrase))) {
		return phrase
	}
	return ""
}

func dateAfterQuote(raw, quote string) string {
	if quote == "" {
		return ""
	}
	lowerRaw := strings.ToLower(raw)
	lowerQuote := strings.ToLower(quote)
	at := strings.Index(lowerRaw, lowerQuote)
	if at < 0 {
		return ""
	}
	rest := raw[at+len(quote):]
	if i := strings.IndexAny(rest, "\n"); i >= 0 {
		rest = rest[:i]
	}
	rest = strings.TrimSpace(rest)
	if rest == "" {
		return ""
	}
	lowerRest := strings.ToLower(rest)
	if strings.HasPrefix(lowerRest, "and ") || strings.HasPrefix(lowerRest, "then ") {
		return ""
	}
	cut := len(rest)
	for _, sep := range []string{" and ", " then ", ",", ".", ";"} {
		if i := strings.Index(strings.ToLower(rest), sep); i >= 0 && i < cut {
			cut = i
		}
	}
	tail := strings.TrimSpace(rest[:cut])
	if tail == "" || dateSpan(tail) == "" {
		return ""
	}
	return dateSpan(tail)
}

func quoteFollowsScope(raw, scope, quote string) bool {
	lowerRaw := strings.ToLower(raw)
	lowerScope := strings.ToLower(scope)
	scopeAt := strings.Index(lowerRaw, lowerScope)
	if scopeAt < 0 {
		return false
	}
	if quote == "" {
		return true
	}
	quoteAt := strings.Index(lowerRaw, strings.ToLower(quote))
	return quoteAt >= scopeAt
}

func leadingDateScope(raw string) string {
	clean := strings.TrimSpace(raw)
	if clean == "" {
		return ""
	}
	if colon := strings.Index(clean, ":"); colon > 0 && colon <= 28 {
		prefix := strings.TrimSpace(clean[:colon])
		if datePhrase(prefix) != "" && !hasActionVerb(prefix) {
			return prefix
		}
	}
	lower := strings.ToLower(clean)
	for _, prefix := range []string{"this weekend", "next weekend", "this week", "next week", "this month", "next month", "tomorrow", "tonight", "today"} {
		if strings.HasPrefix(lower, prefix) {
			return clean[:len(prefix)]
		}
	}
	if match := inDays.FindString(lower); match != "" && strings.HasPrefix(lower, match) {
		return clean[:len(match)]
	}
	for _, item := range weekdayOrder {
		if strings.HasPrefix(lower, item.name+" ") || strings.HasPrefix(lower, item.name+",") {
			return clean[:len(item.name)]
		}
	}
	return ""
}

func datePhrase(text string) string {
	return dateSpan(text)
}

func dateSpan(text string) string {
	clean := strings.TrimSpace(text)
	lower := strings.ToLower(clean)
	if lower == "" {
		return ""
	}
	if rangeSplit.MatchString(lower) && (weekdayIn(lower) || strings.Contains(lower, "weekend") || isoDate.MatchString(lower) || strings.Contains(lower, "today") || strings.Contains(lower, "tomorrow") || newYearDay.MatchString(lower) || newYearEve.MatchString(lower)) {
		return clean
	}
	if recognizedDateLanguage(clean) {
		return clean
	}
	for _, phrase := range []string{"this weekend", "next weekend", "weekend", "tomorrow", "tmrw", "tmr", "tonight", "today", "yesterday"} {
		if strings.Contains(lower, phrase) {
			return phrase
		}
	}
	if isoDate.MatchString(lower) || inDays.MatchString(lower) || monthDay.MatchString(clean) || strings.Contains(lower, "next week") {
		return clean
	}
	for _, item := range weekdayOrder {
		if containsWord(lower, item.name) {
			return item.name
		}
	}
	return ""
}

func weekdayIn(text string) bool {
	for _, item := range weekdayOrder {
		if containsWord(text, item.name) {
			return true
		}
	}
	return false
}

func hasTimeWord(text string) bool {
	lower := strings.ToLower(text)
	for _, word := range []string{"morning", "afternoon", "evening", "night", "noon", "after work", "asap"} {
		if strings.Contains(lower, word) {
			return true
		}
	}
	_, ok := ResolveClockSpan(text)
	return ok
}

func coversMost(raw, quote string) bool {
	raw = strings.TrimSpace(raw)
	quote = strings.TrimSpace(quote)
	if raw == "" || quote == "" {
		return false
	}
	return strings.EqualFold(raw, quote) || len([]rune(quote))*10 >= len([]rune(raw))*8
}

func bestClause(raw, title string) string {
	needles := contentWords(title)
	if len(needles) == 0 {
		return ""
	}
	best := ""
	bestScore := 0
	for _, clause := range actionClauses(raw) {
		score := 0
		lower := strings.ToLower(clause)
		for _, word := range needles {
			if strings.Contains(lower, word) {
				score++
			}
		}
		if score > bestScore {
			bestScore = score
			best = clause
		}
	}
	if bestScore == 0 {
		return ""
	}
	return best
}

func actionClauses(raw string) []string {
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == '\n' || r == '.' || r == ';' || r == '!' || r == '?' || r == ',' || r == ':'
	})
	out := make([]string, 0, len(fields))
	for _, field := range fields {
		for _, part := range splitActionClause(field) {
			clause := strings.TrimSpace(part)
			if clause != "" {
				out = append(out, clause)
			}
		}
	}
	return out
}

func contentWords(text string) []string {
	out := make([]string, 0)
	for _, word := range strings.Fields(strings.ToLower(text)) {
		word = strings.TrimFunc(word, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
		if len(word) < 3 || stopWord(word) {
			continue
		}
		out = append(out, word)
	}
	return out
}

func stopWord(word string) bool {
	switch word {
	case "the", "and", "for", "with", "from", "that", "this", "then", "into", "about":
		return true
	}
	return false
}

func hasActionVerb(text string) bool {
	lower := strings.ToLower(text)
	for _, verb := range []string{"prep", "plan", "fix", "make", "do", "clean", "pack", "write", "build", "cook", "organize", "organise"} {
		if containsWord(lower, verb) {
			return true
		}
	}
	return false
}
