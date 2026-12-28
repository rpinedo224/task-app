package store

import (
	"path/filepath"
	"testing"
	"time"
)

func TestLockTimeoutWhenHeld(t *testing.T) {
	path := filepath.Join(t.TempDir(), "task-app.lock")
	held, err := Lock(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = held.Unlock() })

	if _, err := LockTimeout(path, 150*time.Millisecond); err == nil {
		t.Fatal("expected timeout while lock is held")
	}
}

func TestLockTimeoutAcquiresAfterRelease(t *testing.T) {
	path := filepath.Join(t.TempDir(), "task-app.lock")
	held, err := Lock(path)
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		time.Sleep(80 * time.Millisecond)
		_ = held.Unlock()
	}()

	got, err := LockTimeout(path, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := got.Unlock(); err != nil {
		t.Fatal(err)
	}
}
