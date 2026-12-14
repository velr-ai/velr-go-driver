package velr

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"testing"
	"time"
)

// Keep native lifetime regressions in child processes so a native abort is
// reported as a failed case rather than terminating the whole test suite.
func TestLifecycleSafety(t *testing.T) {
	for _, name := range []string{
		"parent-gc", "table-close", "stream-close", "database-close",
		"transaction-close", "transaction-database-close", "transaction-completion-busy",
		"single-cursor", "concurrent-queries", "concurrent-rows-close",
		"close-during-cancellation", "leaked-cursors", "savepoint-order",
		"savepoint-gc",
	} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestLifecycleHelperProcess$", "-test.timeout=20s")
			cmd.Env = append(os.Environ(), "VELR_GO_LIFECYCLE_CASE="+name)
			out, err := cmd.CombinedOutput()
			if ctx.Err() != nil {
				t.Fatalf("lifecycle subprocess timed out: %v\n%s", ctx.Err(), out)
			}
			if err != nil {
				t.Fatalf("lifecycle subprocess failed: %v\n%s", err, out)
			}
		})
	}
}

func TestLifecycleHelperProcess(t *testing.T) {
	switch name := os.Getenv("VELR_GO_LIFECYCLE_CASE"); name {
	case "":
		t.Skip("run by TestLifecycleSafety")
	case "parent-gc":
		lifecycleParentGC(t)
	case "table-close", "stream-close", "database-close":
		lifecycleParentClose(t, name)
	case "transaction-close", "transaction-database-close":
		lifecycleTransactionClose(t, name == "transaction-database-close")
	case "transaction-completion-busy":
		lifecycleTransactionCompletionBusy(t)
	case "single-cursor":
		lifecycleSingleCursor(t)
	case "savepoint-order":
		lifecycleSavepointOrder(t)
	case "savepoint-gc":
		lifecycleSavepointGC(t)
	case "concurrent-queries":
		lifecycleConcurrentQueries(t)
	case "concurrent-rows-close":
		lifecycleConcurrentRowsClose(t)
	case "close-during-cancellation":
		lifecycleCloseDuringCancellation(t)
	case "leaked-cursors":
		lifecycleLeakedCursors(t)
	default:
		t.Fatalf("unknown lifecycle case %q", name)
	}
}

func lifecycleDB(t *testing.T) *DB {
	t.Helper()
	db, err := OpenInMemory()
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func lifecycleClosed(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, ErrClosed) {
		t.Fatalf("operation returned %v, want ErrClosed", err)
	}
}

func lifecycleCollectGC() {
	for i := 0; i < 3; i++ {
		runtime.GC()
		runtime.Gosched()
		time.Sleep(10 * time.Millisecond)
	}
}

func lifecycleParentGC(t *testing.T) {
	// Only the cursor escapes. Its entire native dependency chain must stay
	// alive even though the application no longer references DB or Table.
	rows := func() *Rows {
		db := lifecycleDB(t)
		table := mustExecOne(t, db, "UNWIND range(1, 1000) AS n RETURN n, 'row-' + toString(n)")
		return mustRows(t, table)
	}()
	defer rows.Close()
	lifecycleCollectGC()
	for want := int64(1); want <= 1000; want++ {
		row, err := rows.Next()
		if err != nil || len(row) != 2 || row[0].Int64 != want || string(row[1].Bytes) != fmt.Sprint("row-", want) {
			t.Fatalf("row %d = %#v, %v", want, row, err)
		}
	}
	if row, err := rows.Next(); err != nil || row != nil {
		t.Fatalf("EOF = %#v, %v", row, err)
	}
}

