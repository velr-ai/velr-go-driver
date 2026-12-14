// Package velrimport bulk loads local CSV files into a Velr database.
package velrimport

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/velr-ai/velr-go-driver/internal/addon"
)

const libraryEnvironment = "VELR_IMPORT_LIBRARY"

var bundled addon.Bundle

// CSVOptions selects either CSV files with embedded headers or a TOML manifest.
// Unset import settings inherit the manifest or file-source defaults.
type CSVOptions struct {
	// Files names one or more local CSV, gzip, or single-file ZIP sources.
	Files []string `json:"-"`
	// Manifest names a version 1 TOML manifest. Supply Files or Manifest.
	Manifest string `json:"-"`
	// Delimiter is an optional single character shared by all sources.
	Delimiter string `json:"delimiter,omitempty"`
	// MemoryBytes sets the cache and buffer budget. Zero inherits the manifest or 512 MiB default.
	MemoryBytes uint64 `json:"memory_bytes,omitempty"`
	// ReadBufferBytes sets the input buffer and maximum field size. Zero inherits the manifest or 4 MiB default.
	ReadBufferBytes uint64 `json:"read_buffer_bytes,omitempty"`
	// BadTolerance is the optional maximum total skipped entries. A pointer to zero rejects any skip.
	BadTolerance *uint64 `json:"bad_tolerance,omitempty"`
	// SkipDuplicateNodes keeps the first node with a given ID within its source group.
	SkipDuplicateNodes *bool `json:"skip_duplicate_nodes,omitempty"`
	// SkipBadRelationships skips relationships whose endpoints are missing.
	SkipBadRelationships *bool `json:"skip_bad_relationships,omitempty"`
	// ReportFile optionally captures diagnostics. An existing report is truncated.
	ReportFile string `json:"report_file,omitempty"`
	// Overwrite replaces a closed destination database after successful validation.
	Overwrite bool `json:"overwrite"`
}

// ImportReport gives publication details and counts for a successful import.
type ImportReport struct {
	// Destination is the absolute path of the published database.
	Destination          string `json:"destination"`
	Nodes                uint64 `json:"nodes"`
	Relationships        uint64 `json:"relationships"`
	Properties           uint64 `json:"properties"`
	Skipped              uint64 `json:"skipped"`
	SkippedNodes         uint64 `json:"skipped_nodes"`
	SkippedRelationships uint64 `json:"skipped_relationships"`
	ElapsedMillis        uint64 `json:"elapsed_millis"`
	// Warnings contains diagnostics raised after database publication.
	Warnings []string `json:"warnings"`
}

// ImportError describes an importer configuration, native loader, or import failure.
type ImportError struct {
	cause error
}

func (err *ImportError) Error() string { return "Velr CSV import: " + err.cause.Error() }

// Unwrap returns the underlying error.
func (err *ImportError) Unwrap() error { return err.cause }

type csvSource struct {
	Kind     string   `json:"kind"`
	Files    []string `json:"files,omitempty"`
	Manifest string   `json:"manifest,omitempty"`
}

type csvRequest struct {
	Command     string     `json:"command"`
	Destination string     `json:"destination"`
	Source      csvSource  `json:"source"`
	Options     CSVOptions `json:"options"`
}

// ImportCSV imports a graph, validates it, and publishes it at destination.
// Supply exactly one of CSVOptions.Files and CSVOptions.Manifest. Relative
// argument paths resolve from the working directory. Paths inside a manifest
// resolve from the manifest directory. The destination directory must exist.
// The published database can be opened by a matching driver when this returns.
func ImportCSV(destination string, options CSVOptions) (report ImportReport, err error) {
	defer func() {
		if err != nil {
			err = &ImportError{cause: err}
		}
	}()
	request, err := makeRequest(destination, options)
	if err != nil {
		return ImportReport{}, err
	}
	library, err := bundled.Resolve(os.Getenv(libraryEnvironment))
	if err != nil {
		return ImportReport{}, fmt.Errorf("resolve native importer: %w (set %s to use an existing library)", err, libraryEnvironment)
	}
	data, err := addon.Call(library, "velr_import", 1, request)
	if err != nil {
		return ImportReport{}, err
	}
	var response struct {
		Status  string        `json:"status"`
		Report  *ImportReport `json:"report"`
		Message string        `json:"message"`
	}
	if err := json.Unmarshal(data, &response); err != nil {
		return ImportReport{}, fmt.Errorf("decode native importer response: %w", err)
	}
	switch response.Status {
	case "error":
		return ImportReport{}, errors.New(response.Message)
	case "ok":
		if response.Report == nil {
			return ImportReport{}, errors.New("native importer returned no report")
		}
		return *response.Report, nil
	default:
		return ImportReport{}, fmt.Errorf("unexpected native importer response status %q", response.Status)
	}
}

func makeRequest(destination string, options CSVOptions) ([]byte, error) {
	if (options.Files == nil) == (options.Manifest == "") {
		return nil, errors.New("supply exactly one of Files and Manifest")
	}
	if !validPath(destination) {
		return nil, errors.New("destination must be a nonempty UTF-8 path without NUL bytes")
	}
	if options.ReportFile != "" && !validPath(options.ReportFile) {
		return nil, errors.New("ReportFile must be a UTF-8 path without NUL bytes")
	}
	if delimiter := options.Delimiter; delimiter != "" &&
		(!utf8.ValidString(delimiter) || utf8.RuneCountInString(delimiter) != 1 || delimiter == "\x00") {
		return nil, errors.New("Delimiter must be a single UTF-8 character")
	}
	source := csvSource{Kind: "manifest", Manifest: options.Manifest}
	if options.Files != nil {
		if len(options.Files) == 0 {
			return nil, errors.New("Files must contain at least one path")
		}
		for i, path := range options.Files {
			if !validPath(path) {
				return nil, fmt.Errorf("Files[%d] must be a nonempty UTF-8 path without NUL bytes", i)
			}
		}
		source = csvSource{Kind: "files", Files: options.Files}
	} else if !validPath(options.Manifest) {
		return nil, errors.New("Manifest must be a UTF-8 path without NUL bytes")
	}
	return json.Marshal(csvRequest{Command: "csv", Destination: destination, Source: source, Options: options})
}

func validPath(path string) bool {
	return path != "" && utf8.ValidString(path) && !strings.ContainsRune(path, 0)
}
