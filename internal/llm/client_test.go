package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"task-app/internal/config"
)

func TestClientSendsStrictPayload(t *testing.T) {
	var got chatRequest
	var path string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, &got); err != nil {
			t.Errorf("payload: %v", err)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]string{"content": `{"tasks":[{"title":"buy milk","category":"Inbox","priority":"normal","time_phrase":"","source_quote":"buy milk"}]}`}},
			},
		})
	}))
	t.Cleanup(server.Close)

	client := NewClient(server.URL, config.DefaultModel)
	if client.HTTP.Timeout != ChatTimeout {
		t.Fatalf("chat timeout = %s", client.HTTP.Timeout)
	}
	result, err := client.ParseCapture(context.Background(), ParseRequest{Raw: "buy milk", Granularity: "normal", AllowedCategories: []string{"Inbox"}})
	if err != nil {
		t.Fatal(err)
	}
	if path != "/v1/chat/completions" {
		t.Fatalf("path = %s", path)
	}
	if got.Temperature != 0 || got.Seed != 42 || got.TopK != 1 || got.ResponseFormat.Type != "json_schema" || !got.ResponseFormat.JSONSchema.Strict {
		t.Fatalf("payload = %#v", got)
	}
	if got.ChatTemplateKwargs["enable_thinking"] {
		t.Fatalf("thinking enabled: %#v", got.ChatTemplateKwargs)
	}
	if len(got.Messages) < 3 || got.Messages[0].Role != "system" || got.Messages[len(got.Messages)-1].Content == "" {
		t.Fatalf("messages = %#v", got.Messages)
	}
	if !strings.Contains(got.Messages[len(got.Messages)-1].Content, "buy milk") {
		t.Fatalf("final user prompt = %q", got.Messages[len(got.Messages)-1].Content)
	}
	if _, ok := got.ChatTemplateKwargs["enable_thinking"]; !ok {
		t.Fatal("missing enable_thinking")
	}
	if len(result.Tasks) != 1 || result.Tasks[0].Title != "buy milk" {
		t.Fatalf("result = %#v", result)
	}
}

func TestProbeTimeoutAndModelMatch(t *testing.T) {
	probe := NewProbe("http://127.0.0.1:8080", config.DefaultModel)
	if probe.HTTP.Timeout != ProbeTimeout {
		t.Fatalf("probe timeout = %s", probe.HTTP.Timeout)
	}

	ready := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			t.Errorf("path = %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]string{{"id": config.DefaultModel}},
		})
	}))
	t.Cleanup(ready.Close)
	if !NewProbe(ready.URL, config.DefaultModel).Ready(context.Background()) {
		t.Fatal("expected ready model")
	}

	missing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]string{{"id": "other-model"}},
		})
	}))
	t.Cleanup(missing.Close)
	if NewProbe(missing.URL, config.DefaultModel).Ready(context.Background()) {
		t.Fatal("expected missing model to stay unready")
	}

	loading := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	t.Cleanup(loading.Close)
	if NewProbe(loading.URL, config.DefaultModel).Ready(context.Background()) {
		t.Fatal("expected 503 to stay unready")
	}
}

func TestRouterErrorsWhenUnreachableOrModelMissing(t *testing.T) {
	router := ParserFromConfig(config.LLM{Enabled: true, Endpoint: "http://127.0.0.1:1", Model: config.DefaultModel}).(*Router)
	router.WarmupTimeout = 300 * time.Millisecond
	if _, err := router.ParseCapture(context.Background(), ParseRequest{Raw: "buy milk", Granularity: "normal"}); err == nil {
		t.Fatal("expected unreachable server to fail")
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/models") {
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]string{{"id": "other"}}})
			return
		}
		t.Errorf("chat should not be called")
	}))
	t.Cleanup(server.Close)
	missing := ParserFromConfig(config.LLM{Enabled: true, Endpoint: server.URL, Model: config.DefaultModel}).(*Router)
	missing.WarmupTimeout = 300 * time.Millisecond
	if _, err := missing.ParseCapture(context.Background(), ParseRequest{Raw: "call mom", Granularity: "normal"}); err == nil {
		t.Fatal("expected missing model to fail")
	}
}

func TestRouterInvalidatesCacheOnChatFailure(t *testing.T) {
	var chats atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/models" {
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]string{{"id": config.DefaultModel}}})
			return
		}
		chats.Add(1)
		hj, ok := w.(http.Hijacker)
		if !ok {
			t.Fatal("hijack unsupported")
		}
		conn, _, err := hj.Hijack()
		if err != nil {
			t.Fatal(err)
		}
		_ = conn.Close()
	}))
	t.Cleanup(server.Close)

	router := ParserFromConfig(config.LLM{Enabled: true, Endpoint: server.URL, Model: config.DefaultModel}).(*Router)
	if !router.Probe.Ready(context.Background()) {
		t.Fatal("expected initial ready cache")
	}
	if _, err := router.ParseCapture(context.Background(), ParseRequest{Raw: "buy milk", Granularity: "normal"}); err == nil {
		t.Fatal("expected chat failure")
	}
	if ready, cached := router.Probe.CachedReady(); cached && ready {
		t.Fatal("expected readiness cache to clear")
	}
	if chats.Load() == 0 {
		t.Fatal("expected chat attempt")
	}
}

func TestParserFromConfigHonorsDisable(t *testing.T) {
	parser := ParserFromConfig(config.LLM{Enabled: false, Endpoint: config.DefaultEndpoint, Model: config.DefaultModel})
	if _, ok := parser.(StubParser); !ok {
		t.Fatalf("parser = %T", parser)
	}
	parser = ParserFromConfig(config.LLM{Enabled: true, Endpoint: config.DefaultEndpoint, Model: config.DefaultModel})
	if _, ok := parser.(*Router); !ok {
		t.Fatalf("parser = %T", parser)
	}
}

func TestChatTimeoutIsBounded(t *testing.T) {
	if ChatTimeout < 15*time.Second || ChatTimeout > 20*time.Second {
		t.Fatalf("chat timeout = %s", ChatTimeout)
	}
	if ProbeTimeout != 300*time.Millisecond {
		t.Fatalf("probe timeout = %s", ProbeTimeout)
	}
}

func TestAllowRemoteStillRejected(t *testing.T) {
	if err := ValidateLoopbackEndpoint("http://example.com", false); err == nil {
		t.Fatal("expected remote endpoint to fail")
	}
	if err := ValidateLoopbackEndpoint(config.DefaultEndpoint, false); err != nil {
		t.Fatal(err)
	}
}
