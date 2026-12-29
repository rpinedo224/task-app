package runtime

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

const (
	BackendMetal  = "metal"
	BackendCUDA   = "cuda"
	BackendVulkan = "vulkan"
	BackendCPU    = "cpu"
	BackendHost   = "host"
)

type Host struct {
	GOOS      string
	GOARCH    string
	LookPath  func(string) (string, error)
	ReadFile  func(string) ([]byte, error)
	Glob      func(string) ([]string, error)
	NvidiaSMI func() (string, error)
}

func SystemHost() Host {
	return Host{
		GOOS:     runtime.GOOS,
		GOARCH:   runtime.GOARCH,
		LookPath: exec.LookPath,
		ReadFile: os.ReadFile,
		Glob:     filepath.Glob,
		NvidiaSMI: func() (string, error) {
			cmd := exec.Command("nvidia-smi", "--query-gpu=driver_version,memory.total", "--format=csv,noheader")
			out, err := cmd.Output()
			return string(out), err
		},
	}
}

func Detect(host Host) string {
	if host.GOOS == "" {
		host = SystemHost()
	}
	switch host.GOOS {
	case "darwin":
		if host.GOARCH == "arm64" {
			return BackendMetal
		}
		return BackendHost
	case "linux":
		if cudaReady(host) {
			return BackendCUDA
		}
		if vulkanReady(host) {
			return BackendVulkan
		}
		return BackendCPU
	default:
		return BackendHost
	}
}

func cudaReady(host Host) bool {
	if host.NvidiaSMI == nil {
		return false
	}
	out, err := host.NvidiaSMI()
	if err != nil {
		return false
	}
	line := strings.TrimSpace(strings.Split(out, "\n")[0])
	driver := strings.TrimSpace(strings.Split(line, ",")[0])
	major := driverMajor(driver)
	return major >= 570
}

func driverMajor(version string) int {
	part := strings.Split(strings.TrimSpace(version), ".")[0]
	n, _ := strconv.Atoi(part)
	return n
}

func vulkanReady(host Host) bool {
	renders, _ := host.Glob("/dev/dri/renderD*")
	if len(renders) == 0 {
		return false
	}
	if vulkanLibPresent(host) {
		return true
	}
	vendors, _ := host.Glob("/sys/class/drm/card*/device/vendor")
	for _, path := range vendors {
		raw, err := host.ReadFile(path)
		if err != nil {
			continue
		}
		vendor := strings.ToLower(strings.TrimSpace(string(raw)))
		if vendor == "0x1002" || vendor == "0x8086" || vendor == "0x10de" {
			return true
		}
	}
	return false
}

func vulkanLibPresent(host Host) bool {
	candidates := []string{
		"/usr/lib/x86_64-linux-gnu/libvulkan.so.1",
		"/usr/lib/aarch64-linux-gnu/libvulkan.so.1",
		"/usr/lib64/libvulkan.so.1",
		"/usr/lib/libvulkan.so.1",
	}
	for _, path := range candidates {
		if _, err := host.ReadFile(path); err == nil {
			return true
		}
	}
	return false
}
