//go:build darwin

package runtime

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

func setDeathSignal(cmd *exec.Cmd) {}

func rememberSidecar(dir string, pid int) {
	_ = os.WriteFile(filepath.Join(dir, "llama-server.pid"), []byte(strconv.Itoa(pid)+"\n"), 0o600)
}

func stopRememberedSidecar(dir string) {
	path := filepath.Join(dir, "llama-server.pid")
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || pid <= 0 {
		_ = os.Remove(path)
		return
	}
	proc, err := os.FindProcess(pid)
	if err == nil {
		_ = proc.Signal(syscall.SIGTERM)
	}
	_ = os.Remove(path)
}
