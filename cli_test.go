package main

import (
	"os"
	"path/filepath"
	"testing"

	"task-app/internal/platform"
	"task-app/internal/store"
)

func TestRunCLIRejectsEmptyAndUnknown(t *testing.T) {
	if code := runCLI(nil); code != -1 {
		t.Fatalf("empty args = %d, want -1", code)
	}
	if code := runCLI([]string{"add"}); code != 1 {
		t.Fatalf("empty add = %d, want 1", code)
	}
	if code := runCLI([]string{"nope"}); code != 1 {
		t.Fatalf("unknown command = %d, want 1", code)
	}
	if code := runCLI([]string{"help"}); code != 0 {
		t.Fatalf("help = %d, want 0", code)
	}
}

func TestCaptureDirectWritesTask(t *testing.T) {
	home, err := os.MkdirTemp("/tmp", "ta")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(home) })
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	t.Setenv("XDG_RUNTIME_DIR", filepath.Join(home, "run"))

	paths, err := platform.Resolve(appName)
	if err != nil {
		t.Fatal(err)
	}
	if err := captureDirect(paths, "  file taxes  "); err != nil {
		t.Fatal(err)
	}

	st, err := store.Open(paths.DBFile)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	captures, err := st.ReadQ.ListOpenCaptures(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(captures) != 1 || captures[0].RawText != "file taxes" {
		t.Fatalf("captures = %#v", captures)
	}
}
