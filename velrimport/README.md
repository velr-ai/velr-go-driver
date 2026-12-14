# Velr CSV import for Go

`velrimport` bulk loads local CSV files into a Velr database. Open the published database with the Velr Go driver once the import returns.

```shell
go get github.com/velr-ai/velr-go-driver/velrimport
```

Go releases with the importer enabled bundle its native library for macOS and
Linux with glibc on x86-64 and ARM64, and Windows on x86-64. The Go package uses
cgo. If the library is absent, set `VELR_IMPORT_LIBRARY` to a compatible native
importer.

## Import CSV files

Save `people.csv` and `knows.csv` with these headers and rows.

```csv
id:ID(people),name:string,:LABEL
1,Ada,Person
2,Lin,Person
```

```csv
:START_ID(people),:END_ID(people),since:long,:TYPE
1,2,2024,KNOWS
```

```go
package main

import (
    "fmt"
    "log"

    "github.com/velr-ai/velr-go-driver/velrimport"
)

func main() {
    report, err := velrimport.ImportCSV("graph.db", velrimport.CSVOptions{
        Files: []string{"people.csv", "knows.csv"},
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Imported %d nodes and %d relationships into %s\n",
        report.Nodes, report.Relationships, report.Destination)
}
```

Supply at least one node file. The examples share the `people` ID group across the nodes and relationship endpoints. Input files may be UTF-8 CSV, gzip, or unencrypted ZIP archives containing a single stored or deflated CSV.

## Import a manifest

Set `CSVOptions.Manifest` to a version 1 TOML manifest to group file parts, specify separate headers, assign fixed labels or relationship types, and configure CSV settings. Manifest source paths resolve from the manifest directory. Paths passed to `ImportCSV` resolve from the working directory. Explicit options override manifest settings.

Use `Delimiter` to choose a common field separator. `MemoryBytes` sets the cache and buffer budget, and `ReadBufferBytes` sets the input buffer and maximum field size. `SkipDuplicateNodes`, `SkipBadRelationships`, and `BadTolerance` control skipped entries. A pointer to `false` or zero explicitly overrides the manifest value.

The destination's parent directory must exist and have room for temporary import files. Use `Overwrite` to replace an existing database after closing its connections. A failed import before publication preserves the existing database. Set `ReportFile` to capture diagnostics in a separate file.

`ImportReport` provides the absolute database path, counts, elapsed milliseconds, and warnings from operations after publication. Use `errors.As` with `*velrimport.ImportError` to identify importer failures.
