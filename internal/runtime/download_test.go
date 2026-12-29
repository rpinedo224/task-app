package runtime

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestDownloadResumesAndVerifies(t *testing.T) {
	payload := []byte("llama-runtime-bytes")
	sum := sha256.Sum256(payload)
	want := hex.EncodeToString(sum[:])
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Range") == "bytes=6-" {
			w.Header().Set("Content-Range", "bytes 6-18/19")
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write(payload[6:])
			return
		}
		_, _ = w.Write(payload)
	}))
	t.Cleanup(server.Close)

	dir := t.TempDir()
	dest := filepath.Join(dir, "runtime.tar.gz")
	if err := os.WriteFile(dest+".part", payload[:6], 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Download(context.Background(), server.Client(), server.URL, dest, want, nil); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(payload) {
		t.Fatalf("got %q", got)
	}
}

func TestDownloadRejectsBadHash(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("nope"))
	}))
	t.Cleanup(server.Close)
	dest := filepath.Join(t.TempDir(), "bad.bin")
	if err := Download(context.Background(), server.Client(), server.URL, dest, "00", nil); err == nil {
		t.Fatal("expected hash mismatch")
	}
}

func TestExtractTarGzFindsServer(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "llama.tar.gz")
	if err := writeTestArchive(archive); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(dir, "out")
	if err := ExtractTarGz(archive, dest); err != nil {
		t.Fatal(err)
	}
	bin, err := FindLlamaServer(dest)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(bin) != "llama-server" {
		t.Fatalf("bin = %s", bin)
	}
	link := filepath.Join(filepath.Dir(bin), "libllama-common.1.dylib")
	got, err := os.Readlink(link)
	if err != nil {
		t.Fatal(err)
	}
	if got != "libllama-common.1.2.0.dylib" {
		t.Fatalf("symlink = %s", got)
	}
}

func TestDevicesOK(t *testing.T) {
	if !DevicesOK(BackendCUDA, "CUDA0: NVIDIA") {
		t.Fatal("expected cuda")
	}
	if DevicesOK(BackendVulkan, "CPU only") {
		t.Fatal("vulkan should fail without a vulkan device")
	}
	if !DevicesOK(BackendMetal, "MTL0: Apple M1 Pro") {
		t.Fatal("expected metal")
	}
}

func writeTestArchive(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	gz := gzip.NewWriter(f)
	defer gz.Close()
	tw := tar.NewWriter(gz)
	defer tw.Close()
	body := []byte("#!/bin/sh\n")
	hdr := &tar.Header{Name: "llama-b13368/llama-server", Mode: 0o755, Size: int64(len(body))}
	if err := tw.WriteHeader(hdr); err != nil {
		return err
	}
	if _, err := tw.Write(body); err != nil {
		return err
	}
	lib := []byte("dylib")
	if err := tw.WriteHeader(&tar.Header{Name: "llama-b13368/libllama-common.1.2.0.dylib", Mode: 0o644, Size: int64(len(lib))}); err != nil {
		return err
	}
	if _, err := tw.Write(lib); err != nil {
		return err
	}
	return tw.WriteHeader(&tar.Header{
		Name:     "llama-b13368/libllama-common.1.dylib",
		Mode:     0o777,
		Typeflag: tar.TypeSymlink,
		Linkname: "libllama-common.1.2.0.dylib",
	})
}

func TestExtractRejectsEscapingHardlink(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "bad.tar.gz")
	if err := writeHardlinkArchive(archive, "../outside"); err != nil {
		t.Fatal(err)
	}
	if err := ExtractTarGz(archive, filepath.Join(dir, "out")); err == nil {
		t.Fatal("expected hardlink escape to fail")
	}
}

func TestExtractRejectsParentPath(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "bad.tar.gz")
	if err := writeNamedArchive(archive, "../escape.txt"); err != nil {
		t.Fatal(err)
	}
	if err := ExtractTarGz(archive, filepath.Join(dir, "out")); err == nil {
		t.Fatal("expected parent path to fail")
	}
}

func writeHardlinkArchive(path, linkname string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	gz := gzip.NewWriter(f)
	defer gz.Close()
	tw := tar.NewWriter(gz)
	defer tw.Close()
	return tw.WriteHeader(&tar.Header{
		Name:     "link",
		Typeflag: tar.TypeLink,
		Linkname: linkname,
	})
}

func writeNamedArchive(path, name string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	gz := gzip.NewWriter(f)
	defer gz.Close()
	tw := tar.NewWriter(gz)
	defer tw.Close()
	body := []byte("x")
	if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body))}); err != nil {
		return err
	}
	_, err = tw.Write(body)
	return err
}

func TestReceiptReadyRequiresFiles(t *testing.T) {
	dir := t.TempDir()
	if ReceiptReady(Receipt{Tag: ReleaseTag, BinaryPath: filepath.Join(dir, "missing"), ModelPath: filepath.Join(dir, "model")}) {
		t.Fatal("missing files should not be ready")
	}
}
