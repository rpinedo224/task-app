package llm

import (
	"context"
	"testing"
	"time"
)

func TestStubParserUsesTrimmedTitle(t *testing.T) {
	parsed, err := StubParser{}.ParseCapture(context.Background(), ParseRequest{Raw: "  buy milk  ", Granularity: "normal"})
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed.Tasks) != 1 || parsed.Tasks[0].Title != "buy milk" || parsed.Tasks[0].Category != "Inbox" || parsed.Tasks[0].Priority != "normal" {
		t.Fatalf("parsed = %#v", parsed)
	}
}

func TestStubParserSplitsBrainDump(t *testing.T) {
	parsed, err := StubParser{}.ParseCapture(context.Background(), ParseRequest{
		Raw:         "buy milk\ncall mom\n",
		Granularity: "normal",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed.Tasks) != 2 || parsed.Tasks[0].Title != "buy milk" || parsed.Tasks[1].Title != "call mom" {
		t.Fatalf("parsed = %#v", parsed)
	}
}

func TestStubParserCoarseKeepsOneTask(t *testing.T) {
	parsed, err := StubParser{}.ParseCapture(context.Background(), ParseRequest{
		Raw:         "buy milk\ncall mom",
		Granularity: "coarse",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed.Tasks) != 1 || parsed.Tasks[0].Title != "buy milk\ncall mom" {
		t.Fatalf("parsed = %#v", parsed)
	}
}

func TestValidateExtracted(t *testing.T) {
	if err := ValidateExtracted(nil); err == nil {
		t.Fatal("expected missing tasks to fail")
	}
	if err := ValidateExtracted([]ParsedTask{{Title: "", Priority: "normal"}}); err == nil {
		t.Fatal("expected empty title to fail")
	}
	if err := ValidateExtracted([]ParsedTask{{Title: "x", Priority: "urgent"}}); err == nil {
		t.Fatal("expected invalid priority to fail")
	}
	parsed := []ParsedTask{{Title: "x", Priority: "high"}}
	if err := ValidateExtracted(parsed); err != nil {
		t.Fatal(err)
	}
	if parsed[0].Category != "Inbox" {
		t.Fatalf("category = %q", parsed[0].Category)
	}
}

func TestBackoffCapsAtOneMinute(t *testing.T) {
	if got := backoff(0); got.Seconds() != 1 {
		t.Fatalf("backoff(0) = %s", got)
	}
	if got := backoff(8); got.Minutes() != 1 {
		t.Fatalf("backoff(8) = %s", got)
	}
}

func TestResolveDueAtTomorrow(t *testing.T) {
	now := time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC)
	due, err := ResolveDueAt("tomorrow at 3pm", now)
	if err != nil {
		t.Fatal(err)
	}
	if due == nil || *due != "2026-12-26" {
		t.Fatalf("due = %#v", due)
	}
}

func TestVerifyAllowsCoveredShoppingList(t *testing.T) {
	err := Verify("live31 need milk eggs and bread from the store", []ParsedTask{{
		Title: "Buy milk, eggs, and bread", Category: "Inbox", Priority: "normal", SourceQuote: "need milk eggs and bread from the store",
	}})
	if err != nil {
		t.Fatal(err)
	}
}

func TestVerifyAllowsDroppedContext(t *testing.T) {
	err := Verify("the kitchen is a mess. unload the dishwasher and wipe the counters", []ParsedTask{
		{Title: "Unload the dishwasher", Category: "Inbox", Priority: "normal", SourceQuote: "unload the dishwasher"},
		{Title: "Wipe the counters", Category: "Inbox", Priority: "normal", SourceQuote: "wipe the counters"},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestVerifyRejectsMissingQuote(t *testing.T) {
	err := Verify("buy milk", []ParsedTask{{
		Title: "Buy milk", Category: "Inbox", Priority: "normal", SourceQuote: "call mom",
	}})
	if err == nil {
		t.Fatal("expected missing quote to fail")
	}
}

func TestDecodeModelOutputRejectsUnknownFields(t *testing.T) {
	if _, err := DecodeModelOutput(`{"tasks":[],"extra":true}`); err == nil {
		t.Fatal("expected unknown field to fail")
	}
}
