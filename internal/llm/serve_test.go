package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"task-app/internal/config"
)

func TestFindGGUFPrefersConfiguredName(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "other.gguf"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dir, "gemma-4-E2B-it-qat-UD-Q4_K_XL.gguf")
	if err := os.WriteFile(want, []byte("y"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := FindGGUF(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("got %s", got)
	}
}

func TestProbeDoesNotCacheUnreadiness(t *testing.T) {
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if hits.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]string{{"id": config.DefaultModel}},
		})
	}))
	t.Cleanup(server.Close)
	probe := NewProbe(server.URL, config.DefaultModel)
	if probe.Ready(context.Background()) {
		t.Fatal("expected first probe to fail")
	}
	if !probe.Ready(context.Background()) {
		t.Fatal("expected unreadiness not to be cached")
	}
}

func TestRouterWaitsForWarmup(t *testing.T) {
	var ready atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/models" {
			if !ready.Load() {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]string{{"id": config.DefaultModel}},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]string{"content": `{"tasks":[{"title":"Buy milk","category":"Inbox","priority":"normal","time_phrase":"","source_quote":"buy milk"}]}`}},
			},
		})
	}))
	t.Cleanup(server.Close)

	router := ParserFromConfig(config.LLM{Enabled: true, Endpoint: server.URL, Model: config.DefaultModel}).(*Router)
	router.WarmupTimeout = 2 * time.Second
	go func() {
		time.Sleep(200 * time.Millisecond)
		ready.Store(true)
	}()
	result, err := router.ParseCapture(context.Background(), ParseRequest{Raw: "buy milk", Granularity: "normal"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Fallback != "" || len(result.Tasks) != 1 || result.Tasks[0].Title != "Buy milk" {
		t.Fatalf("result = %#v", result)
	}
}
