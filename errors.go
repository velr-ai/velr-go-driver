package velr

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"
)

var (
	// ErrDatabaseBusy matches structured database contention through errors.Is.
	ErrDatabaseBusy = errors.New("velr: database busy")
	// ErrReadOnly matches operations requiring a writable connection.
	ErrReadOnly = errors.New("velr: read-only database")
	// ErrMigrationRequired matches operations requiring explicit database migration.
	ErrMigrationRequired = errors.New("velr: migration required")
	// ErrConstraint matches graph constraint violations.
	ErrConstraint = errors.New("velr: constraint violation")
)

const (
	// CodeArgument identifies an invalid caller argument.
	CodeArgument = -1
	// CodeUTF8 identifies text that is not valid UTF-8.
	CodeUTF8 = -2
	// CodeState identifies an operation that is invalid for the current handle state.
	CodeState = -3
	// CodeQuery identifies a failed query, database, or runtime operation.
	// Inspect Kind and Category to distinguish failures sharing this status.
	CodeQuery = -4
	// CodeCanceled identifies an operation stopped by cancellation.
	CodeCanceled = -5
	// CodeDeadline identifies an operation stopped by its deadline.
	CodeDeadline = -6
)

// ErrorLocation identifies a diagnostic location in the submitted query.
// Coordinates are one-based; zero means that coordinate is unavailable.
type ErrorLocation struct {
	// Line is the line containing the start of the location.
	Line int
	// Column is the column containing the start of the location.
	Column int
	// EndLine is the line containing the end of the location.
	EndLine int
	// EndColumn is the column immediately after the location.
	EndColumn int
	// Label describes the query text at this location.
	Label string
	// Ambiguous marks a candidate location that could not be uniquely selected.
	Ambiguous bool
}

// Error describes a failed Velr operation. Use errors.As to inspect its fields
// and errors.Is to check cancellation, handle-state, or filesystem sentinels.
// Error returns one line for logging; Report retains the full diagnostic.
//
// Structured query fields require a runtime that supplies error details. With
// an older runtime they remain empty, and Message is the whitespace-normalized
// Report. Numeric Code values remain available with every runtime.
type Error struct {
	// Code is the numeric operation status, one of the Code constants.
	// CodeQuery also covers database and runtime failures.
	Code int
	// Kind distinguishes broad failure classes, such as "query" or "io".
	// Argument, state, cancellation, and deadline kinds are also identified by
	// their numeric status. Other kinds are empty without runtime details.
	Kind string
	// IOKind is the runtime's filesystem classification, such as "not_found",
	// "permission_denied", "already_exists", or "is_a_directory".
	// It is empty when the runtime does not supply a classification.
	IOKind string
	// Category is the error category, such as "SyntaxError", "TypeError", or "ResultError".
	Category string
	// Detail is the diagnostic identifier, such as "UndefinedVariable".
	Detail string
	// Phase is "compile" or "runtime" when the query phase is known.
	Phase string
	// Message is a single-line human-readable summary.
	Message string
	// Hint suggests an action that can resolve the error, when available.
	Hint string
	// Report is the full human-readable diagnostic, including source rendering.
	Report string
	// Line is the one-based primary source line; zero means unavailable.
	Line int
	// Column is the one-based primary source column; zero means unavailable.
	Column int
	// EndLine is the one-based final source line; zero means unavailable.
	EndLine int
	// EndColumn is the one-based column immediately after the primary location.
	// Zero means unavailable.
	EndColumn int
	// Locations contains diagnostic source locations, including ambiguous matches.
	Locations []ErrorLocation
	// Retryable identifies a condition that may clear on a later attempt.
	// Recover the transaction before retrying; this does not establish that
	// replaying a write is safe.
	Retryable bool
	// SQLiteErrorCode is the backend's extended numeric error code, if available.
	SQLiteErrorCode *int
	// SQLiteErrorName is the backend's symbolic error-code name, when available.
	SQLiteErrorName string
	cause           error
}

// Error returns a single-line summary suitable for logs. Use Report for the
// full diagnostic, including query source and source markers.
func (e *Error) Error() string {
	if e == nil {
		return "<nil>"
	}
	message := singleLine(e.Message)
	if message == "" {
		message = fmt.Sprintf("operation failed (code %d)", e.Code)
	}
	if e.Category != "" {
		message = singleLine(e.Category) + ": " + message
	}
	if e.Line > 0 && e.Column > 0 {
		message += fmt.Sprintf(" (%d:%d)", e.Line, e.Column)
	}
	return "velr: " + message
}

// Is reports cancellation and deadline status. Wrapped causes also support
// errors.Is checks, including ErrClosed, ErrTxDone, ErrConnBusy, and fs errors.
func (e *Error) Is(target error) bool {
	return e != nil && target != nil && ((e.Code == CodeCanceled && target == context.Canceled) ||
		(e.Code == CodeDeadline && target == context.DeadlineExceeded) ||
		(target == ErrDatabaseBusy && e.Category == "DatabaseBusy") ||
		(target == ErrReadOnly && (e.Category == "ReadOnlyError" || e.Category == "ReadOnly")) ||
		(target == ErrMigrationRequired && (e.Category == "MigrationRequired" ||
			(e.Category == "DatabaseStateError" && e.Detail == "MigrationRequired"))) ||
		(target == ErrConstraint && e.Category == "ConstraintVerificationFailed") ||
		errors.Is(e.cause, target))
}

// IsRetryable reports whether the runtime identified a condition that may clear
// on a later attempt. It does not guarantee safe replay of a write or transaction.
func (e *Error) IsRetryable() bool {
	return e != nil && e.Code != CodeCanceled && e.Code != CodeDeadline &&
		e.Category != "QueryCancelled" && e.Category != "DeadlineExceeded" && e.Retryable
}

