package velr

import (
	"errors"
	"fmt"
	"testing"
)

func TestStructuredConditionSentinelsSurviveWrapping(t *testing.T) {
	for _, tc := range []struct {
		category string
		target   error
	}{
		{"DatabaseBusy", ErrDatabaseBusy},
		{"ReadOnlyError", ErrReadOnly},
		{"MigrationRequired", ErrMigrationRequired},
		{"ConstraintVerificationFailed", ErrConstraint},
	} {
		err := newRuntimeError(CodeQuery, "original report", fmt.Sprintf(
			`{"version":1,"category":%q,"message":"explanation","retryable":false}`, tc.category))
		if !errors.Is(fmt.Errorf("query failed: %w", err), tc.target) {
			t.Fatalf("lost category %s through errors.Is", tc.category)
		}
	}
}

func TestRetryabilityAndSQLiteIdentityAreIndependentOfReportWording(t *testing.T) {
	err := newRuntimeError(CodeQuery, "rendered explanation", `{
		"version":1,"kind":"state","category":"DatabaseBusy","detail":"DatabaseBusy",
		"message":"waiting for another writer","retryable":true,
		"sqlite_errorcode":5,"sqlite_errorname":"SQLITE_BUSY"
	}`)
	var typed *Error
	if !errors.As(err, &typed) || !typed.IsRetryable() || typed.SQLiteErrorCode == nil || *typed.SQLiteErrorCode != 5 || typed.SQLiteErrorName != "SQLITE_BUSY" {
		t.Fatalf("lost SQLite identity: %+v", typed)
	}
	legacy := newRuntimeError(CodeQuery, "DatabaseBusy: database is locked", "").(*Error)
	if legacy.IsRetryable() || errors.Is(legacy, ErrDatabaseBusy) {
		t.Fatal("rendered wording must not establish retryability or category")
	}
	if typed.Report != "rendered explanation" {
		t.Fatal("metadata must not replace the original report")
	}
	for _, code := range []int{CodeCanceled, CodeDeadline} {
		stop := newRuntimeError(code, "stopped", `{"version":1,"message":"stopped","retryable":true}`).(*Error)
		if stop.Retryable || stop.IsRetryable() {
			t.Fatal("optional payload must not make an explicit query stop retryable")
		}
	}
	for _, category := range []string{"QueryCancelled", "DeadlineExceeded"} {
		stop := newRuntimeError(CodeQuery, "stopped", fmt.Sprintf(
			`{"version":1,"category":%q,"message":"stopped","retryable":true}`, category)).(*Error)
		if stop.Retryable || stop.IsRetryable() {
			t.Fatal("a structured query stop must not be reported as retryable")
		}
	}
}