func lifecycleParentClose(t *testing.T, parent string) {
	db := lifecycleDB(t)
	defer db.Close()
	var stream *Stream
	var table *Table
	if parent == "stream-close" {
		var err error
		stream, err = db.Exec("UNWIND range(1, 1000) AS n RETURN n")
		if err != nil {
			t.Fatal(err)
		}
		defer stream.Close()
		table, err = stream.NextTable()
		if err != nil || table == nil {
			t.Fatalf("first table = %v, %v", table, err)
		}
	} else {
		table = mustExecOne(t, db, "UNWIND range(1, 1000) AS n RETURN n")
	}
	defer table.Close()
	rows := mustRows(t, table)
	defer rows.Close()
	if row, err := rows.Next(); err != nil || len(row) != 1 {
		t.Fatalf("first row = %v, %v", row, err)
	}
	var err error
	switch parent {
	case "table-close":
		err = table.Close()
	case "stream-close":
		err = stream.Close()
	case "database-close":
		err = db.Close()
	}
	if err != nil {
		t.Fatal(err)
	}
	_, err = rows.Next()
	lifecycleClosed(t, err)
	_, err = table.ColumnCount()
	lifecycleClosed(t, err)
	if parent == "stream-close" {
		_, err = stream.NextTable()
		lifecycleClosed(t, err)
	}
	if parent == "database-close" {
		lifecycleClosed(t, db.Run("RETURN 1"))
	}
	// Descendants must still be safely releasable after invalidation.
	mustRun(t, rows.Close())
	mustRun(t, rows.Close())
	mustRun(t, table.Close())
	if stream != nil {
		mustRun(t, stream.Close())
	}
	if parent != "database-close" {
		mustRun(t, db.Run("RETURN 1"))
	}
}

func lifecycleTransactionClose(t *testing.T, closeDatabase bool) {
	db := lifecycleDB(t)
	defer db.Close()
	tx, err := db.BeginTx()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Close()
	sp, err := tx.Savepoint()
	if err != nil {
		t.Fatal(err)
	}
	defer sp.Close()
	stream, err := tx.Exec("UNWIND range(1, 1000) AS n RETURN n")
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	table, err := stream.NextTable()
	if err != nil || table == nil {
		t.Fatalf("first transaction table = %v, %v", table, err)
	}
	defer table.Close()
	rows := mustRows(t, table)
	defer rows.Close()
	if closeDatabase {
		mustRun(t, db.Close())
	} else {
		mustRun(t, tx.Close())
	}
	lifecycleClosed(t, tx.Run("RETURN 1"))
	_, err = stream.NextTable()
	lifecycleClosed(t, err)
	_, err = rows.Next()
	lifecycleClosed(t, err)
	lifecycleClosed(t, sp.Release())
	mustRun(t, rows.Close())
	mustRun(t, table.Close())
	mustRun(t, stream.Close())
	mustRun(t, sp.Close())
	mustRun(t, tx.Close())
	if !closeDatabase {
		mustRun(t, db.Run("RETURN 1"))
	}
}

func lifecycleTransactionCompletionBusy(t *testing.T) {
	db := lifecycleDB(t)
	defer db.Close()
	for _, commit := range []bool{true, false} {
		tx, err := db.BeginTx()
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Close()
		mustRun(t, tx.RunWithParams("CREATE (:LifecycleTx {committed: $commit})", Params{"commit": commit}))
		table, err := tx.ExecOne("UNWIND range(1, 1000) AS n RETURN n")
		if err != nil {
			t.Fatal(err)
		}
		defer table.Close()
		rows := mustRows(t, table)
		defer rows.Close()
		if err := tx.Commit(); !errors.Is(err, ErrConnBusy) {
			t.Fatalf("Commit with live result returned %v, want ErrConnBusy", err)
		}
		if err := tx.Rollback(); !errors.Is(err, ErrConnBusy) {
			t.Fatalf("Rollback with live result returned %v, want ErrConnBusy", err)
		}
		if row, err := rows.Next(); err != nil || len(row) != 1 || row[0].Int64 != 1 {
			t.Fatalf("busy completion invalidated result: %v, %v", row, err)
		}
		mustRun(t, rows.Close())
		mustRun(t, table.Close())
		if commit {
			mustRun(t, tx.Commit())
		} else {
			mustRun(t, tx.Rollback())
		}
		if err := tx.Run("RETURN 1"); !errors.Is(err, ErrTxDone) {
			t.Fatalf("completed transaction returned %v, want ErrTxDone", err)
		}
	}
	assertCount(t, db, "MATCH (n:LifecycleTx {committed: true}) RETURN count(n) AS c", 1)
	assertCount(t, db, "MATCH (n:LifecycleTx {committed: false}) RETURN count(n) AS c", 0)
}