// Unwrap returns the underlying Go error, when available. Runtime filesystem
// classifications unwrap to the corresponding io/fs sentinel.
func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

func newError(code int, message string) error {
	return &Error{Code: code, Kind: driverErrorKind(code), Message: singleLine(message), Report: message}
}

func singleLine(message string) string { return strings.Join(strings.Fields(message), " ") }

func driverErrorKind(code int) string {
	switch code {
	case CodeArgument, CodeUTF8:
		return "argument"
	case CodeState:
		return "state"
	case CodeCanceled:
		return "canceled"
	case CodeDeadline:
		return "deadline"
	default:
		return ""
	}
}

func newRuntimeError(code int, report, detailsJSON string) error {
	result := &Error{Code: code, Kind: driverErrorKind(code), Message: singleLine(report), Report: report}
	var details struct {
		Version         int    `json:"version"`
		Kind            string `json:"kind"`
		Category        string `json:"category"`
		Detail          string `json:"detail"`
		Phase           string `json:"phase"`
		Message         string `json:"message"`
		Hint            string `json:"hint"`
		Line            int    `json:"line"`
		Column          int    `json:"column"`
		EndLine         int    `json:"end_line"`
		EndColumn       int    `json:"end_column"`
		IOKind          string `json:"io_kind"`
		Operation       string `json:"operation"`
		Path            string `json:"path"`
		Retryable       bool   `json:"retryable"`
		SQLiteErrorCode *int   `json:"sqlite_errorcode"`
		SQLiteErrorName string `json:"sqlite_errorname"`
		Locations       []struct {
			Line      int    `json:"line"`
			Column    int    `json:"column"`
			EndLine   int    `json:"end_line"`
			EndColumn int    `json:"end_column"`
			Label     string `json:"label"`
			Ambiguous bool   `json:"ambiguous"`
		} `json:"locations"`
	}
	if detailsJSON == "" || json.Unmarshal([]byte(detailsJSON), &details) != nil || details.Version != 1 {
		return result
	}
	if details.Phase != "" && details.Phase != "compile" && details.Phase != "runtime" {
		return result
	}
	if details.Line < 0 || details.Column < 0 || details.EndLine < 0 || details.EndColumn < 0 {
		return result
	}
	for _, location := range details.Locations {
		if location.Line < 0 || location.Column < 0 || location.EndLine < 0 || location.EndColumn < 0 {
			return result
		}
	}
	if details.Kind != "" {
		result.Kind = details.Kind
	}
	result.Category = details.Category
	result.Detail = details.Detail
	result.Phase = details.Phase
	result.Retryable = details.Retryable && code != CodeCanceled && code != CodeDeadline &&
		details.Category != "QueryCancelled" && details.Category != "DeadlineExceeded"
	result.SQLiteErrorCode = details.SQLiteErrorCode
	result.SQLiteErrorName = details.SQLiteErrorName
	if details.Message != "" {
		result.Message = singleLine(details.Message)
	}
	result.Hint = singleLine(details.Hint)
	result.Line, result.Column = details.Line, details.Column
	result.EndLine, result.EndColumn = details.EndLine, details.EndColumn
	for _, location := range details.Locations {
		result.Locations = append(result.Locations, ErrorLocation{
			Line: location.Line, Column: location.Column, EndLine: location.EndLine,
			EndColumn: location.EndColumn, Label: location.Label, Ambiguous: location.Ambiguous,
		})
	}
	if details.Kind == "io" {
		result.IOKind = details.IOKind
		switch details.IOKind {
		case "not_found":
			result.cause = fs.ErrNotExist
		case "permission_denied":
			result.cause = fs.ErrPermission
		case "already_exists":
			result.cause = fs.ErrExist
		}
		if details.Operation != "" || details.Path != "" {
			if result.cause == nil {
				result.cause = errors.New(result.Message)
			}
			result.cause = &fs.PathError{Op: details.Operation, Path: details.Path, Err: result.cause}
		}
	}
	if result.Category == "ResultError" && (result.Detail == "NoResultTables" || result.Detail == "MultipleResultTables") {
		localized := resultTableError(result.Detail)
		result.Message, result.Hint = localized.Message, localized.Hint
	}
	return result
}

func resultTableError(detail string) *Error {
	message := "query produced no result tables"
	if detail == "MultipleResultTables" {
		message = "query produced multiple result tables"
	}
	return &Error{
		Code: CodeQuery, Kind: "state", Category: "ResultError", Detail: detail,
		Message: message, Report: message,
		Hint: "Use Exec to stream queries with zero or multiple result tables.",
	}
}

func argumentError(err error) error {
	if err == nil {
		return nil
	}
	var typed *Error
	if errors.As(err, &typed) {
		return err
	}
	return &Error{Code: CodeArgument, Kind: "argument", Message: singleLine(err.Error()), Report: err.Error(), cause: err}
}

func argumentErrorf(format string, args ...any) error {
	return argumentError(fmt.Errorf(format, args...))
}

func contextError(err error) error {
	if err == nil {
		return nil
	}
	var typed *Error
	if errors.As(err, &typed) {
		return err
	}
	code := CodeCanceled
	if errors.Is(err, context.DeadlineExceeded) {
		code = CodeDeadline
	} else if !errors.Is(err, context.Canceled) {
		return err
	}
	return &Error{Code: code, Kind: driverErrorKind(code), Message: singleLine(err.Error()), Report: err.Error(), cause: err}
}
