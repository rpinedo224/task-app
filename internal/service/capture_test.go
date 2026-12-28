package service

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"task-app/internal/store"
)

func TestCaptureValidationAndSnapshot(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "task-app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	snap := filepath.Join(dir, "widget-snapshot.json")
	if _, err := Capture(context.Background(), st, snap, "   "); err == nil {
		t.Fatal("expected empty input to fail")
	}
	if _, err := Capture(context.Background(), st, snap, strings.Repeat("a", 4001)); err == nil {
		t.Fatal("expected overlong input to fail")
	}
	capture, err := Capture(context.Background(), st, snap, "  call dentist  ")
	if err != nil {
		t.Fatal(err)
	}
	if capture.RawText != "call dentist" || capture.Granularity != "normal" || capture.AiStatus != "pending" {
		t.Fatalf("capture = %#v", capture)
	}
}

func TestCaptureGranularityPrefix(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "task-app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	capture, err := Capture(context.Background(), st, filepath.Join(dir, "widget-snapshot.json"), "/micro pack the bag")
	if err != nil {
		t.Fatal(err)
	}
	if capture.RawText != "pack the bag" || capture.Granularity != "micro" {
		t.Fatalf("capture = %#v", capture)
	}
}
