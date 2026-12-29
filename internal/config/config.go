package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"

	"github.com/BurntSushi/toml"
	"task-app/internal/platform"
)

const (
	DefaultEndpoint = "http://127.0.0.1:8080"
	DefaultModel    = "gemma-4-E2B-it-qat"
	LegacyModel     = "gemma-4-E2B-it"
	LegacyOllama    = "http://127.0.0.1:11434"
)

type LLM struct {
	Enabled     bool   `toml:"enabled"`
	Endpoint    string `toml:"endpoint"`
	Model       string `toml:"model"`
	LoRA        string `toml:"lora"`
	AllowRemote bool   `toml:"allow_remote"`
	ModelsDir   string `toml:"models_dir"`
}

type UI struct {
	SkipDeleteConfirm bool `toml:"skip_delete_confirm"`
}

type Calendar struct {
	ID string `toml:"id"`
}

type Config struct {
	LLM      LLM      `toml:"llm"`
	UI       UI       `toml:"ui"`
	Calendar Calendar `toml:"calendar"`
}

func Default() Config {
	return Config{
		LLM: LLM{
			Enabled:     true,
			Endpoint:    DefaultEndpoint,
			Model:       DefaultModel,
			AllowRemote: false,
		},
	}
}

func Load(path string) (Config, error) {
	cfg := Default()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			if err := Write(path, cfg); err != nil {
				return Config{}, err
			}
			return cfg, Validate(cfg)
		}
		return Config{}, err
	}
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}
	migrated := migrateLegacyLLM(&cfg, string(data))
	if cfg.LLM.Endpoint == "" {
		cfg.LLM.Endpoint = Default().LLM.Endpoint
		migrated = true
	}
	if cfg.LLM.Model == "" {
		cfg.LLM.Model = Default().LLM.Model
		migrated = true
	}
	if migrated {
		if err := Write(path, cfg); err != nil {
			return Config{}, err
		}
	}
	if err := platform.RepairFile(path); err != nil {
		return Config{}, err
	}
	return cfg, Validate(cfg)
}

func migrateLegacyLLM(cfg *Config, raw string) bool {
	changed := false
	legacyEndpoint := isLegacyOllamaEndpoint(cfg.LLM.Endpoint)
	legacyModel := cfg.LLM.Model == LegacyModel
	if legacyEndpoint {
		cfg.LLM.Endpoint = DefaultEndpoint
		changed = true
	}
	if legacyModel {
		cfg.LLM.Model = DefaultModel
		changed = true
	}
	if !cfg.LLM.Enabled && (legacyEndpoint || legacyModel || !strings.Contains(raw, "enabled")) {
		cfg.LLM.Enabled = true
		changed = true
	}
	return changed
}

func isLegacyOllamaEndpoint(endpoint string) bool {
	switch strings.TrimRight(endpoint, "/") {
	case LegacyOllama, "http://localhost:11434", "http://[::1]:11434":
		return true
	default:
		return false
	}
}

func Write(path string, cfg Config) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := toml.NewEncoder(f)
	if err := enc.Encode(cfg); err != nil {
		return err
	}
	return os.Chmod(path, 0o600)
}

func Validate(cfg Config) error {
	return ValidateLoopbackEndpoint(cfg.LLM.Endpoint, cfg.LLM.AllowRemote)
}

func ValidateLoopbackEndpoint(rawURL string, allowRemote bool) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("LLM endpoint must be http or https")
	}
	if allowRemote {
		if u.Scheme != "https" {
			return fmt.Errorf("remote LLM endpoint must use https")
		}
		return nil
	}
	host := u.Hostname()
	if host == "localhost" {
		return nil
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return fmt.Errorf("refusing non-loopback LLM endpoint %q while allow_remote=false", rawURL)
	}
	return nil
}
