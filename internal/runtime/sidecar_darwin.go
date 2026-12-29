//go:build darwin

package runtime

import "os/exec"

func setDeathSignal(cmd *exec.Cmd) {}