func lifecycleSingleCursor(t *testing.T) {
	db := lifecycleDB(t)
	defer db.Close()
	table := mustExecOne(t, db, "UNWIND range(1, 10) AS n RETURN n")
	defer table.Close()
	rows := mustRows(t, table)
	defer rows.Close()
	if _, err := table.Rows(); !errors.Is(err, ErrConnBusy) {
		t.Fatalf("second cursor returned %v, want ErrConnBusy", err)
	}
	if _, err := table.ToArrowIPC(); !errors.Is(err, ErrConnBusy) {
		t.Fatalf("Arrow export with live cursor returned %v, want ErrConnBusy", err)
	}
	mustRun(t, rows.Close())
	second := mustRows(t, table)
	if row, err := second.Next(); err != nil || len(row) != 1 || row[0].Int64 != 1 {
		t.Fatalf("reopened cursor = %v, %v", row, err)
	}
	mustRun(t, second.Close())
	if data, err := table.ToArrowIPC(); err != nil || len(data) == 0 {
		t.Fatalf("Arrow export after cursor Close = %d bytes, %v", len(data), err)
	}
}

func lifecycleSavepointOrder(t *testing.T) {
	db := lifecycleDB(t)
	defer db.Close()
	tx, err := db.BeginTx()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Close()
	outer, err := tx.SavepointNamed("outer")
	if err != nil {
		t.Fatal(err)
	}
	first, err := tx.Savepoint()
	if err != nil {
		t.Fatal(err)
	}
	second, err := tx.Savepoint()
	if err != nil {
		t.Fatal(err)
	}
	for _, err := range []error{outer.Close(), first.Close(), tx.ReleaseSavepoint("outer"), first.Release()} {
		if !errors.Is(err, ErrConnBusy) {
			t.Fatalf("out-of-order savepoint completion returned %v, want ErrConnBusy", err)
		}
	}
	mustRun(t, second.Release())
	mustRun(t, first.Release())
	table, err := tx.ExecOne("UNWIND range(1, 100) AS n RETURN n")
	if err != nil {
		t.Fatal(err)
	}
	rows := mustRows(t, table)
	for _, err := range []error{outer.Close(), outer.Release(), outer.Rollback(), tx.ReleaseSavepoint("outer")} {
		if !errors.Is(err, ErrConnBusy) {
			t.Fatalf("savepoint completion with live result returned %v, want ErrConnBusy", err)
		}
	}
	if row, err := rows.Next(); err != nil || len(row) != 1 || row[0].Int64 != 1 {
		t.Fatalf("busy savepoint completion invalidated cursor: %v, %v", row, err)
	}
	mustRun(t, rows.Close())
	mustRun(t, table.Close())
	mustRun(t, outer.Release())
	// A discarded anonymous wrapper remains transaction-owned until the
	// transaction closes; GC must not roll it back under newer live scopes.
	func() {
		if _, err := tx.Savepoint(); err != nil {
			t.Fatal(err)
		}
	}()
	lifecycleCollectGC()
	if err := tx.Commit(); !errors.Is(err, ErrConnBusy) {
		t.Fatalf("Commit with abandoned anonymous scope = %v, want ErrConnBusy", err)
	}
	mustRun(t, tx.Close())
	mustRun(t, db.Run("RETURN 1"))
}

