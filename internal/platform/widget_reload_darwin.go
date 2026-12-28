//go:build darwin

package platform

import (
	"os"
	"os/exec"
	"path/filepath"
)

func ReloadTodayWidget() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	helper := filepath.Join(filepath.Dir(exe), "reload-widget")
	if _, err := os.Stat(helper); err != nil {
		return
	}
	_ = exec.Command(helper).Run()
}
