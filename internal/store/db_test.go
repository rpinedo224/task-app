package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"task-app/internal/store/sqlcdb"
)

func TestOpenPathWithSpaces(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Application Support")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	st, err := Open(filepath.Join(dir, "task-app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
}

func TestOpenInsertListClaimReclaim(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "task-app.db")
	st, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	ctx := context.Background()
	now := time.Now().UTC().Format(time.RFC3339)
	capture, err := st.WriteQ.InsertCapture(ctx, sqlcdb.InsertCaptureParams{
		ID:          "01900000-0000-7000-8000-000000000001",
		RawText:     "buy milk",
		Granularity: "normal",
		NextRunAt:   now,
		CreatedAt:   now,
		UpdatedAt:   now,
	})
	if err != nil {
		t.Fatal(err)
	}

	listed, err := st.ReadQ.ListOpenCaptures(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].ID != capture.ID {
		t.Fatalf("list = %#v", listed)
	}

	claimed, err := st.WriteQ.ClaimNextPendingCapture(ctx, sqlcdb.ClaimNextPendingCaptureParams{
		UpdatedAt: now,
		NextRunAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if claimed.AiStatus != "processing" {
		t.Fatalf("ai_status = %s", claimed.AiStatus)
	}

	if err := st.WriteQ.ReclaimStaleCaptures(ctx, sqlcdb.ReclaimStaleCapturesParams{
		UpdatedAt:   now,
		UpdatedAt_2: now,
	}); err != nil {
		t.Fatal(err)
	}

	snapPath := filepath.Join(dir, "widget-snapshot.json")
	if err := WriteWidgetSnapshot(ctx, st.ReadQ, snapPath); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(snapPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("snapshot perm = %o", info.Mode().Perm())
	}

	dbInfo, err := os.Stat(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if dbInfo.Mode().Perm() != 0o600 {
		t.Fatalf("db perm = %o", dbInfo.Mode().Perm())
	}
}
