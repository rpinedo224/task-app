package platform

import (
	"crypto/rand"
	"fmt"
	"os"
)

func LoadOrCreateKey(path string) ([32]byte, error) {
	var key [32]byte
	data, err := os.ReadFile(path)
	if err == nil {
		if len(data) != 32 {
			return key, fmt.Errorf("instance key must be 32 bytes")
		}
		copy(key[:], data)
		_ = os.Chmod(path, filePerm)
		return key, nil
	}
	if !os.IsNotExist(err) {
		return key, err
	}
	if _, err := rand.Read(key[:]); err != nil {
		return key, err
	}
	if err := os.WriteFile(path, key[:], filePerm); err != nil {
		return key, err
	}
	return key, os.Chmod(path, filePerm)
}
