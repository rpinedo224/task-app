package runtime

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

func ExtractTarGz(archive, dest string) error {
	f, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()
	if err := os.MkdirAll(dest, 0o700); err != nil {
		return err
	}
	cleanDest := filepath.Clean(dest)
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		name := filepath.Clean(hdr.Name)
		if name == "." {
			continue
		}
		if strings.HasPrefix(name, "..") {
			return fmt.Errorf("refusing tar path %s", hdr.Name)
		}
		target := filepath.Join(cleanDest, name)
		if !insideDir(cleanDest, target) {
			return fmt.Errorf("refusing tar path %s", hdr.Name)
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o700); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
				return err
			}
			mode := hdr.FileInfo().Mode()
			if mode&0o111 != 0 {
				mode = 0o700
			} else {
				mode = 0o600
			}
			if err := writeExtractedFile(target, mode, tr); err != nil {
				return err
			}
		case tar.TypeSymlink:
			if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
				return err
			}
			if filepath.IsAbs(hdr.Linkname) || strings.Contains(hdr.Linkname, "..") {
				return fmt.Errorf("refusing tar symlink %s", hdr.Name)
			}
			_ = os.Remove(target)
			if err := os.Symlink(hdr.Linkname, target); err != nil {
				return err
			}
		case tar.TypeLink:
			linkName := filepath.Clean(hdr.Linkname)
			if filepath.IsAbs(hdr.Linkname) || strings.HasPrefix(linkName, "..") {
				return fmt.Errorf("refusing tar hardlink %s", hdr.Name)
			}
			link := filepath.Join(cleanDest, linkName)
			if !insideDir(cleanDest, link) {
				return fmt.Errorf("refusing tar hardlink %s", hdr.Name)
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
				return err
			}
			_ = os.Remove(target)
			if err := os.Link(link, target); err != nil {
				return err
			}
		}
	}
}

func insideDir(dest, target string) bool {
	return target == dest || strings.HasPrefix(target, dest+string(os.PathSeparator))
}

func writeExtractedFile(target string, mode os.FileMode, src io.Reader) error {
	_ = os.Remove(target)
	fd, err := unix.Open(target, unix.O_CREAT|unix.O_TRUNC|unix.O_WRONLY|unix.O_NOFOLLOW, uint32(mode))
	if err != nil {
		return err
	}
	out := os.NewFile(uintptr(fd), target)
	if _, err := io.Copy(out, src); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

func FindLlamaServer(root string) (string, error) {
	var found string
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && info.Name() == "llama-server" {
			found = path
			return io.EOF
		}
		return nil
	})
	if err != nil && err != io.EOF {
		return "", err
	}
	if found == "" {
		return "", fmt.Errorf("llama-server missing in %s", root)
	}
	return found, nil
}
