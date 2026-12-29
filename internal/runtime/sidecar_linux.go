//go:build linux

package runtime

import (
	"os/exec"
	"syscall"
)

func setDeathSignal(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}
}

func rememberSidecar(string, int) {}

func stopRememberedSidecar(string) {}
