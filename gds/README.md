# Velr GDS for Go

Enable Graph Data Science on a Velr connection through
`github.com/velr-ai/velr-go-driver/gds`. Use the usual Velr Go query API to
project graphs and run algorithms.

```sh
go get github.com/velr-ai/velr-go-driver/gds
```

```go
db, err := gds.OpenInMemory(gds.WithMemoryLimitBytes(64 << 20))
if err != nil {
    log.Fatal(err)
}
defer db.Close()

rows, err := db.Query("RETURN gds.version() AS version")
if err != nil {
    log.Fatal(err)
}
fmt.Println(rows[0]["version"])
```

Use `gds.Open(path)` for a writable database or `gds.OpenReadonly(path)` for an
existing database opened read-only. Projections are private to each connection
and are released at close. Procedures that write graph data require a writable
connection. The default GDS memory budget is 512 MiB per connection.

Go releases with GDS enabled bundle its library for all supported platforms.
If the library is absent, set `VELR_GDS_LIBRARY` to a trusted GDS library built
for the same Velr runtime version. Use `gds.Extension()` with
`velr.OpenWithExtensions` when configuring multiple native extensions on one
connection.

See the [GDS procedure and function guide](https://docs.rs/velr-gds/latest/velr_gds/guide/index.html).
