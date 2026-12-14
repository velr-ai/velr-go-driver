package velr

import (
	"context"
	"errors"
	"runtime"
	"sync"
)

// ErrClosed identifies an operation on a closed handle or a handle whose
// producing connection, transaction, stream, or table has closed.
var ErrClosed = errors.New("Velr handle is closed")

// ErrTxDone identifies an operation on a transaction that has committed or
// rolled back. Close remains safe after transaction completion.
var ErrTxDone = errors.New("Velr transaction has completed")

// ErrConnBusy identifies an operation that requires an active stream,
// transaction, result cursor, or savepoint to be closed first.
var ErrConnBusy = errors.New("Velr connection or result is busy")

// connectionGate preserves mutex-style ownership for Close and finalizers,
// while allowing context-aware calls to stop waiting before entering native code.
// The channel is allocated once per connection, never per operation.
type connectionGate struct {
	once  sync.Once
	token chan struct{}
}

func (g *connectionGate) initialize() {
	g.once.Do(func() {
		g.token = make(chan struct{}, 1)
		g.token <- struct{}{}
	})
}

// Lock waits until the gate is available and holds it until Unlock.
func (g *connectionGate) Lock() {
	g.initialize()
	<-g.token
}

// Unlock releases a gate previously acquired by Lock or LockContext.
func (g *connectionGate) Unlock() { g.token <- struct{}{} }

// LockContext acquires the gate, or returns the context error while waiting.
// A successful call must be paired with Unlock.
func (g *connectionGate) LockContext(ctx context.Context) error {
	if ctx == nil {
		return newError(errArg, "query context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return contextError(err)
	}
	g.initialize()
	select {
	case <-ctx.Done():
		return contextError(ctx.Err())
	case <-g.token:
	}
	// Cancellation and an available token can become ready together. Do not
	// enter native execution with a context that has already stopped.
	if err := ctx.Err(); err != nil {
		g.Unlock()
		return contextError(err)
	}
	return nil
}

type nativeConnection struct {
	mu      connectionGate
	streams int
	txs     int
}

// nativeHandle contains native ownership without references to Go wrappers.
// Wrappers retain their parents. A transaction may own native savepoint states,
// but those states never retain finalizable wrappers.
type nativeHandle struct {
	conn      *nativeConnection
	parent    *nativeHandle
	counted   bool
	closed    bool
	released  bool
	children  int
	streams   int
	cause     error
	drop      func()
	onRelease func()
}

// The caller holds conn.mu when parent is non-nil.
func newNativeHandle(conn *nativeConnection, parent *nativeHandle, drop func()) *nativeHandle {
	h := &nativeHandle{conn: conn, parent: parent, counted: parent != nil, drop: drop}
	if parent != nil {
		parent.children++
	}
	return h
}

func stateError(cause error, message string) error {
	return &Error{Code: errState, Kind: "state", Message: singleLine(message), Report: message, cause: cause}
}

func busyError(message string) error { return stateError(ErrConnBusy, message) }

// acquire keeps the connection gate held until unlock. That includes copying
// borrowed native output into memory owned by Go.
func (h *nativeHandle) acquire(label string) error {
	return h.acquireContext(context.Background(), label)
}

func (h *nativeHandle) acquireContext(ctx context.Context, label string) error {
	if ctx == nil {
		return newError(errArg, "query context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return contextError(err)
	}
	if h == nil {
		return stateError(ErrClosed, "Velr "+label+" is closed")
	}
	if err := h.conn.mu.LockContext(ctx); err != nil {
		return err
	}
	for p := h; p != nil; p = p.parent {
		if p.closed {
			cause := p.cause
			if cause == nil {
				cause = ErrClosed
			}
			h.conn.mu.Unlock()
			return stateError(cause, "Velr "+label+" is closed")
		}
	}
	return nil
}

func (h *nativeHandle) unlock(owner any) {
	h.conn.mu.Unlock()
	runtime.KeepAlive(owner)
}

func (h *nativeHandle) closeLocked() {
	h.closed = true
	h.releaseLocked()
}

func (h *nativeHandle) releaseLocked() {
	if !h.closed || h.released || h.children != 0 {
		return
	}
	h.released = true
	if h.drop != nil {
		h.drop()
		h.drop = nil
	}
	if h.onRelease != nil {
		h.onRelease()
		h.onRelease = nil
	}
	if h.parent != nil && h.counted {
		h.parent.children--
		h.parent.releaseLocked()
	}
}

// reparentLocked is used only when a transaction's single-table helper has
// exhausted its private stream. The table itself borrows the transaction.
func (h *nativeHandle) reparentLocked(parent *nativeHandle) {
	old := h.parent
	parent.children++
	h.parent = parent
	h.counted = true
	if old != nil {
		old.children--
		old.releaseLocked()
	}
}
