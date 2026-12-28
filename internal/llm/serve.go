package llm

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"task-app/internal/config"
)

const (
	WarmupTimeout = 90 * time.Second
	readyPoll     = 250 * time.Millisecond
)

func EnsureReady(ctx context.Context, cfg config.LLM, defaultModelsDir, logPath string) error {
	if !cfg.Enabled {
		return nil
	}
	if err := ValidateLoopbackEndpoint(cfg.Endpoint, cfg.AllowRemote); err != nil {
		return err
	}
	probe := NewProbe(cfg.Endpoint, cfg.Model)
	if probe.check(ctx) {
		return Warmup(ctx, cfg)
	}
	if portBusy(cfg.Endpoint) {
		return fmt.Errorf("llm endpoint %s is in use but is not serving %s", cfg.Endpoint, cfg.Model)
	}
	bin, err := FindLlamaServer()
	if err != nil {
		return err
	}
	modelsDir := strings.TrimSpace(cfg.ModelsDir)
	if modelsDir == "" {
		modelsDir = defaultModelsDir
	}
	gguf, err := FindGGUF(modelsDir)
	if err != nil {
		return err
	}
	if err := startLlamaServer(bin, gguf, cfg, logPath); err != nil {
		return err
	}
	deadline := time.Now().Add(WarmupTimeout)
	for {
		if probe.check(ctx) {
			return Warmup(ctx, cfg)
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("llama-server did not become ready within %s", WarmupTimeout)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(readyPoll):
		}
	}
}

func Warmup(ctx context.Context, cfg config.LLM) error {
	client := NewClient(cfg.Endpoint, cfg.Model)
	_, err := client.ParseCapture(ctx, ParseRequest{
		Raw:               "buy milk",
		Granularity:       "normal",
		AllowedCategories: []string{"Inbox"},
	})
	return err
}

func FindLlamaServer() (string, error) {
	if path, err := exec.LookPath("llama-server"); err == nil {
		return path, nil
	}
	for _, path := range []string{"/opt/homebrew/bin/llama-server", "/usr/local/bin/llama-server"} {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path, nil
		}
	}
	return "", fmt.Errorf("llama-server not found")
}

func FindGGUF(modelsDir string) (string, error) {
	entries, err := os.ReadDir(modelsDir)
	if err != nil {
		return "", err
	}
	var fallback string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".gguf") {
			continue
		}
		path := filepath.Join(modelsDir, entry.Name())
		if strings.Contains(strings.ToLower(entry.Name()), "gemma-4-e2b-it-qat") {
			return path, nil
		}
		if fallback == "" {
			fallback = path
		}
	}
	if fallback != "" {
		return fallback, nil
	}
	return "", fmt.Errorf("no GGUF in %s", modelsDir)
}

func startLlamaServer(bin, gguf string, cfg config.LLM, logPath string) error {
	host, port, err := endpointHostPort(cfg.Endpoint)
	if err != nil {
		return err
	}
	args := []string{
		"-m", gguf,
		"--host", host,
		"--port", port,
		"--alias", cfg.Model,
		"-c", "4096",
		"--jinja",
		"--temp", "0",
		"--seed", "42",
		"--top-k", "1",
		"--reasoning", "off",
		"--chat-template-kwargs", `{"enable_thinking":false}`,
	}
	cmd := exec.Command(bin, args...)
	if logPath != "" {
		if err := os.MkdirAll(filepath.Dir(logPath), 0o700); err != nil {
			return err
		}
		logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			return err
		}
		cmd.Stdout = logFile
		cmd.Stderr = logFile
	} else {
		cmd.Stdout = io.Discard
		cmd.Stderr = io.Discard
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() {
		if err := cmd.Wait(); err != nil {
			slog.Error("llama-server exited", "err", err)
		}
	}()
	slog.Info("started llama-server", "bin", bin, "model", gguf, "endpoint", cfg.Endpoint)
	return nil
}

func portBusy(endpoint string) bool {
	host, port, err := endpointHostPort(endpoint)
	if err != nil {
		return false
	}
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), 200*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func endpointHostPort(endpoint string) (string, string, error) {
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return "", "", err
	}
	host := parsed.Hostname()
	port := parsed.Port()
	if host == "" {
		host = "127.0.0.1"
	}
	if port == "" {
		if parsed.Scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}
	return host, port, nil
}
