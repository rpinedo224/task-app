package llm

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func FindGGUF(modelsDir string) (string, error) {
	entries, err := os.ReadDir(modelsDir)
	if err != nil {
		return "", err
	}
	var fallback string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".gguf") {
			continue
		}
		path := filepath.Join(modelsDir, entry.Name())
		if strings.Contains(strings.ToLower(entry.Name()), "gemma-4-e2b-it-qat") {
			return path, nil
		}
		if fallback == "" {
			fallback = path
		}
	}
	if fallback != "" {
		return fallback, nil
	}
	return "", fmt.Errorf("no GGUF in %s", modelsDir)
}
