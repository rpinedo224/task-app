package runtime

const (
	ReleaseTag = "b13368"
	ModelName  = "gemma-4-E2B-it-qat-UD-Q4_K_XL.gguf"
	ModelURL   = "https://huggingface.co/unsloth/gemma-4-E2B-it-qat-GGUF/resolve/66a399f68ddd113b06dff02fca9523e55465d11d/gemma-4-E2B-it-qat-UD-Q4_K_XL.gguf"
	ModelSHA   = "e531007218dfab990486a5de7676a6932d6ea8dea233d1f698d7c21cf8a16889"
	ModelSize  = 2620370976
)

type Artifact struct {
	Name   string
	URL    string
	SHA256 string
	Size   int64
}

type Bundle struct {
	Backend  string
	Archives []Artifact
}

func releaseURL(name string) string {
	return "https://github.com/ggml-org/llama.cpp/releases/download/" + ReleaseTag + "/" + name
}

func artifact(name, sha string, size int64) Artifact {
	return Artifact{Name: name, URL: releaseURL(name), SHA256: sha, Size: size}
}

func BundleFor(backend, goarch string) (Bundle, bool) {
	return BundleForOS(backend, "", goarch)
}

func BundleForOS(backend, goos, goarch string) (Bundle, bool) {
	switch backend {
	case BackendMetal:
		if goarch != "arm64" {
			return Bundle{}, false
		}
		return Bundle{Backend: backend, Archives: []Artifact{
			artifact("llama-b13368-bin-macos-arm64.tar.gz", "615d610946ca893197d29d6fe4fced29db4a65aafc06c6883617902cdf8b066c", 17629551),
		}}, true
	case BackendCUDA:
		if goarch != "amd64" {
			return Bundle{}, false
		}
		return Bundle{Backend: backend, Archives: []Artifact{
			artifact("llama-b13368-bin-ubuntu-cuda-12.8-x64.tar.gz", "ded84158a9ea5af84349398dee449a17ab266584a2aa77ddfd1cf8dd7729cf82", 242645820),
			artifact("cudart-llama-b13368-bin-ubuntu-cuda-12.8-x64.tar.gz", "c9bd3c9415eecbd5295e160845264d153e6715977be83b3469130d2900f5bc22", 594379620),
		}}, true
	case BackendVulkan:
		if goarch == "arm64" {
			return Bundle{Backend: backend, Archives: []Artifact{
				artifact("llama-b13368-bin-ubuntu-vulkan-arm64.tar.gz", "fc115b1915440b027e787cbeb323afca71c79f461ac3e264f0df744b0c4f31be", 24392530),
			}}, true
		}
		return Bundle{Backend: backend, Archives: []Artifact{
			artifact("llama-b13368-bin-ubuntu-vulkan-x64.tar.gz", "cf3808175fe69d93f2b5283a9585638603cb61a7b4e6bb7e03fc2f8994ebddd5", 29003767),
		}}, true
	case BackendCPU:
		if goos == "darwin" {
			return Bundle{}, false
		}
		if goarch == "arm64" {
			return Bundle{Backend: backend, Archives: []Artifact{
				artifact("llama-b13368-bin-ubuntu-arm64.tar.gz", "d8d87879ea308f4f3e6bfcd2ed2b913e39da20d1da890958607be6aa51494580", 19904357),
			}}, true
		}
		return Bundle{Backend: backend, Archives: []Artifact{
			artifact("llama-b13368-bin-ubuntu-x64.tar.gz", "20bc773e5520fd593df1cd7f51d9845f4b7e565296fbda940db739727358ba83", 24501903),
		}}, true
	default:
		return Bundle{}, false
	}
}

func StepDown(backend string) []string {
	switch backend {
	case BackendCUDA:
		return []string{BackendCUDA, BackendVulkan, BackendCPU}
	case BackendVulkan:
		return []string{BackendVulkan, BackendCPU}
	case BackendMetal:
		return []string{BackendMetal}
	case BackendCPU:
		return []string{BackendCPU}
	default:
		return nil
	}
}
