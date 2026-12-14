package velrimport

import (
	"bytes"
	"compress/gzip"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	velr "github.com/velr-ai/velr-go-driver"
)

func requireNativeImporter(t *testing.T) {
	t.Helper()
	if os.Getenv(libraryEnvironment) != "" || len(bundled.Compressed) != 0 {
		return
	}
	if os.Getenv("VELR_REQUIRE_GO_IMPORTER") == "1" {
		t.Fatalf("native importer is required: bundle it or set %s", libraryEnvironment)
	}
	t.Skipf("no embedded importer or %s development override", libraryEnvironment)
}

func writeFixture(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestImportCSVLoadsCompressedFilesAndQueriesGraph(t *testing.T) {
	requireNativeImporter(t)
	root := t.TempDir()
	people := filepath.Join(root, "pëople.csv.gz")
	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	if _, err := writer.Write([]byte("id:ID(people),name:string,:LABEL\n1,Ada,Person\n2,Lin,Person\n")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, people, compressed.String())
	knows := filepath.Join(root, "knows.csv")
	writeFixture(t, knows, ":START_ID(people),:END_ID(people),since:long,:TYPE\n1,2,2024,KNOWS\n")
	destination := filepath.Join(root, "gráph.db")
	report, err := ImportCSV(destination, CSVOptions{Files: []string{people, knows}})
	if err != nil {
		t.Fatal(err)
	}
	if report.Destination != destination || report.Nodes != 2 || report.Relationships != 1 ||
		report.Properties != 5 || report.Skipped != 0 || len(report.Warnings) != 0 {
		t.Fatalf("unexpected import report: %+v", report)
	}
	db, err := velr.OpenReadonly(destination)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rows, err := db.Query("MATCH (a:Person)-[r:KNOWS]->(b:Person) RETURN a.name AS fromName, b.name AS toName, r.since AS since")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0]["fromName"] != "Ada" || rows[0]["toName"] != "Lin" || rows[0]["since"] != int64(2024) {
		t.Fatalf("unexpected persisted relationship: %#v", rows)
	}
}

func TestImportCSVManifestOptionsAndFailedOverwrite(t *testing.T) {
	requireNativeImporter(t)
	root := t.TempDir()
	people := filepath.Join(root, "people.csv")
	writeFixture(t, people, ":ID|name:string\n1|Ada\n1|Lin\n")
	manifest := filepath.Join(root, "import.toml")
	writeFixture(t, manifest, `version = 1
skip_duplicate_nodes = true
[[nodes]]
labels = ["Person"]
files = ["people.csv"]
`)
	destination := filepath.Join(root, "graph.db")
	logfile := filepath.Join(root, "report.log")
	options := CSVOptions{Manifest: manifest, Delimiter: "|", ReportFile: logfile}
	report, err := ImportCSV(destination, options)
	if err != nil {
		t.Fatal(err)
	}
	if report.Nodes != 1 || report.Skipped != 1 || report.SkippedNodes != 1 {
		t.Fatalf("unexpected import report: %+v", report)
	}
	if log, err := os.ReadFile(logfile); err != nil || !bytes.Contains(log, []byte("Published")) {
		t.Fatalf("missing publication diagnostics: %q, %v", log, err)
	}
	before, err := os.ReadFile(destination)
	if err != nil {
		t.Fatal(err)
	}
	allowDuplicates := false
	options.SkipDuplicateNodes = &allowDuplicates
	options.Overwrite = true
	var failure *ImportError
	if _, err := ImportCSV(destination, options); !errors.As(err, &failure) || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("expected duplicate-node import error, got %v", err)
	}
	if after, err := os.ReadFile(destination); err != nil || !bytes.Equal(before, after) {
		t.Fatalf("failed overwrite changed the published database: %v", err)
	}
}

func TestImportCSVRejectsInvalidSourceBeforeLoading(t *testing.T) {
	for _, test := range []struct {
		name    string
		options CSVOptions
		message string
	}{
		{"missing", CSVOptions{}, "exactly one"},
		{"ambiguous", CSVOptions{Files: []string{"file"}, Manifest: "manifest"}, "exactly one"},
		{"empty", CSVOptions{Files: []string{}}, "at least one"},
		{"NUL path", CSVOptions{Files: []string{"bad\x00.csv"}}, "NUL"},
		{"delimiter", CSVOptions{Manifest: "manifest", Delimiter: "||"}, "single"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var failure *ImportError
			if _, err := ImportCSV("graph.db", test.options); !errors.As(err, &failure) || !strings.Contains(err.Error(), test.message) {
				t.Fatalf("expected %q import error, got %v", test.message, err)
			}
		})
	}
}
