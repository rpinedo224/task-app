package store

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"task-app/internal/store/sqlcdb"
)

func TestWriteWidgetSnapshotCapsTaskList(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(filepath.Join(dir, "task-app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	ctx := context.Background()
	now := time.Now().UTC()
	for i := 0; i < 21; i++ {
		stamp := now.Add(time.Duration(i) * time.Second).Format(time.RFC3339)
		if _, err := st.WriteQ.InsertRawTask(ctx, sqlcdb.InsertRawTaskParams{
			ID:        fmt.Sprintf("01900000-0000-7000-8000-%012d", i+1),
			RawInput:  "task",
			Title:     "task",
			NextRunAt: stamp,
			CreatedAt: stamp,
			UpdatedAt: stamp,
		}); err != nil {
			t.Fatal(err)
		}
	}

	path := filepath.Join(dir, "widget-snapshot.json")
	if err := WriteWidgetSnapshot(ctx, st.ReadQ, path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var snap WidgetSnapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		t.Fatal(err)
	}
	if snap.OpenCount != 21 {
		t.Fatalf("open_count = %d", snap.OpenCount)
	}
	if len(snap.Tasks) != 20 {
		t.Fatalf("tasks = %d", len(snap.Tasks))
	}
	if snap.Today == "" {
		t.Fatal("missing today")
	}
}
