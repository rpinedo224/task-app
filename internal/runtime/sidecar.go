package runtime

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

type Sidecar struct {
	cmd     *exec.Cmd
	owned   bool
	keyFile string
}

func ListDevices(bin, dir string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "--list-devices")
	cmd.Dir = dir
	cmd.Env = libraryEnv(dir)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func DevicesOK(backend, output string) bool {
	lower := strings.ToLower(output)
	switch backend {
	case BackendCUDA:
		return strings.Contains(lower, "cuda")
	case BackendVulkan:
		return strings.Contains(lower, "vulkan")
	case BackendMetal:
		return strings.Contains(lower, "mtl") || strings.Contains(lower, "metal")
	default:
		return strings.TrimSpace(output) != ""
	}
}

func libraryEnv(dir string) []string {
	env := os.Environ()
	env = append(env, "LD_LIBRARY_PATH="+dir)
	env = append(env, "DYLD_LIBRARY_PATH="+dir)
	return env
}

func FreePort() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port, nil
}

func PortFree(port int) bool {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return false
	}
	_ = ln.Close()
	return true
}

func ReadAPIKey(dir string) string {
	data, err := os.ReadFile(filepath.Join(dir, "session.key"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func NewAPIKey(dir string) (string, string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", "", err
	}
	key := hex.EncodeToString(raw[:])
	path := filepath.Join(dir, "session.key")
	if err := os.WriteFile(path, []byte(key+"\n"), 0o600); err != nil {
		return "", "", err
	}
	return key, path, nil
}

func StartSidecar(bin, model, dir, host string, port int, alias, keyFile, logPath string) (*Sidecar, error) {
	args := []string{
		"-m", model,
		"--host", host,
		"--port", fmt.Sprintf("%d", port),
		"--alias", alias,
		"-c", "4096",
		"--jinja",
		"--temp", "0",
		"--seed", "42",
		"--top-k", "1",
		"--reasoning", "off",
		"--chat-template-kwargs", `{"enable_thinking":false}`,
	}
	if keyFile != "" {
		args = append(args, "--api-key-file", keyFile)
	}
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.Env = libraryEnv(dir)
	setDeathSignal(cmd)
	if logPath != "" {
		if err := os.MkdirAll(filepath.Dir(logPath), 0o700); err != nil {
			return nil, err
		}
		logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			return nil, err
		}
		_ = os.Chmod(logPath, 0o600)
		cmd.Stdout = logFile
		cmd.Stderr = logFile
	} else {
		cmd.Stdout = io.Discard
		cmd.Stderr = io.Discard
	}
	stopRememberedSidecar(dir)
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	rememberSidecar(dir, cmd.Process.Pid)
	return &Sidecar{cmd: cmd, owned: true, keyFile: keyFile}, nil
}

func (s *Sidecar) Stop() {
	if s == nil || !s.owned || s.cmd == nil || s.cmd.Process == nil {
		return
	}
	_ = s.cmd.Process.Signal(syscall.SIGTERM)
	done := make(chan struct{})
	go func() {
		_ = s.cmd.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		_ = s.cmd.Process.Kill()
		<-done
	}
	if s.cmd.Dir != "" {
		stopRememberedSidecar(s.cmd.Dir)
	}
}
