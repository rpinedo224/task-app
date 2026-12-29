package runtime

import "testing"

func TestDetectMapsHosts(t *testing.T) {
	if got := Detect(Host{GOOS: "darwin", GOARCH: "arm64"}); got != BackendMetal {
		t.Fatalf("apple silicon = %s", got)
	}
	if got := Detect(Host{GOOS: "darwin", GOARCH: "amd64"}); got != BackendCPU {
		t.Fatalf("intel mac = %s", got)
	}
	if _, ok := BundleForOS(BackendCPU, "darwin", "amd64"); ok {
		t.Fatal("intel mac has no pinned llama.cpp archive")
	}
	linux := Host{
		GOOS:   "linux",
		GOARCH: "amd64",
		NvidiaSMI: func() (string, error) {
			return "570.86.15, 24576 MiB\n", nil
		},
	}
	if got := Detect(linux); got != BackendCUDA {
		t.Fatalf("nvidia = %s", got)
	}
	linux.NvidiaSMI = func() (string, error) { return "535.0, 8192 MiB\n", nil }
	linux.Glob = func(pattern string) ([]string, error) {
		if pattern == "/dev/dri/renderD*" {
			return []string{"/dev/dri/renderD128"}, nil
		}
		return nil, nil
	}
	linux.ReadFile = func(path string) ([]byte, error) {
		if path == "/usr/lib/x86_64-linux-gnu/libvulkan.so.1" {
			return []byte("lib"), nil
		}
		return nil, osErr(path)
	}
	if got := Detect(linux); got != BackendVulkan {
		t.Fatalf("amd/intel vulkan = %s", got)
	}
	linux.Glob = func(string) ([]string, error) { return nil, nil }
	linux.ReadFile = func(path string) ([]byte, error) { return nil, osErr(path) }
	if got := Detect(linux); got != BackendCPU {
		t.Fatalf("cpu fallback = %s", got)
	}
}

func TestBundleAndStepDown(t *testing.T) {
	metal, ok := BundleFor(BackendMetal, "arm64")
	if !ok || len(metal.Archives) != 1 || metal.Archives[0].Name != "llama-b13368-bin-macos-arm64.tar.gz" {
		t.Fatalf("metal bundle = %#v", metal)
	}
	cuda, ok := BundleFor(BackendCUDA, "amd64")
	if !ok || len(cuda.Archives) != 2 {
		t.Fatalf("cuda bundle = %#v", cuda)
	}
	got := StepDown(BackendCUDA)
	if len(got) != 3 || got[1] != BackendVulkan || got[2] != BackendCPU {
		t.Fatalf("cuda ladder = %#v", got)
	}
}

type missing string

func (m missing) Error() string { return string(m) }

func osErr(path string) error { return missing(path) }
