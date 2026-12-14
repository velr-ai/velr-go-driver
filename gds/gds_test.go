package gds_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	velr "github.com/velr-ai/velr-go-driver"
	"github.com/velr-ai/velr-go-driver/gds"
	"github.com/velr-ai/velr-go-driver/internal/addon"
)

func requireGDS(t *testing.T) {
	t.Helper()
	if _, err := gds.Extension(); err != nil {
		if errors.Is(err, addon.ErrUnavailable) && os.Getenv("VELR_REQUIRE_GO_GDS") != "1" {
			t.Skip("GDS library unavailable; set VELR_GDS_LIBRARY to run this test")
		}
		t.Fatal(err)
	}
}

func TestExtensionErrors(t *testing.T) {
	t.Setenv("VELR_GDS_LIBRARY", filepath.Join(t.TempDir(), "missing-library"))
	_, err := gds.OpenInMemory(gds.WithMemoryLimitBytes(0))
	var diagnostic *velr.Error
	if !errors.As(err, &diagnostic) || diagnostic.Code != velr.CodeArgument {
		t.Fatalf("zero memory limit error = %v, want CodeArgument", err)
	}
	if _, err := gds.OpenInMemory(); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing library error = %v, want fs.ErrNotExist", err)
	}
}

func TestGDSFileAndReadonly(t *testing.T) {
	requireGDS(t)
	path := filepath.Join(t.TempDir(), "routes.db")
	writer, err := gds.Open(path, gds.WithMemoryLimitBytes(64<<20))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = writer.Close() })
	if err := writer.Run(`CREATE (a:Point {rank:0}), (b:Point {rank:1}), (c:Point {rank:2}),
		(a)-[:ROUTE {cost:0.5}]->(b), (b)-[:ROUTE {cost:1.25}]->(c), (a)-[:ROUTE {cost:5.0}]->(c)`); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	reader, err := gds.OpenReadonly(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reader.Close() })
	if err := reader.Run(`CALL gds.graph.project('routes', 'Point', {ROUTE:{properties:'cost'}})`); err != nil {
		t.Fatal(err)
	}
	rows, err := reader.Query(`MATCH (a:Point {rank:0}), (c:Point {rank:2})
		CALL gds.shortestPath.dijkstra.stream('routes', {
			sourceNode:id(a), targetNodes:[id(c)], relationshipWeightProperty:'cost'
		}) YIELD totalCost, path RETURN totalCost, length(path) AS hops`)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0]["totalCost"] != 1.75 || rows[0]["hops"] != int64(2) {
		t.Fatalf("shortest path = %v, want one path with cost 1.75 and two hops", rows)
	}
	if err := reader.Run(`CREATE (:Point {rank:3})`); !errors.Is(err, velr.ErrReadOnly) {
		t.Fatalf("write through read-only GDS connection = %v, want ErrReadOnly", err)
	}
	other, err := gds.OpenReadonly(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = other.Close() })
	if rows, err := other.Query(`CALL gds.graph.exists('routes') YIELD exists RETURN exists`); err != nil || len(rows) != 1 || rows[0]["exists"] != false {
		t.Fatalf("second connection graph existence = %v, %v, want false", rows, err)
	}
}

func TestGDSInMemoryAndOptIn(t *testing.T) {
	requireGDS(t)
	db, err := gds.OpenInMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	rows, err := db.Query(`RETURN gds.version() AS version`)
	if err != nil || len(rows) != 1 {
		t.Fatalf("GDS version = %v, %v, want one row", rows, err)
	}
	if version, ok := rows[0]["version"].(string); !ok || version == "" {
		t.Fatalf("GDS version = %v, want a nonempty string", rows[0]["version"])
	}
	plain, err := velr.OpenInMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = plain.Close() })
	if _, err := plain.Query(`RETURN gds.version() AS version`); err == nil {
		t.Fatal("GDS is visible on a connection that did not opt in")
	}
}
