package velr

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBundledRuntimeDigestMetadata(t *testing.T) {
	if len(embeddedRuntime) == 0 {
		t.Skip("no bundled runtime on this platform")
	}
	archive, err := gzip.NewReader(bytes.NewReader(embeddedRuntime))
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	digest := sha256.New()
	if _, err := io.Copy(digest, archive); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprintf("%x", digest.Sum(nil)); got != strings.TrimSpace(embeddedRuntimeSHA256) {
		t.Fatalf("bundled runtime SHA-256 = %s, metadata = %q; regenerate the runtime bundle", got, embeddedRuntimeSHA256)
	}
}

func TestBundledRuntimeCacheBeforeDecompression(t *testing.T) {
	library := []byte("test Velr native library")
	sum := sha256.Sum256(library)
	digest := fmt.Sprintf("%x\n", sum)
	base := t.TempDir()
	const filename = "test-library"
	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	if _, err := writer.Write(library); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	path, err := resolveBundledRuntimeInCacheDir(compressed.Bytes(), digest, filename, base)
	if err != nil {
		t.Fatal(err)
	}
	// Invalid gzip can only succeed if the verified cache bypasses decompression.
	got, err := resolveBundledRuntimeInCacheDir([]byte("not gzip"), digest, filename, base)
	if err != nil || got != path {
		t.Fatalf("warm cache = %q, %v; want %q", got, err, path)
	}
	if err := os.WriteFile(path, []byte("corrupted cache"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err = resolveBundledRuntimeInCacheDir(compressed.Bytes(), digest, filename, base)
	if err != nil || got != path {
		t.Fatalf("cache repair = %q, %v; want %q", got, err, path)
	}
	if data, err := os.ReadFile(path); err != nil || !bytes.Equal(data, library) {
		t.Fatalf("repaired cache = %q, %v", data, err)
	}
	wrong := sha256.Sum256([]byte("different library"))
	if path, err := resolveBundledRuntimeInCacheDir(compressed.Bytes(), fmt.Sprintf("%x", wrong), filename, t.TempDir()); err == nil || path != "" {
		t.Fatalf("mismatched metadata accepted: %q, %v", path, err)
	}
	if path, err := resolveBundledRuntimeInCacheDir(compressed.Bytes(), "invalid digest", filename, t.TempDir()); err == nil || path != "" {
		t.Fatalf("invalid metadata accepted: %q, %v", path, err)
	}
}

func TestRuntimeCacheFallbackIsPrivate(t *testing.T) {
	if os.PathSeparator == '\\' {
		t.Skip("Windows uses LocalAppData for the user cache")
	}
	t.Setenv("VELR_CACHE_DIR", "")
	t.Setenv("XDG_CACHE_HOME", "")
	t.Setenv("HOME", "")
	temporaryBase := t.TempDir()
	t.Setenv("TMPDIR", temporaryBase)
	base, err := runtimeCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(base) != temporaryBase || !strings.HasPrefix(filepath.Base(base), "velr-go-runtime-") {
		t.Fatalf("fallback is not a private temporary directory: %q", base)
	}
	info, err := os.Stat(base)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o700 {
		t.Fatalf("fallback permissions = %o, want 700", info.Mode().Perm())
	}
}
