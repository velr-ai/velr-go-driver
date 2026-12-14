package addon

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
)

func testBundle(t *testing.T, data []byte) Bundle {
	t.Helper()
	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	if _, err := writer.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	return Bundle{Compressed: compressed.Bytes(), SHA256: hex.EncodeToString(sum[:]), Filename: "test-library"}
}

func TestBundleOverride(t *testing.T) {
	path := filepath.Join(t.TempDir(), "librário")
	if err := os.WriteFile(path, []byte("library"), 0o600); err != nil {
		t.Fatal(err)
	}
	var bundle Bundle
	if _, err := bundle.Resolve(""); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("Resolve without a bundle: %v", err)
	}
	if got, err := bundle.Resolve(path); err != nil || got != path {
		t.Fatalf("Resolve with an override = %q, %v", got, err)
	}
	if _, err := bundle.Resolve(filepath.Dir(path)); err == nil {
		t.Fatal("Resolve accepted a directory override")
	}
}

func TestBundleRecoversFromCorruptCache(t *testing.T) {
	t.Setenv("VELR_CACHE_DIR", t.TempDir())
	data := []byte("verified library bytes")
	bundle := testBundle(t, data)
	path, err := bundle.Resolve("")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("corrupt cache"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := bundle.Resolve(""); err != nil || got != path {
		t.Fatalf("Resolve with a corrupted cache = %q, %v", got, err)
	}
	if actual, err := os.ReadFile(path); err != nil || !bytes.Equal(actual, data) {
		t.Fatalf("restored library = %q, %v", actual, err)
	}
	bad := testBundle(t, []byte("other library"))
	bad.Compressed = bundle.Compressed
	if _, err := bad.Resolve(""); err == nil {
		t.Fatal("Resolve accepted a library with an invalid checksum")
	}
}

func TestBundleConcurrentProcesses(t *testing.T) {
	const child = "VELR_GO_ADDON_TEST_CACHE_CHILD"
	worker := os.Getenv(child) == "1"
	data := bytes.Repeat([]byte("parallel add-on extraction\n"), 65_536)
	bundle := testBundle(t, data)
	if !worker {
		t.Setenv("VELR_CACHE_DIR", t.TempDir())
		t.Setenv(child, "1")
		executable, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		var workers sync.WaitGroup
		for i := 0; i < 6; i++ {
			workers.Add(1)
			go func() {
				defer workers.Done()
				command := exec.Command(executable, "-test.run=^TestBundleConcurrentProcesses$")
				if result, err := command.CombinedOutput(); err != nil {
					t.Errorf("cache worker: %v\n%s", err, result)
				}
			}()
		}
		workers.Wait()
	}
	path, err := bundle.Resolve("")
	if err != nil {
		t.Fatal(err)
	}
	if actual, err := os.ReadFile(path); err != nil || !bytes.Equal(actual, data) {
		t.Fatalf("cache contains an unexpected payload: %v", err)
	}
	if worker {
		// Each worker only checks the published bytes. Its siblings can still
		// have private temporary files beside the final path.
		return
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 1 || entries[0].Name() != bundle.Filename {
		t.Fatalf("cache directory = %v, %v", entries, err)
	}
}
