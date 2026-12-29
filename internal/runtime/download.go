package runtime

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type ProgressFunc func(done, total int64)

func FileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	sum := sha256.New()
	if _, err := io.Copy(sum, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(sum.Sum(nil)), nil
}

func VerifySHA256(path, want string) error {
	got, err := FileSHA256(path)
	if err != nil {
		return err
	}
	if got != want {
		return fmt.Errorf("sha256 mismatch for %s", filepath.Base(path))
	}
	return nil
}

func Download(ctx context.Context, client *http.Client, rawURL, dest, wantSHA string, progress ProgressFunc) error {
	if client == nil {
		client = &http.Client{Timeout: 0}
	}
	if info, err := os.Stat(dest); err == nil && info.Size() > 0 {
		if wantSHA == "" || VerifySHA256(dest, wantSHA) == nil {
			if progress != nil {
				progress(info.Size(), info.Size())
			}
			return nil
		}
		_ = os.Remove(dest)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
		return err
	}
	part := dest + ".part"
	var offset int64
	if info, err := os.Stat(part); err == nil {
		offset = info.Size()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	if offset > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		offset = 0
		_ = os.Remove(part)
	} else if resp.StatusCode != http.StatusPartialContent {
		return fmt.Errorf("download %s: %s", filepath.Base(dest), resp.Status)
	}
	flag := os.O_CREATE | os.O_WRONLY
	if offset > 0 {
		flag |= os.O_APPEND
	} else {
		flag |= os.O_TRUNC
	}
	out, err := os.OpenFile(part, flag, 0o600)
	if err != nil {
		return err
	}
	total := resp.ContentLength
	if total > 0 && offset > 0 {
		total += offset
	}
	written := offset
	buf := make([]byte, 256*1024)
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, err := out.Write(buf[:n]); err != nil {
				_ = out.Close()
				return err
			}
			written += int64(n)
			if progress != nil {
				progress(written, total)
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			_ = out.Close()
			return readErr
		}
	}
	if err := out.Close(); err != nil {
		return err
	}
	if wantSHA != "" {
		if err := VerifySHA256(part, wantSHA); err != nil {
			_ = os.Remove(part)
			return err
		}
	}
	if err := os.Rename(part, dest); err != nil {
		return err
	}
	return os.Chmod(dest, 0o600)
}

func downloadClient() *http.Client {
	return &http.Client{Timeout: 0, Transport: &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		ResponseHeaderTimeout: 30 * time.Second,
	}}
}
