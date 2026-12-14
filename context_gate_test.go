package velr

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type gateWaitingContext struct {
	context.Context
	waiting chan struct{}
	once    sync.Once
}

func (ctx *gateWaitingContext) Done() <-chan struct{} {
	ctx.once.Do(func() { close(ctx.waiting) })
	return ctx.Context.Done()
}

func TestQueryContextWhileConnectionBusy(t *testing.T) {
	for _, transaction := range []bool{false, true} {
		name := "DB"
		if transaction {
			name = "Tx"
		}
		t.Run(name, func(t *testing.T) {
			db := openSmokeDB(t)
			defer db.Close()
			query := db.QueryContext
			if transaction {
				tx, err := db.BeginTx()
				if err != nil {
					t.Fatal(err)
				}
				defer tx.Close()
				query = tx.QueryContext
			}

			// Hold the same gate used by a native operation without depending on
			// machine speed or requiring a deliberately expensive query.
			db.h.conn.mu.Lock()
			defer db.h.conn.mu.Unlock()
			for _, deadline := range []bool{false, true} {
				var ctx context.Context
				var cancel context.CancelFunc
				want := context.Canceled
				if deadline {
					ctx, cancel = context.WithTimeout(context.Background(), 100*time.Millisecond)
					want = context.DeadlineExceeded
				} else {
					ctx, cancel = context.WithCancel(context.Background())
				}
				waiting := &gateWaitingContext{Context: ctx, waiting: make(chan struct{})}
				result := make(chan error, 1)
				go func() {
					_, err := query(waiting, "RETURN 1 AS value")
					result <- err
				}()
				select {
				case <-waiting.waiting:
				case <-time.After(2 * time.Second):
					cancel()
					t.Fatal("query did not reach the context-aware gate wait")
				}
				if !deadline {
					cancel()
				}
				select {
				case err := <-result:
					if !errors.Is(err, want) {
						t.Fatalf("queued query = %v, want %v", err, want)
					}
				case <-time.After(2 * time.Second):
					t.Fatal("queued query did not stop while the connection gate remained held")
				}
				cancel()
			}
		})
	}
}

func TestConnectionGateCanceledWaitLeavesGateUsable(t *testing.T) {
	var gate connectionGate
	gate.Lock()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := gate.LockContext(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled wait = %v", err)
	}
	gate.Unlock()
	if err := gate.LockContext(context.Background()); err != nil {
		t.Fatal(err)
	}
	gate.Unlock()
	if allocations := testing.AllocsPerRun(1000, func() {
		if err := gate.LockContext(context.Background()); err != nil {
			panic(err)
		}
		gate.Unlock()
	}); allocations != 0 {
		t.Fatalf("ordinary gate call allocates %g objects", allocations)
	}
}

func TestDeferredReadContextWhileConnectionBusy(t *testing.T) {
	for _, name := range []string{"rows", "stream", "transaction stream", "open cursor", "Arrow export"} {
		t.Run(name, func(t *testing.T) {
			db := openSmokeDB(t)
			defer db.Close()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var control *nativeQueryControl
			var read func() error
			switch name {
			case "stream":
				stream, err := db.ExecContext(ctx, "RETURN 1 AS value")
				if err != nil {
					t.Fatal(err)
				}
				defer stream.Close()
				control = stream.control
				read = func() error {
					table, err := stream.NextTable()
					if table != nil {
						_ = table.Close()
					}
					return err
				}
			case "transaction stream":
				tx, err := db.BeginTx()
				if err != nil {
					t.Fatal(err)
				}
				defer tx.Close()
				stream, err := tx.ExecContext(ctx, "RETURN 1 AS value")
				if err != nil {
					t.Fatal(err)
				}
				defer stream.Close()
				control = stream.control
				read = func() error {
					table, err := stream.NextTable()
					if table != nil {
						_ = table.Close()
					}
					return err
				}
			default:
				table, err := db.ExecOneContext(ctx, "RETURN 1 AS value")
				if err != nil {
					t.Fatal(err)
				}
				defer table.Close()
				control = table.control
				switch name {
				case "rows":
					rows, err := table.Rows()
					if err != nil {
						t.Fatal(err)
					}
					defer rows.Close()
					read = func() error { _, err := rows.Next(); return err }
				case "open cursor":
					read = func() error {
						rows, err := table.Rows()
						if rows != nil {
							_ = rows.Close()
						}
						return err
					}
				case "Arrow export":
					read = func() error { _, err := table.ToArrowIPC(); return err }
				}
			}
			db.h.conn.mu.Lock()
			defer db.h.conn.mu.Unlock()
			// Observe the gate wait without changing the original query context's
			// cancellation behavior. The registered native cancellation callback
			// retains ctx independently of this field.
			waiting := &gateWaitingContext{Context: ctx, waiting: make(chan struct{})}
			control.ctx = waiting
			result := make(chan error, 1)
			go func() { result <- read() }()
			select {
			case <-waiting.waiting:
			case <-time.After(2 * time.Second):
				t.Fatal("deferred read did not reach the context-aware gate wait")
			}
			cancel()
			select {
			case err := <-result:
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("queued deferred read = %v", err)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("deferred read did not stop while the connection gate remained held")
			}
		})
	}
}
