# Velr ontology for Go

Validate a YAML or JSON graph ontology, preview the constraints Velr can
enforce, and apply a reviewed plan. Install Go 1.25 or newer and enable cgo.

```sh
go get github.com/velr-ai/velr-go-driver/ontology
```

Save the example model from the [ontology guide][guide] as `assets.yaml`.
This program validates it and asks for confirmation before installing its rules.

```go
package main

import (
    "bufio"
    "fmt"
    "log"
    "os"
    "strings"

    velr "github.com/velr-ai/velr-go-driver"
    "github.com/velr-ai/velr-go-driver/ontology"
)

func main() {
    source, err := os.ReadFile("assets.yaml")
    if err != nil {
        log.Fatal(err)
    }
    validation, err := ontology.Validate(string(source))
    if err != nil {
        log.Fatal(err)
    }
    if validation.Model == nil {
        log.Fatalf("invalid model: %+v", validation.Diagnostics)
    }

    db, err := velr.Open("assets.db")
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    review, err := ontology.Plan(string(source), ontology.PlanOptions{
        DB: db, EnforceStructure: true,
    })
    if err != nil {
        log.Fatal(err)
    }
    if !review.CanApply() {
        log.Fatalf("cannot apply plan: %+v", review.Diagnostics)
    }
    for _, statement := range review.Statements {
        fmt.Println(statement)
    }
    fmt.Print("Apply these statements? [y/N] ")
    answer, err := bufio.NewReader(os.Stdin).ReadString('\n')
    if err != nil || !strings.EqualFold(strings.TrimSpace(answer), "y") {
        return
    }
    applied, err := ontology.Apply(db, review)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Committed %d schema statements\n", applied.Applied)
}
```

`Plan(source)` previews property rules offline. Use a connection opened with
`velr.OpenReadonly` to compare against an existing catalog, or pass an earlier
plan's snapshot through `PlanOptions.Snapshot`. Property rules include
existence, uniqueness, keys, and supported explicit property types.
`EnforceStructure` adds implied labels and relationship endpoint labels. The
[enforcement mapping][mapping] lists the exact rules and supported types.

Save the whole `OntologyPlan` if you want to review its JSON and apply it later.
`Apply` checks the current schema under a write transaction and commits all
statements together. A stale plan or edited statements are rejected. Use
`errors.As` with `*ontology.Error` to inspect rejection codes. Database errors
follow the Go driver's error contract.

Go releases with ontology enabled bundle its native library for all supported
platforms. If the library is absent, set `VELR_ONTOLOGY_LIBRARY` to a
compatible native ontology library.

[guide]: https://docs.rs/velr-ontology/latest/velr_ontology/guide/index.html#model-format
[mapping]: https://docs.rs/velr-ontology/latest/velr_ontology/guide/index.html#enforcement-mapping
