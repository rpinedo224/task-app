package llm

import (
	"strings"
	"time"
	"unicode"
)

func Normalize(raw string, tasks []ParsedTask) []ParsedTask {
	tasks = dropDuplicateSubtasks(tasks)
	switch {
	case looksLikeParentParts(raw):
		tasks = nestParentParts(raw, tasks)
		tasks = expandParentParts(raw, tasks)
		tasks = recoverParentParts(raw, tasks)
	case looksLikeIndependentSiblings(raw):
		tasks = promoteSiblingSubtasks(tasks)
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

func nestParentParts(raw string, tasks []ParsedTask) []ParsedTask {
	if !looksLikeParentParts(raw) || len(tasks) < 2 {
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

func expandParentParts(raw string, tasks []ParsedTask) []ParsedTask {
	parentClause, children := splitParentParts(raw)
	if parentClause == "" || len(children) < 2 {
		return tasks
	}
	if len(tasks) != 1 {
		return tasks
	}
	if len(tasks[0].Subtasks) >= len(children) {
		return tasks
	}
	parent := tasks[0]
	if !parentCoversClause(parent.Title, parentClause) && !parentTitleFits(parent.Title, parentClause) {
		parent.Title = titleFromClause(parentClause)
	}
	if strings.TrimSpace(parent.SourceQuote) == "" || !strings.Contains(raw, parent.SourceQuote) {
		parent.SourceQuote = parentClause
	}
	parent.Subtasks = make([]ParsedTask, 0, len(children))
	for _, child := range children {
		parent.Subtasks = append(parent.Subtasks, ParsedTask{
			Title:       childTitle(raw, parentClause, child),
			Category:    parent.Category,
			Priority:    parent.Priority,
			TimePhrase:  parent.TimePhrase,
			SourceQuote: child,
		})
	}
	return []ParsedTask{parent}
}

func stepDateScope(raw string) string {
	if !looksLikeParentParts(raw) {
		return ""
	}
	if uniqueDays(findDays(raw, time.Now())) != 1 {
		return ""
	}
	span := dateSpan(raw)
	if span != "" && len([]rune(span)) <= 32 {
		return span
	}
	lower := strings.ToLower(raw)
	for _, phrase := range []string{"tomorrow", "today", "tonight"} {
		if strings.Contains(lower, phrase) {
			return phrase
		}
	}
	return span
}

func recoverParentParts(raw string, tasks []ParsedTask) []ParsedTask {
	if len(tasks) != 1 || len(tasks[0].Subtasks) == 0 {
		return tasks
	}
	clause := parentPartsClause(raw)
	if clause == "" {
		return tasks
	}
	parent := tasks[0]
	if parentCoversClause(parent.Title, clause) || parentTitleFits(parent.Title, clause) {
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

func parentPartsClause(raw string) string {
	parent, _ := splitParentParts(raw)
	if parent != "" {
		return parent
	}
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

func parentTitleFits(title, clause string) bool {
	if !hasActionVerb(title) {
		return false
	}
	needles := contentWords(title)
	if len(needles) == 0 {
		return false
	}
	lower := strings.ToLower(clause)
	for _, word := range needles {
		if !strings.Contains(lower, word) {
			return false
		}
	}
	return true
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
	return looksLikeParentParts(raw)
}

func looksLikeParentParts(raw string) bool {
	lower := strings.ToLower(raw)
	if strings.Contains(lower, "first ") || strings.Contains(lower, "steps") {
		return true
	}
	parent, children := splitParentParts(raw)
	return parent != "" && len(children) >= 2
}

func looksLikeIndependentSiblings(raw string) bool {
	if looksLikeParentParts(raw) {
		return false
	}
	clean := strings.TrimSpace(raw)
	if clean == "" {
		return false
	}
	if strings.Contains(clean, "\n") {
		return true
	}
	lower := strings.ToLower(clean)
	return strings.Contains(lower, " and ") || strings.Contains(lower, " then ") || strings.Count(clean, ",") >= 1
}

func splitParentParts(raw string) (string, []string) {
	clean := strings.TrimSpace(raw)
	if clean == "" {
		return "", nil
	}
	if parent, children := splitBulletParts(clean); parent != "" {
		return parent, children
	}
	if parent, children := splitPurposeParts(clean); parent != "" {
		return parent, children
	}
	if parent, children := splitMarkerParts(clean, " including "); parent != "" {
		return parent, children
	}
	if parent, children := splitMarkerParts(clean, " include "); parent != "" {
		return parent, children
	}
	if parent, children := splitColonParts(clean); parent != "" {
		return parent, children
	}
	return splitSentenceParts(clean)
}

func splitBulletParts(raw string) (string, []string) {
	lines := splitLines(raw)
	if len(lines) < 3 {
		return "", nil
	}
	parent := strings.TrimSpace(strings.TrimRight(lines[0], ":"))
	if parent == "" || (!hasActionVerb(parent) && !strings.HasSuffix(strings.TrimSpace(lines[0]), ":")) {
		return "", nil
	}
	children := make([]string, 0, len(lines)-1)
	for _, line := range lines[1:] {
		if !isBulletLine(line) {
			return "", nil
		}
		child := strings.TrimSpace(strings.TrimLeft(line, "-*•0123456789.) "))
		if child == "" {
			return "", nil
		}
		children = append(children, child)
	}
	if len(children) < 2 {
		return "", nil
	}
	return parent, children
}

func isBulletLine(line string) bool {
	trim := strings.TrimSpace(line)
	if trim == "" {
		return false
	}
	if strings.HasPrefix(trim, "-") || strings.HasPrefix(trim, "*") || strings.HasPrefix(trim, "•") {
		return true
	}
	i := 0
	for i < len(trim) && trim[i] >= '0' && trim[i] <= '9' {
		i++
	}
	return i > 0 && i < len(trim) && (trim[i] == '.' || trim[i] == ')')
}

func splitColonParts(raw string) (string, []string) {
	colon := strings.Index(raw, ":")
	if colon <= 0 {
		return "", nil
	}
	prefix := strings.TrimSpace(raw[:colon])
	rest := strings.TrimSpace(raw[colon+1:])
	if prefix == "" || rest == "" {
		return "", nil
	}
	if leadingDateScope(prefix) != "" && !hasActionVerb(prefix) {
		return "", nil
	}
	if !hasActionVerb(prefix) && !strings.Contains(strings.ToLower(prefix), "ready") {
		return "", nil
	}
	children := splitPartList(rest)
	if len(children) < 2 {
		return "", nil
	}
	return prefix, children
}

func splitPurposeParts(raw string) (string, []string) {
	lower := strings.ToLower(raw)
	markers := []struct {
		text string
		verb string
	}{
		{" to discuss ", "discuss"},
		{" to cover ", "cover"},
		{" to review ", "review"},
		{" to talk about ", "discuss"},
		{" about ", "discuss"},
	}
	for _, marker := range markers {
		at := strings.Index(lower, marker.text)
		if at <= 0 {
			continue
		}
		parent := cleanParentClause(strings.TrimSpace(raw[:at]))
		rest := strings.TrimSpace(raw[at+len(marker.text):])
		if parent == "" || rest == "" || !hasActionVerb(parent) {
			continue
		}
		children := splitPartList(rest)
		if len(children) < 2 {
			continue
		}
		return parent, children
	}
	return "", nil
}

func cleanParentClause(parent string) string {
	clean := strings.TrimSpace(parent)
	lower := strings.ToLower(clean)
	for _, prefix := range []string{"i want to ", "i need to ", "i have to ", "need to ", "have to ", "please "} {
		if strings.HasPrefix(lower, prefix) {
			return strings.TrimSpace(clean[len(prefix):])
		}
	}
	return clean
}

func splitMarkerParts(raw, marker string) (string, []string) {
	lower := strings.ToLower(raw)
	at := strings.Index(lower, marker)
	if at <= 0 {
		return "", nil
	}
	parent := strings.TrimSpace(raw[:at])
	rest := strings.TrimSpace(raw[at+len(marker):])
	if parent == "" || rest == "" || !hasActionVerb(parent) {
		return "", nil
	}
	children := splitPartList(rest)
	if len(children) < 2 {
		return "", nil
	}
	return parent, children
}

func splitSentenceParts(raw string) (string, []string) {
	cut := -1
	for _, sep := range []string{". ", ".\n", "! ", "? "} {
		if i := strings.Index(raw, sep); i > 0 && (cut < 0 || i < cut) {
			cut = i
		}
	}
	if cut <= 0 {
		return "", nil
	}
	parent := strings.TrimSpace(raw[:cut])
	rest := strings.TrimSpace(raw[cut+1:])
	if parent == "" || rest == "" || !hasActionVerb(parent) {
		return "", nil
	}
	lowerRest := strings.ToLower(rest)
	if !strings.Contains(rest, ",") && !strings.Contains(lowerRest, " and ") && !strings.Contains(lowerRest, " then ") {
		return "", nil
	}
	children := splitPartList(rest)
	if len(children) < 2 {
		return "", nil
	}
	return parent, children
}

func splitPartList(rest string) []string {
	clean := strings.TrimSpace(rest)
	if clean == "" {
		return nil
	}
	normalized := strings.ReplaceAll(clean, " then ", ", ")
	normalized = strings.ReplaceAll(normalized, " and ", ", ")
	parts := strings.Split(normalized, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		child := strings.TrimSpace(strings.Trim(part, " .;"))
		if strings.HasPrefix(strings.ToLower(child), "and ") {
			child = strings.TrimSpace(child[4:])
		}
		if child == "" {
			continue
		}
		if idx := strings.Index(strings.ToLower(clean), strings.ToLower(child)); idx >= 0 {
			child = strings.TrimSpace(clean[idx : idx+len(child)])
		}
		out = append(out, child)
	}
	return out
}

func childTitle(raw, parent, child string) string {
	clean := strings.TrimSpace(child)
	if clean == "" {
		return clean
	}
	if startsWithVerb(clean) {
		return titleFromClause(clean)
	}
	if verb := purposeVerb(raw); verb != "" {
		return titleFromClause(verb + " " + clean)
	}
	verb := firstVerb(parent)
	if verb == "" {
		verb = "Do"
	}
	return titleFromClause(verb + " " + clean)
}

func purposeVerb(raw string) string {
	lower := strings.ToLower(raw)
	switch {
	case strings.Contains(lower, " to discuss ") || strings.Contains(lower, " to talk about ") || strings.Contains(lower, " about "):
		return "Discuss"
	case strings.Contains(lower, " to cover "):
		return "Cover"
	case strings.Contains(lower, " to review "):
		return "Review"
	default:
		return ""
	}
}

func startsWithVerb(text string) bool {
	fields := strings.Fields(strings.ToLower(text))
	if len(fields) == 0 {
		return false
	}
	return isActionVerb(fields[0])
}

func firstVerb(text string) string {
	for _, word := range strings.Fields(text) {
		clean := strings.TrimFunc(word, func(r rune) bool { return !unicode.IsLetter(r) })
		if isActionVerb(strings.ToLower(clean)) {
			return titleFromClause(clean)
		}
	}
	return ""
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
	for _, verb := range actionVerbs() {
		if containsWord(lower, verb) {
			return true
		}
	}
	return false
}

func isActionVerb(word string) bool {
	for _, verb := range actionVerbs() {
		if word == verb {
			return true
		}
	}
	return false
}

func actionVerbs() []string {
	return []string{
		"prep", "prepare", "plan", "fix", "make", "do", "clean", "pack", "write", "build", "cook",
		"organize", "organise", "host", "ship", "launch", "renew", "get", "book", "buy", "finish",
		"start", "handle", "sort", "print", "pick", "charge", "wipe", "mop", "call", "email",
		"send", "check", "oil", "shut", "mail", "file", "pay", "order", "wash", "fold",
		"discuss", "cover", "review", "talk", "meet", "open",
	}
}
