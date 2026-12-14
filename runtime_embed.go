package velr

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"strings"
)

func resolveBundledRuntime() (string, error) {
	platform, ok := currentRuntimePlatform()
	if !ok {
		return "", nil
	}

	base, err := runtimeCacheDir()
	if err != nil {
		return "", err
	}
	path, err := resolveBundledRuntimeInCacheDir(embeddedRuntime, embeddedRuntimeSHA256, platform.names[0], base)
	if err != nil {
		return "", runtimeCacheError(base, err)
	}
	return path, nil
}

func resolveBundledRuntimeInCacheDir(compressed []byte, digest, filename, base string) (string, error) {
	decoded, err := hex.DecodeString(strings.TrimSpace(digest))
	if err != nil || len(decoded) != sha256.Size {
		return "", fmt.Errorf("invalid bundled Velr runtime SHA-256 metadata")
	}
	var expected [sha256.Size]byte
	copy(expected[:], decoded)
	path := runtimeCachePath(base, filename, expected)
	if runtimeFileMatches(path, expected) {
		return path, nil
	}

	archive, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return "", fmt.Errorf("open bundled Velr runtime: %w", err)
	}
	defer archive.Close()

	library, err := io.ReadAll(archive)
	if err != nil {
		return "", fmt.Errorf("decompress bundled Velr runtime: %w", err)
	}
	if sha256.Sum256(library) != expected {
		return "", fmt.Errorf("bundled Velr runtime does not match its SHA-256 metadata")
	}
	return materializeRuntimeWithDigestInCacheDir(library, filename, base, expected)
}
