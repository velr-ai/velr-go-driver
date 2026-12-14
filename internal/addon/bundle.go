// Package addon loads native libraries for the Velr Go add-ons.
package addon

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// ErrUnavailable means no bundle or explicit library path was supplied.
var ErrUnavailable = errors.New("native Velr add-on is unavailable")

// Bundle contains a platform-specific gzip library and the SHA-256 of its raw bytes.
type Bundle struct {
	Compressed []byte
	SHA256     string
	Filename   string
}

// Resolve returns the explicit library path or materializes a verified bundled copy.
func (bundle Bundle) Resolve(override string) (string, error) {
	if override != "" {
		path, err := filepath.Abs(override)
		if err != nil {
			return "", err
		}
		info, err := os.Stat(path)
		if err != nil {
			return "", err
		}
		if !info.Mode().IsRegular() {
			return "", fmt.Errorf("Velr add-on library %q is not a regular file", path)
		}
		return path, nil
	}
	if len(bundle.Compressed) == 0 {
		return "", fmt.Errorf("%w for %s/%s", ErrUnavailable, runtime.GOOS, runtime.GOARCH)
	}
	if !filepath.IsLocal(bundle.Filename) || bundle.Filename == "." ||
		strings.ContainsAny(bundle.Filename, "/\\:\x00") {
		return "", errors.New("invalid bundled Velr add-on filename")
	}
	expected, err := hex.DecodeString(strings.TrimSpace(bundle.SHA256))
	if err != nil || len(expected) != sha256.Size {
		return "", errors.New("invalid bundled Velr add-on SHA-256 metadata")
	}
	base, err := cacheDir()
	if err != nil {
		return "", fmt.Errorf("locate the Velr add-on cache: %w", err)
	}
	dir := filepath.Join(base, "velr", "go-addons", runtime.GOOS+"-"+runtime.GOARCH+"-"+hex.EncodeToString(expected))
	path := filepath.Join(dir, bundle.Filename)
	if err := bundle.materialize(path, expected); err != nil {
		return "", fmt.Errorf("extract bundled Velr add-on to %q: %w", path, err)
	}
	return path, nil
}

func cacheDir() (string, error) {
	if base := os.Getenv("VELR_CACHE_DIR"); base != "" {
		return filepath.Abs(base)
	}
	if base, err := os.UserCacheDir(); err == nil && base != "" {
		return filepath.Abs(base)
	}
	return os.MkdirTemp("", "velr-go-addons-")
}

func (bundle Bundle) materialize(path string, expected []byte) error {
	if fileMatches(path, expected) {
		return nil
	}
	archive, err := gzip.NewReader(bytes.NewReader(bundle.Compressed))
	if err != nil {
		return fmt.Errorf("open compressed library: %w", err)
	}
	defer archive.Close()
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	temp, err := os.CreateTemp(dir, filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	defer temp.Close()

	hash := sha256.New()
	if _, err := io.Copy(io.MultiWriter(temp, hash), archive); err != nil {
		return fmt.Errorf("decompress library: %w", err)
	}
	if !bytes.Equal(hash.Sum(nil), expected) {
		return errors.New("bundled library does not match its SHA-256 metadata")
	}
	if err := temp.Sync(); err != nil {
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(temp.Name(), 0o755); err != nil {
		return err
	}
	// Other processes may have published the same verified file while we wrote it.
	if fileMatches(path, expected) {
		return nil
	}
	if err := os.Rename(temp.Name(), path); err != nil && !fileMatches(path, expected) {
		return err
	}
	if !fileMatches(path, expected) {
		return errors.New("materialized library failed content verification")
	}
	return nil
}

func fileMatches(path string, expected []byte) bool {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	hash := sha256.New()
	_, err = io.Copy(hash, file)
	return err == nil && bytes.Equal(hash.Sum(nil), expected)
}
