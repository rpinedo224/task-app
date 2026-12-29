package llm

import (
	"context"
	"testing"
)

func TestSwitchParserStartsOnStubAndCanSwap(t *testing.T) {
	parser := NewSwitchParser(StubParser{})
	got, err := parser.ParseCapture(context.Background(), ParseRequest{Raw: "buy milk"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Tasks) != 1 || got.Tasks[0].Title != "buy milk" {
		t.Fatalf("stub = %#v", got)
	}
	parser.Set(StubParser{})
}
