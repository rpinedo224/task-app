package platform

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveCreatesPrivateDirs(t *testing.T) {
	home, err := os.MkdirTemp("/tmp", "ta")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(home) })
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	t.Setenv("XDG_RUNTIME_DIR", filepath.Join(home, "run"))

	paths, err := Resolve("task-app")
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{filepath.Dir(paths.ConfigFile), paths.DataDir, paths.BackupDir, paths.TrainingDir, paths.AdapterDir, paths.ModelsDir, paths.RuntimeDir, filepath.Dir(paths.SocketFile)} {
		info, err := os.Stat(dir)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o700 {
			t.Fatalf("%s perm = %o, want 0700", dir, info.Mode().Perm())
		}
	}
}

func TestLoadOrCreateKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "instance.key")
	first, err := LoadOrCreateKey(path)
	if err != nil {
		t.Fatal(err)
	}
	second, err := LoadOrCreateKey(path)
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatal("key changed across loads")
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("key perm = %o, want 0600", info.Mode().Perm())
	}
}

func TestLoadOrCreateKeyRejectsWrongLength(t *testing.T) {
	path := filepath.Join(t.TempDir(), "instance.key")
	if err := os.WriteFile(path, []byte("short"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadOrCreateKey(path); err == nil {
		t.Fatal("expected short key to fail")
	}
}
