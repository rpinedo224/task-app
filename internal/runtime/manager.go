package runtime

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"task-app/internal/config"
	"task-app/internal/llm"
)

type Progress struct {
	Phase    string `json:"phase"`
	Backend  string `json:"backend"`
	Percent  int    `json:"percent"`
	Message  string `json:"message"`
	Ready    bool   `json:"ready"`
	Endpoint string `json:"endpoint"`
}

type Manager struct {
	DataDir    string
	RuntimeDir string
	ModelsDir  string
	LogPath    string
	Config     config.LLM
	Parser     *llm.SwitchParser
	Host       Host
	Emit       func(Progress)

	mu      sync.Mutex
	status  Progress
	sidecar *Sidecar
}

func (m *Manager) Status() Progress {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.status
}

func (m *Manager) Start(ctx context.Context) {
	if m.Parser == nil {
		return
	}
	if !m.Config.Enabled {
		m.set(Progress{Phase: "disabled", Message: "", Ready: true})
		return
	}
	if m.Host.GOOS == "" {
		m.Host = SystemHost()
	}
	if m.reuseExisting(ctx) {
		return
	}
	backend := Detect(m.Host)
	m.set(Progress{Phase: "detect", Backend: backend, Message: setupMessage(backend, 0), Percent: 0})
	bin, model, used, err := m.install(ctx, backend)
	if err != nil {
		slog.Error("runtime install", "err", err)
		m.set(Progress{Phase: "fallback", Backend: backend, Message: "Local AI setup failed; capture still works", Ready: false})
		return
	}
	endpoint, key, err := m.serve(ctx, bin, model, used)
	if err != nil {
		slog.Error("runtime serve", "err", err)
		m.set(Progress{Phase: "fallback", Backend: used, Message: "Local AI setup failed; capture still works", Ready: false})
		return
	}
	router := llm.ParserFromConfig(config.LLM{Enabled: true, Endpoint: endpoint, Model: m.modelName()}).(*llm.Router)
	router.Client.APIKey = key
	router.Probe.APIKey = key
	m.Parser.Set(router)
	m.set(Progress{Phase: "ready", Backend: used, Percent: 100, Message: "", Ready: true, Endpoint: endpoint})
}

func (m *Manager) Stop() {
	m.mu.Lock()
	sidecar := m.sidecar
	m.sidecar = nil
	m.mu.Unlock()
	sidecar.Stop()
}

func (m *Manager) reuseExisting(ctx context.Context) bool {
	key := ReadAPIKey(m.RuntimeDir)
	if key == "" {
		return false
	}
	probe := llm.NewProbe(m.Config.Endpoint, m.modelName())
	probe.APIKey = key
	if !probe.Ready(ctx) {
		return false
	}
	router := llm.ParserFromConfig(m.Config).(*llm.Router)
	router.Client.APIKey = key
	router.Probe.APIKey = key
	m.Parser.Set(router)
	m.set(Progress{Phase: "ready", Backend: "existing", Percent: 100, Ready: true, Endpoint: m.Config.Endpoint})
	return true
}

func (m *Manager) Install(ctx context.Context) error {
	if m.Host.GOOS == "" {
		m.Host = SystemHost()
	}
	backend := Detect(m.Host)
	m.set(Progress{Phase: "detect", Backend: backend, Message: setupMessage(backend, 0), Percent: 0})
	_, _, _, err := m.install(ctx, backend)
	return err
}

func (m *Manager) install(ctx context.Context, detected string) (string, string, string, error) {
	if rec, err := LoadReceipt(m.RuntimeDir); err == nil && ReceiptReady(rec) {
		_ = os.Chmod(rec.ModelPath, 0o600)
		return rec.BinaryPath, rec.ModelPath, rec.Backend, nil
	}
	model, err := m.ensureModel(ctx)
	if err != nil {
		return "", "", "", err
	}
	candidates := StepDown(detected)
	if detected == BackendHost {
		return "", "", "", fmt.Errorf("no pinned runtime for this host")
	}
	var last error
	for _, backend := range candidates {
		bin, err := m.ensureBackend(ctx, backend)
		if err != nil {
			last = err
			continue
		}
		out, err := ListDevices(bin, filepath.Dir(bin))
		if err != nil || !DevicesOK(backend, out) {
			last = fmt.Errorf("%s devices: %v %s", backend, err, strings.TrimSpace(out))
			continue
		}
		if err := SaveReceipt(m.RuntimeDir, Receipt{
			Tag: ReleaseTag, Backend: backend, BinaryPath: bin, ModelPath: model, ModelSHA: ModelSHA,
		}); err != nil {
			return "", "", "", err
		}
		return bin, model, backend, nil
	}
	if last == nil {
		last = fmt.Errorf("no usable llama-server")
	}
	return "", "", "", last
}

