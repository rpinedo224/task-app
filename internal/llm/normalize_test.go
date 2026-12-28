package llm

import "testing"

func TestNormalizePromotesSiblingActions(t *testing.T) {
	raw := "buy milk tomorrow and call the pharmacy"
	got := Normalize(raw, []ParsedTask{{
		Title:       "Buy milk",
		Category:    "Inbox",
		Priority:    "normal",
		TimePhrase:  "tomorrow",
		SourceQuote: raw,
		Subtasks: []ParsedTask{{
			Title:       "Call the pharmacy",
			Category:    "Inbox",
			Priority:    "normal",
			TimePhrase:  "tomorrow",
			SourceQuote: raw,
		}},
	}})
	if len(got) != 2 || len(got[0].Subtasks) != 0 {
		t.Fatalf("got %#v", got)
	}
	if got[0].TimePhrase != "tomorrow" {
		t.Fatalf("milk phrase = %q", got[0].TimePhrase)
	}
	if got[1].TimePhrase != "" {
		t.Fatalf("pharmacy phrase = %q", got[1].TimePhrase)
	}
}

func TestNormalizeKeepsParentSteps(t *testing.T) {
	raw := "fix the bike. first check the tire pressure then oil the chain"
	got := Normalize(raw, []ParsedTask{{
		Title:       "Fix bike",
		SourceQuote: "fix the bike.",
		Subtasks: []ParsedTask{
			{Title: "Check tire pressure", SourceQuote: "first check the tire pressure"},
			{Title: "Oil chain", SourceQuote: "then oil the chain"},
		},
	}})
	if len(got) != 1 || len(got[0].Subtasks) != 2 {
		t.Fatalf("got %#v", got)
	}
}

func TestNormalizeDropsDuplicateMicroChild(t *testing.T) {
	got := Normalize("launch the newsletter", []ParsedTask{{
		Title:       "Launch newsletter",
		SourceQuote: "launch the newsletter",
		Subtasks: []ParsedTask{{
			Title:       "Launch newsletter",
			SourceQuote: "launch the newsletter",
		}},
	}})
	if len(got) != 1 || len(got[0].Subtasks) != 0 {
		t.Fatalf("got %#v", got)
	}
}

func TestNormalizeInheritsLeadingDate(t *testing.T) {
	raw := "tomorrow: gym in the morning, groceries after work"
	got := Normalize(raw, []ParsedTask{
		{Title: "Go to gym", TimePhrase: "tomorrow morning", SourceQuote: "tomorrow: gym in the morning"},
		{Title: "Buy groceries", TimePhrase: "after work", SourceQuote: "groceries after work"},
	})
	if got[1].TimePhrase != "tomorrow" {
		t.Fatalf("groceries phrase = %q", got[1].TimePhrase)
	}
}

func TestNormalizeKeepsDateRange(t *testing.T) {
	got := Normalize("paint Monday through Wednesday", []ParsedTask{{
		Title:       "Paint Monday through Wednesday",
		SourceQuote: "paint Monday through Wednesday",
	}})
	if got[0].TimePhrase != "Monday through Wednesday" && got[0].TimePhrase != "paint Monday through Wednesday" {
		t.Fatalf("phrase = %q", got[0].TimePhrase)
	}
}

func TestNormalizeClearsFakeTimePhrase(t *testing.T) {
	got := Normalize("buy oat milk", []ParsedTask{{
		Title:       "Buy oat milk",
		TimePhrase:  "N/A",
		SourceQuote: "buy oat milk",
	}})
	if got[0].TimePhrase != "" {
		t.Fatalf("phrase = %q", got[0].TimePhrase)
	}
}
