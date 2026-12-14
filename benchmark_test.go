package velr

import "testing"

func BenchmarkRunScalar(b *testing.B) {
	db, err := OpenInMemory()
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()
	if err := db.Run("RETURN 1"); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := db.Run("RETURN 1"); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRowsNextScalar(b *testing.B) {
	db, err := OpenInMemory()
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()
	table, err := db.ExecOneWithParams("UNWIND range(1, $count) AS n RETURN n", Params{"count": int64(b.N) + 1})
	if err != nil {
		b.Fatal(err)
	}
	defer table.Close()
	rows, err := table.Rows()
	if err != nil {
		b.Fatal(err)
	}
	defer rows.Close()
	// The first fetch starts deferred execution. Measure subsequent cursor
	// calls separately from statement setup and initial execution.
	if row, err := rows.Next(); err != nil || row == nil {
		b.Fatalf("initial row: %v, %v", row, err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if row, err := rows.Next(); err != nil || row == nil {
			b.Fatalf("row %d: %v, %v", i, row, err)
		}
	}
}

func BenchmarkBundledRuntimeCacheHit(b *testing.B) {
	if _, ok := currentRuntimePlatform(); !ok {
		b.Skip("no bundled runtime on this platform")
	}
	b.Setenv("VELR_CACHE_DIR", b.TempDir())
	if _, err := resolveBundledRuntime(); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := resolveBundledRuntime(); err != nil {
			b.Fatal(err)
		}
	}
}