func (m *Manager) ensureBackend(ctx context.Context, backend string) (string, error) {
	bundle, ok := BundleForOS(backend, m.Host.GOOS, m.arch())
	if !ok {
		return "", fmt.Errorf("no bundle for %s/%s", backend, m.arch())
	}
	dir := filepath.Join(m.RuntimeDir, ReleaseTag, backend)
	if bin, err := FindLlamaServer(dir); err == nil {
		if out, err := ListDevices(bin, filepath.Dir(bin)); err == nil && DevicesOK(backend, out) {
			return bin, nil
		}
		_ = os.RemoveAll(dir)
	}
	cache := filepath.Join(m.RuntimeDir, "downloads")
	for i, art := range bundle.Archives {
		m.set(Progress{Phase: "download-runtime", Backend: backend, Message: setupMessage(backend, 0), Percent: i * 10})
		dest := filepath.Join(cache, art.Name)
		if err := Download(ctx, downloadClient(), art.URL, dest, art.SHA256, func(done, total int64) {
			pct := 0
			if total > 0 {
				pct = int(done * 40 / total)
			}
			m.set(Progress{Phase: "download-runtime", Backend: backend, Percent: pct, Message: setupMessage(backend, pct)})
		}); err != nil {
			return "", err
		}
		if err := ExtractTarGz(dest, dir); err != nil {
			return "", err
		}
	}
	return FindLlamaServer(dir)
}

func (m *Manager) ensureModel(ctx context.Context) (string, error) {
	dir := strings.TrimSpace(m.Config.ModelsDir)
	if dir == "" {
		dir = m.ModelsDir
	}
	path := filepath.Join(dir, ModelName)
	if info, err := os.Stat(path); err == nil && info.Size() == ModelSize {
		m.set(Progress{Phase: "verify-model", Percent: 90, Message: "Checking local AI model"})
		if VerifySHA256(path, ModelSHA) == nil {
			_ = os.Chmod(path, 0o600)
			return path, nil
		}
	}
	m.set(Progress{Phase: "download-model", Percent: 40, Message: setupMessage(Detect(m.Host), 40)})
	if err := Download(ctx, downloadClient(), ModelURL, path, ModelSHA, func(done, total int64) {
		pct := 40
		if total > 0 {
			pct = 40 + int(done*50/total)
		}
		m.set(Progress{Phase: "download-model", Percent: pct, Message: setupMessage(Detect(m.Host), pct)})
	}); err != nil {
		return "", err
	}
	return path, nil
}

func (m *Manager) serve(ctx context.Context, bin, model, backend string) (string, string, error) {
	host, port, err := endpointParts(m.Config.Endpoint)
	if err != nil {
		host, port = "127.0.0.1", 8080
	}
	if !PortFree(port) {
		free, err := FreePort()
		if err != nil {
			return "", "", err
		}
		port = free
	}
	key, keyFile, err := NewAPIKey(m.RuntimeDir)
	if err != nil {
		return "", "", err
	}
	m.set(Progress{Phase: "start", Backend: backend, Percent: 95, Message: setupMessage(backend, 95)})
	sidecar, err := StartSidecar(bin, model, filepath.Dir(bin), host, port, m.modelName(), keyFile, m.LogPath)
	if err != nil {
		return "", "", err
	}
	m.mu.Lock()
	m.sidecar = sidecar
	m.mu.Unlock()
	endpoint := fmt.Sprintf("http://%s:%d", host, port)
	probe := llm.NewProbe(endpoint, m.modelName())
	probe.APIKey = key
	deadline := time.Now().Add(llm.WarmupTimeout)
	for {
		if probe.Ready(ctx) {
			return endpoint, key, nil
		}
		if time.Now().After(deadline) {
			sidecar.Stop()
			return "", "", fmt.Errorf("llama-server did not become ready")
		}
		select {
		case <-ctx.Done():
			sidecar.Stop()
			return "", "", ctx.Err()
		case <-time.After(250 * time.Millisecond):
		}
	}
}

func (m *Manager) modelName() string {
	if strings.TrimSpace(m.Config.Model) != "" {
		return m.Config.Model
	}
	return config.DefaultModel
}

func (m *Manager) arch() string {
	if m.Host.GOARCH != "" {
		return m.Host.GOARCH
	}
	return runtime.GOARCH
}

func (m *Manager) set(p Progress) {
	m.mu.Lock()
	m.status = p
	m.mu.Unlock()
	if m.Emit != nil {
		m.Emit(p)
	}
}

func setupMessage(backend string, percent int) string {
	label := strings.ToUpper(backend)
	if backend == BackendMetal {
		label = "Metal"
	}
	if backend == BackendHost {
		label = "local"
	}
	if percent <= 0 {
		return "Setting up local AI (" + label + ")"
	}
	return fmt.Sprintf("Setting up local AI (%s)... %d%%", label, percent)
}

func endpointParts(endpoint string) (string, int, error) {
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return "", 0, err
	}
	host := parsed.Hostname()
	if host == "" {
		host = "127.0.0.1"
	}
	port := 8080
	if parsed.Port() != "" {
		fmt.Sscanf(parsed.Port(), "%d", &port)
	}
	return host, port, nil
}