func lifecycleSavepointGC(t *testing.T) {
	db := lifecycleDB(t)
	defer db.Close()
	func() {
		tx, err := db.BeginTx()
		if err != nil {
			t.Fatal(err)
		}
		mustRun(t, tx.Run("CREATE (:AbandonedScope)"))
		if _, err := tx.SavepointNamed("outer"); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Savepoint(); err != nil {
			t.Fatal(err)
		}
		mustRun(t, tx.Run("CREATE (:AbandonedScope)"))
	}()
	// Native state ownership may contain cycles, but it must not retain the
	// finalizable Tx wrapper. Its finalizer owns all abandoned savepoints.
	lifecycleCollectGC()
	assertCount(t, db, "MATCH (n:AbandonedScope) RETURN count(n) AS c", 0)
}

func lifecycleConcurrentQueries(t *testing.T) {
	db := lifecycleDB(t)
	defer db.Close()
	const goroutines, queries = 8, 40
	errs := make(chan error, goroutines)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for worker := 0; worker < goroutines; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			<-start
			for i := 0; i < queries; i++ {
				want := int64(worker*queries + i)
				rows, err := db.QueryWithParams("RETURN $n AS n", Params{"n": want})
				if err != nil {
					errs <- err
					return
				}
				if len(rows) != 1 || rows[0]["n"] != want {
					errs <- fmt.Errorf("query %d returned %#v", want, rows)
					return
				}
			}
		}(worker)
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

func lifecycleConcurrentRowsClose(t *testing.T) {
	db := lifecycleDB(t)
	defer db.Close()
	table := mustExecOne(t, db, "UNWIND range(1, 10000) AS n RETURN n")
	defer table.Close()
	rows := mustRows(t, table)
	defer rows.Close()
	// Confirm there is a live cursor before racing further reads and Close.
	if row, err := rows.Next(); err != nil || len(row) != 1 || row[0].Int64 != 1 {
		t.Fatalf("first row = %v, %v", row, err)
	}
	start := make(chan struct{})
	errs := make(chan error, 3)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for {
				row, err := rows.Next()
				if errors.Is(err, ErrClosed) || (err == nil && row == nil) {
					return
				}
				if err != nil {
					errs <- err
					return
				}
				if len(row) != 1 || row[0].Int64 < 2 || row[0].Int64 > 10000 {
					errs <- fmt.Errorf("invalid concurrent row %#v", row)
					return
				}
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		runtime.Gosched()
		if err := rows.Close(); err != nil {
			errs <- err
		}
	}()
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	_, err := rows.Next()
	lifecycleClosed(t, err)
}

func lifecycleCloseDuringCancellation(t *testing.T) {
	requireQueryControl(t)
	db := lifecycleDB(t)
	defer db.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		result <- db.RunContext(ctx, "UNWIND range(1, 100000) AS a UNWIND range(1, 100000) AS b RETURN sum(a * b)")
	}()
	// The deliberately large aggregate remains in native execution until
	// interrupted. Close must wait without preventing cancellation.
	time.Sleep(30 * time.Millisecond)
	closed := make(chan error, 1)
	go func() { closed <- db.Close() }()
	time.Sleep(20 * time.Millisecond)
	cancel()
	if err := <-result; !errors.Is(err, context.Canceled) {
		t.Fatalf("query returned %v, want context.Canceled", err)
	}
	if err := <-closed; err != nil {
		t.Fatal(err)
	}
	lifecycleClosed(t, db.Run("RETURN 1"))
}

func lifecycleLeakedCursors(t *testing.T) {
	db := lifecycleDB(t)
	defer db.Close()
	for i := 0; i < 100; i++ {
		func() {
			table := mustExecOne(t, db, "UNWIND range(1, 1000) AS n RETURN n, 'row-' + toString(n)")
			rows := mustRows(t, table)
			if row, err := rows.Next(); err != nil || len(row) != 2 {
				t.Fatalf("leaked cursor first row = %v, %v", row, err)
			}
		}()
		if i%5 == 0 {
			runtime.GC()
		}
		mustRun(t, db.Run("RETURN 1"))
	}
	lifecycleCollectGC()
	mustRun(t, db.Run("RETURN 1"))
}
