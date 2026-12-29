package runtime

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Receipt struct {
	Tag        string `json:"tag"`
	Backend    string `json:"backend"`
	BinaryPath string `json:"binary_path"`
	ModelPath  string `json:"model_path"`
	ModelSHA   string `json:"model_sha"`
}

func ReceiptPath(runtimeDir string) string {
	return filepath.Join(runtimeDir, "installed.json")
}

func LoadReceipt(runtimeDir string) (Receipt, error) {
	data, err := os.ReadFile(ReceiptPath(runtimeDir))
	if err != nil {
		return Receipt{}, err
	}
	var rec Receipt
	if err := json.Unmarshal(data, &rec); err != nil {
		return Receipt{}, err
	}
	return rec, nil
}

func SaveReceipt(runtimeDir string, rec Receipt) error {
	if err := os.MkdirAll(runtimeDir, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	path := ReceiptPath(runtimeDir)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return err
	}
	return os.Chmod(path, 0o600)
}

func ReceiptReady(rec Receipt) bool {
	if rec.Tag != ReleaseTag || rec.BinaryPath == "" || rec.ModelPath == "" {
		return false
	}
	if rec.ModelSHA != "" && rec.ModelSHA != ModelSHA {
		return false
	}
	if _, err := os.Stat(rec.BinaryPath); err != nil {
		return false
	}
	info, err := os.Stat(rec.ModelPath)
	if err != nil || info.Size() != ModelSize {
		return false
	}
	return VerifySHA256(rec.ModelPath, ModelSHA) == nil
}
