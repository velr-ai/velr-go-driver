// Package gds enables Graph Data Science procedures and functions in Velr.
package gds

import (
	"fmt"
	"os"

	velr "github.com/velr-ai/velr-go-driver"
	"github.com/velr-ai/velr-go-driver/internal/addon"
)

// DefaultMemoryLimitBytes is the per-connection budget for managed GDS allocations.
const DefaultMemoryLimitBytes = 512 * 1024 * 1024

type settings struct {
	memoryLimitBytes uint
}

// Option configures GDS on a new connection.
type Option func(*settings)

// WithMemoryLimitBytes sets a positive budget for retained graph data and working memory.
func WithMemoryLimitBytes(bytes uint) Option {
	return func(config *settings) { config.memoryLimitBytes = bytes }
}

var bundled addon.Bundle

// Extension resolves the trusted native GDS library for use with Velr's
// extension-aware open functions. VELR_GDS_LIBRARY may name a matching library
// in place of the GDS library bundled with the package.
func Extension(options ...Option) (velr.Extension, error) {
	config := settings{memoryLimitBytes: DefaultMemoryLimitBytes}
	for _, option := range options {
		if option != nil {
			option(&config)
		}
	}
	if config.memoryLimitBytes == 0 {
		const message = "velr-gds: GDS memory limit must be positive"
		return velr.Extension{}, &velr.Error{Code: velr.CodeArgument, Kind: "argument", Message: message, Report: message}
	}
	path, err := bundled.Resolve(os.Getenv("VELR_GDS_LIBRARY"))
	if err != nil {
		return velr.Extension{}, fmt.Errorf("velr-gds: %w", err)
	}
	return velr.Extension{Path: path, MemoryLimitBytes: config.memoryLimitBytes}, nil
}

// Open opens or creates a writable file-backed Velr database with GDS enabled.
func Open(path string, options ...Option) (*velr.DB, error) {
	extension, err := Extension(options...)
	if err != nil {
		return nil, err
	}
	return velr.OpenWithExtensions(path, extension)
}

// OpenInMemory opens an ephemeral Velr database with GDS enabled.
func OpenInMemory(options ...Option) (*velr.DB, error) {
	extension, err := Extension(options...)
	if err != nil {
		return nil, err
	}
	return velr.OpenInMemoryWithExtensions(extension)
}

// OpenReadonly opens an existing Velr database read-only with GDS enabled.
// GDS projections live on this connection. Procedures that write graph data
// require a writable connection.
func OpenReadonly(path string, options ...Option) (*velr.DB, error) {
	extension, err := Extension(options...)
	if err != nil {
		return nil, err
	}
	return velr.OpenReadonlyWithExtensions(path, extension)
}
