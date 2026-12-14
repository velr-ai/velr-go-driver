package velr

import (
	"errors"
	"testing"
)

func TestTransactionPreservesRollbackFailure(t *testing.T) {
	db := openSmokeDB(t)
	defer db.Close()
	callbackErr := errors.New("callback failed")
	var escaped *Table
	err := db.Transaction(func(tx *Tx) error {
		if err := tx.Run("CREATE (:CleanupCallback)"); err != nil {
			return err
		}
		var err error
		escaped, err = tx.ExecOne("RETURN 1 AS value")
		if err != nil {
			return err
		}
		return callbackErr
	})
	if escaped == nil {
		t.Fatalf("callback did not create its result: %v", err)
	}
	defer escaped.Close()
	if !errors.Is(err, callbackErr) || !errors.Is(err, ErrConnBusy) {
		t.Fatalf("Transaction returned %v, want callback and rollback errors", err)
	}
	if _, err := escaped.ColumnCount(); !errors.Is(err, ErrClosed) {
		t.Fatalf("escaped result remained usable after transaction cleanup: %v", err)
	}
	if err := escaped.Close(); err != nil {
		t.Fatal(err)
	}
	if err := db.Run("RETURN 1"); err != nil {
		t.Fatalf("connection remained busy after escaped result cleanup: %v", err)
	}
	assertCount(t, db, "MATCH (n:CleanupCallback) RETURN count(n) AS c", 0)
}

func TestTransactionPanicInvalidatesEscapedResult(t *testing.T) {
	db := openSmokeDB(t)
	defer db.Close()
	var escaped *Table
	const panicValue = "callback panic"
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		_ = db.Transaction(func(tx *Tx) error {
			if err := tx.Run("CREATE (:CleanupPanic)"); err != nil {
				return err
			}
			var err error
			escaped, err = tx.ExecOne("RETURN 1 AS value")
			if err != nil {
				return err
			}
			panic(panicValue)
		})
	}()
	if recovered != panicValue {
		t.Fatalf("callback panic changed: %#v", recovered)
	}
	if escaped == nil {
		t.Fatal("callback did not create its result")
	}
	defer escaped.Close()
	if _, err := escaped.ColumnCount(); !errors.Is(err, ErrClosed) {
		t.Fatalf("escaped result remained usable after panic cleanup: %v", err)
	}
	if err := escaped.Close(); err != nil {
		t.Fatal(err)
	}
	if err := db.Run("RETURN 1"); err != nil {
		t.Fatalf("connection remained busy after panic cleanup: %v", err)
	}
	assertCount(t, db, "MATCH (n:CleanupPanic) RETURN count(n) AS c", 0)
}
