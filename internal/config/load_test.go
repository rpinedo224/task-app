package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadWritesDefaultConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.LLM.Enabled || cfg.LLM.Endpoint != "http://127.0.0.1:8080" || cfg.LLM.Model != "gemma-4-E2B-it-qat" || cfg.LLM.AllowRemote {
		t.Fatalf("cfg = %#v", cfg)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("perm = %o", info.Mode().Perm())
	}
}

func TestLoadRejectsRemoteEndpoint(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte("[llm]\nendpoint = \"http://example.com\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected remote endpoint to fail")
	}
}

func TestLoadMigratesLegacyOllamaDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	raw := "[llm]\nenabled = false\nendpoint = \"http://127.0.0.1:11434\"\nmodel = \"gemma-4-E2B-it\"\nallow_remote = false\n\n[ui]\nskip_delete_confirm = true\n"
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.LLM.Enabled || cfg.LLM.Endpoint != DefaultEndpoint || cfg.LLM.Model != DefaultModel {
		t.Fatalf("cfg = %#v", cfg)
	}
	if !cfg.UI.SkipDeleteConfirm {
		t.Fatal("expected UI settings to be preserved")
	}
}

func TestLoadKeepsExplicitDisable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	raw := "[llm]\nenabled = false\nendpoint = \"http://127.0.0.1:8080\"\nmodel = \"gemma-4-E2B-it-qat\"\nallow_remote = false\n"
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LLM.Enabled {
		t.Fatalf("cfg = %#v", cfg)
	}
}
