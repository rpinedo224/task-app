package llm

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestFewShotQuotesAreVerbatim(t *testing.T) {
	messages := FewShotMessages()
	if len(messages)%2 != 0 {
		t.Fatalf("few-shot pairs = %d", len(messages))
	}
	for i := 0; i < len(messages); i += 2 {
		user := messages[i]
		assistant := messages[i+1]
		if user.Role != "user" || assistant.Role != "assistant" {
			t.Fatalf("pair %d roles = %s %s", i/2, user.Role, assistant.Role)
		}
		raw := user.Content
		if idx := strings.LastIndex(raw, "text:\n"); idx >= 0 {
			raw = raw[idx+len("text:\n"):]
		}
		out, err := DecodeModelOutput(assistant.Content)
		if err != nil {
			t.Fatalf("example %d json: %v", i/2, err)
		}
		if err := Verify(raw, out.Tasks); err != nil {
			t.Fatalf("example %d verify: %v", i/2, err)
		}
	}
}

func TestPipelineLearnsFromLiveFailures(t *testing.T) {
	now := time.Date(2026, 12, 27, 9, 0, 0, 0, time.Local)
	cases := []struct {
		name      string
		raw       string
		model     []ParsedTask
		wantTitle []string
		wantStart []string
		wantEnd   []string
		siblings  bool
		subtasks  bool
	}{
		{
			name: "venting context can be omitted",
			raw:  "the kitchen is a mess. unload the dishwasher and wipe the counters",
			model: []ParsedTask{
				{Title: "Unload the dishwasher", Category: "Inbox", Priority: "normal", SourceQuote: "unload the dishwasher"},
				{Title: "Wipe the counters", Category: "Inbox", Priority: "normal", SourceQuote: "wipe the counters"},
			},
			wantTitle: []string{"Unload the dishwasher", "Wipe the counters"},
			siblings:  true,
		},
		{
			name: "invented shopping quotes recover",
			raw:  "need milk eggs and bread from the store",
			model: []ParsedTask{
				{Title: "Get milk", Category: "Inbox", Priority: "normal", SourceQuote: "need milk"},
				{Title: "Get eggs", Category: "Inbox", Priority: "normal", SourceQuote: "need eggs"},
				{Title: "Get bread", Category: "Inbox", Priority: "normal", SourceQuote: "need bread"},
			},
			wantTitle: []string{"Get milk", "Get eggs", "Get bread"},
		},
		{
			name: "model titles are kept",
			raw:  "dont forget to water the plants",
			model: []ParsedTask{
				{Title: "Water the plants", Category: "Inbox", Priority: "normal", SourceQuote: "dont forget to water the plants"},
			},
			wantTitle: []string{"Water the plants"},
		},
		{
			name: "step quotes do not rewrite titles",
			raw:  "fix the bike. first check the tire pressure then oil the chain",
			model: []ParsedTask{{
				Title: "Fix the bike", Category: "Inbox", Priority: "normal", SourceQuote: "fix the bike",
				Subtasks: []ParsedTask{
					{Title: "Check tire pressure", Category: "Inbox", Priority: "normal", SourceQuote: "first check the tire pressure"},
					{Title: "Oil the chain", Category: "Inbox", Priority: "normal", SourceQuote: "then oil the chain"},
				},
			}},
			wantTitle: []string{"Fix the bike"},
			subtasks:  true,
		},
		{
			name: "sibling actions stay siblings",
			raw:  "buy milk tomorrow and call the pharmacy",
			model: []ParsedTask{{
				Title: "Buy milk", Category: "Inbox", Priority: "normal", TimePhrase: "tomorrow", SourceQuote: "buy milk tomorrow and call the pharmacy",
				Subtasks: []ParsedTask{{
					Title: "Call the pharmacy", Category: "Inbox", Priority: "normal", TimePhrase: "tomorrow", SourceQuote: "buy milk tomorrow and call the pharmacy",
				}},
			}},
			wantTitle: []string{"Buy milk", "Call the pharmacy"},
			wantStart: []string{"2026-12-28", "2026-12-27"},
			siblings:  true,
		},
		{
			name: "leading date applies to later actions",
			raw:  "tomorrow: gym in the morning, groceries after work",
			model: []ParsedTask{
				{Title: "Go to the gym", Category: "Inbox", Priority: "normal", TimePhrase: "tomorrow", SourceQuote: "gym in the morning"},
				{Title: "Buy groceries", Category: "Inbox", Priority: "normal", TimePhrase: "after work", SourceQuote: "groceries after work"},
			},
			wantTitle: []string{"Go to the gym", "Buy groceries"},
			wantStart: []string{"2026-12-28", "2026-12-28"},
			siblings:  true,
		},
		{
			name: "dated first-then steps inherit the parent day",
			raw:  "fix the leak tomorrow. first shut off the water then call a plumber",
			model: []ParsedTask{
				{Title: "Fix the leak", Category: "Inbox", Priority: "normal", TimePhrase: "tomorrow", SourceQuote: "fix the leak tomorrow"},
				{Title: "Shut off the water", Category: "Inbox", Priority: "normal", SourceQuote: "shut off the water"},
				{Title: "Call a plumber", Category: "Inbox", Priority: "normal", SourceQuote: "call a plumber"},
			},
			wantTitle: []string{"Fix the leak"},
			wantStart: []string{"2026-12-28"},
			subtasks:  true,
		},
		{
			name: "mixed weekday phrase uses the quote day",
			raw:  "pick up cake Saturday and drop it off Sunday",
			model: []ParsedTask{
				{Title: "Pick up cake", Category: "Inbox", Priority: "normal", TimePhrase: "saturday", SourceQuote: "pick up cake Saturday"},
				{Title: "Drop off cake", Category: "Inbox", Priority: "normal", TimePhrase: "Saturday and Sunday", SourceQuote: "drop it off Sunday"},
			},
			wantTitle: []string{"Pick up cake", "Drop off cake"},
			wantStart: []string{"2027-01-02", "2026-12-27"},
			siblings:  true,
		},
		{
			name: "leading month date does not fail coverage",
			raw:  "January 4: send invoices and update the books",
			model: []ParsedTask{
				{Title: "Send invoices", Category: "Inbox", Priority: "normal", TimePhrase: "January 4", SourceQuote: "send invoices"},
				{Title: "Update the books", Category: "Inbox", Priority: "normal", TimePhrase: "January 4", SourceQuote: "update the books"},
			},
			wantTitle: []string{"Send invoices", "Update the books"},
			wantStart: []string{"2027-01-04", "2027-01-04"},
			siblings:  true,
		},
		{
			name: "by new year spans today through new year",
			raw:  "Answer this emails by new year",
			model: []ParsedTask{
				{Title: "Answer emails", Category: "Inbox", Priority: "normal", SourceQuote: "Answer this emails by new year"},
			},
			wantTitle: []string{"Answer emails"},
			wantStart: []string{"2026-12-27"},
			wantEnd:   []string{"2027-01-01"},
		},
		{
			name: "leading in-days scope covers sibling tasks",
			raw:  "in 2 days water the plants and feed the cat",
			model: []ParsedTask{
				{Title: "Water the plants", Category: "Inbox", Priority: "normal", TimePhrase: "in 2 days", SourceQuote: "water the plants"},
				{Title: "Feed the cat", Category: "Inbox", Priority: "normal", TimePhrase: "in 2 days", SourceQuote: "feed the cat"},
			},
			wantTitle: []string{"Water the plants", "Feed the cat"},
			wantStart: []string{"2026-12-29", "2026-12-29"},
			siblings:  true,
		},
		{
			name: "later line date stays on its own task",
			raw:  "TODO: finish slides tonight\nemail them to Jordan\nprint 3 copies tomorrow",
			model: []ParsedTask{
				{Title: "Finish slides", Category: "Inbox", Priority: "normal", TimePhrase: "tonight", SourceQuote: "finish slides tonight"},
				{Title: "Email them to Jordan", Category: "Inbox", Priority: "normal", TimePhrase: "tomorrow", SourceQuote: "email them to Jordan"},
				{Title: "Print 3 copies", Category: "Inbox", Priority: "normal", TimePhrase: "tomorrow", SourceQuote: "print 3 copies tomorrow"},
			},
			wantTitle: []string{"Finish slides", "Email them to Jordan", "Print 3 copies"},
			wantStart: []string{"2026-12-27", "2026-12-27", "2026-12-28"},
			siblings:  true,
		},
		{
			name: "quote recovers a trailing tomorrow",
			raw:  "buy oat milk and call mom tomorrow",
			model: []ParsedTask{
				{Title: "Buy oat milk", Category: "Inbox", Priority: "normal", SourceQuote: "buy oat milk"},
				{Title: "Call mom", Category: "Inbox", Priority: "normal", SourceQuote: "call mom"},
			},
			wantTitle: []string{"Buy oat milk", "Call mom"},
			wantStart: []string{"2026-12-27", "2026-12-28"},
			siblings:  true,
		},
		{
			name: "single task keeps a dropped weekday",
			raw:  "this Saturday clean the garage",
			model: []ParsedTask{
				{Title: "Clean the garage", Category: "Inbox", Priority: "normal", SourceQuote: "clean the garage"},
			},
			wantTitle: []string{"Clean the garage"},
			wantStart: []string{"2027-01-02"},
		},
		{
			name: "missing step parent is restored",
			raw:  "renew passport. first get photos then mail the form",
			model: []ParsedTask{{
				Title: "Get photos", Category: "Inbox", Priority: "normal", SourceQuote: "renew passport",
				Subtasks: []ParsedTask{
					{Title: "Mail the form", Category: "Inbox", Priority: "normal", SourceQuote: "mail the form"},
				},
			}},
			wantTitle: []string{"Renew passport"},
			subtasks:  true,
		},
		{
			name: "parent steps stay nested",
			raw:  "fix the bike. first check the tire pressure then oil the chain",
			model: []ParsedTask{{
				Title: "Fix the bike", Category: "Inbox", Priority: "normal", SourceQuote: "fix the bike",
				Subtasks: []ParsedTask{
					{Title: "Check tire pressure", Category: "Inbox", Priority: "normal", SourceQuote: "check the tire pressure"},
					{Title: "Oil the chain", Category: "Inbox", Priority: "normal", SourceQuote: "oil the chain"},
				},
			}},
			wantTitle: []string{"Fix the bike"},
			subtasks:  true,
		},
	}

	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			tasks := Normalize(item.raw, item.model)
			if err := ResolveTasks(tasks, now); err != nil {
				t.Fatal(err)
			}
			if err := Verify(item.raw, tasks); err != nil {
				t.Fatal(err)
			}
			if item.siblings {
				for _, task := range tasks {
					if len(task.Subtasks) != 0 {
						t.Fatalf("nested subtasks: %#v", tasks)
					}
				}
			}
			if item.subtasks {
				if len(tasks) != 1 || len(tasks[0].Subtasks) == 0 {
					t.Fatalf("expected subtasks: %#v", tasks)
				}
				for _, child := range tasks[0].Subtasks {
					if child.Title == "" || strings.HasPrefix(strings.ToLower(child.Title), "first ") || strings.HasPrefix(strings.ToLower(child.Title), "then ") {
						t.Fatalf("subtask title rewritten: %#v", child)
					}
				}
			}
			if len(item.wantTitle) > 0 {
				if len(tasks) < len(item.wantTitle) {
					t.Fatalf("tasks = %#v", tasks)
				}
				for i, title := range item.wantTitle {
					if tasks[i].Title != title {
						t.Fatalf("title[%d] = %q want %q", i, tasks[i].Title, title)
					}
				}
			}
			for i, start := range item.wantStart {
				if tasks[i].StartsAt == nil || *tasks[i].StartsAt != start {
					got, _ := json.Marshal(tasks[i])
					t.Fatalf("start[%d] = %s want %s (%s)", i, deref(tasks[i].StartsAt), start, got)
				}
			}
			for i, end := range item.wantEnd {
				if tasks[i].DueAt == nil || *tasks[i].DueAt != end {
					got, _ := json.Marshal(tasks[i])
					t.Fatalf("end[%d] = %s want %s (%s)", i, deref(tasks[i].DueAt), end, got)
				}
			}
		})
	}
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
