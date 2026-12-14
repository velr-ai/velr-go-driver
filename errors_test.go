package velr

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func requireVelrError(t *testing.T, err error, code int) *Error {
	t.Helper()
	var result *Error
	if !errors.As(err, &result) || result.Code != code {
		t.Fatalf("error = %T %v, want *Error with Code %d", err, err, code)
	}
	if strings.ContainsAny(err.Error(), "\r\n") {
		t.Fatalf("Error() contains a line break: %q", err.Error())
	}
	return result
}

func TestErrorCodeValues(t *testing.T) {
	if got := []int{CodeArgument, CodeUTF8, CodeState, CodeQuery, CodeCanceled, CodeDeadline}; !reflect.DeepEqual(got, []int{-1, -2, -3, -4, -5, -6}) {
		t.Fatalf("numeric error codes changed: %v", got)
	}
}

func TestLegacyRuntimeStatusKinds(t *testing.T) {
	for _, test := range []struct {
		code int
		kind string
	}{
		{CodeArgument, "argument"}, {CodeUTF8, "argument"}, {CodeState, "state"},
		{CodeCanceled, "canceled"}, {CodeDeadline, "deadline"}, {CodeQuery, ""},
	} {
		result := requireVelrError(t, newRuntimeError(test.code, "legacy report", ""), test.code)
		if result.Kind != test.kind || result.Category != "" || result.Detail != "" {
			t.Fatalf("legacy status %d classification = %#v", test.code, result)
		}
	}
	if !errors.Is(newRuntimeError(CodeCanceled, "stopped", ""), context.Canceled) ||
		!errors.Is(newRuntimeError(CodeDeadline, "stopped", ""), context.DeadlineExceeded) {
		t.Fatal("legacy runtime stop status lost context matching")
	}
}

func TestLocalExecOneErrorFields(t *testing.T) {
	for _, detail := range []string{"NoResultTables", "MultipleResultTables"} {
		result := requireVelrError(t, resultTableError(detail), CodeQuery)
		if result.Kind != "state" || result.Category != "ResultError" || result.Detail != detail || !strings.Contains(result.Hint, "Use Exec") {
			t.Fatalf("single-table result failure = %#v", result)
		}
	}
	db := openSmokeDB(t)
	defer db.Close()
	tx, err := db.BeginTx()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Close()
	table, err := tx.ExecOne("RETURN 1; RETURN 2")
	if table != nil {
		_ = table.Close()
		t.Fatal("multiple results unexpectedly produced a single table")
	}
	result := requireVelrError(t, err, CodeQuery)
	if result.Detail != "MultipleResultTables" || result.Category != "ResultError" || result.Kind != "state" {
		t.Fatalf("Tx.ExecOne did not preserve local result fields: %#v", result)
	}
}

func TestStructuredRuntimeError(t *testing.T) {
	const report = "\nSyntaxError at compile time: UndefinedVariable\nError: variable missing\n   ╭─[query]\n\n"
	const payload = `{"version":1,"kind":"query","category":"SyntaxError","detail":"UndefinedVariable","phase":"compile","message":"Variable 'missing' is not defined.\nBind it first.","hint":"Bind it with MATCH.","line":2,"column":8,"end_line":2,"end_column":15,"locations":[{"line":2,"column":8,"end_line":2,"end_column":15,"label":"Variable reference"}]}`
	result := requireVelrError(t, newRuntimeError(CodeQuery, report, payload), CodeQuery)
	if result.Kind != "query" || result.Category != "SyntaxError" || result.Detail != "UndefinedVariable" || result.Phase != "compile" {
		t.Fatalf("structured classification = %#v", result)
	}
	if result.Report != report || result.Message != "Variable 'missing' is not defined. Bind it first." || result.Hint != "Bind it with MATCH." {
		t.Fatalf("structured text = %#v", result)
	}
	if result.Line != 2 || result.Column != 8 || result.EndColumn != 15 || len(result.Locations) != 1 || result.Locations[0].Label != "Variable reference" {
		t.Fatalf("structured location = %#v", result)
	}
	if got := result.Error(); got != "velr: SyntaxError: Variable 'missing' is not defined. Bind it first. (2:8)" {
		t.Fatalf("Error() = %q", got)
	}
}

func TestStructuredRuntimeErrorAmbiguousLocations(t *testing.T) {
	const payload = `{"version":1,"kind":"query","category":"SyntaxError","detail":"UndefinedVariable","phase":"compile","message":"Variable is undefined.","locations":[{"line":1,"column":8,"label":"candidate","ambiguous":true},{"line":2,"column":8,"label":"candidate","ambiguous":true}]}`
	result := requireVelrError(t, newRuntimeError(CodeQuery, "full report", payload), CodeQuery)
	if result.Line != 0 || result.Column != 0 || len(result.Locations) != 2 || !result.Locations[0].Ambiguous || !result.Locations[1].Ambiguous {
		t.Fatalf("ambiguous locations became a selected location: %#v", result)
	}
}

func TestLegacyRuntimeErrorRemainsUnclassified(t *testing.T) {
	const report = "SyntaxError at compile time\nError: not_found permission_denied\n╰─ source\n"
	for _, payload := range []string{"", "not JSON", "null", `{"version":2,"kind":"io","io_kind":"not_found"}`, `{"version":1,"line":-1}`, `{"version":1,"phase":"guessed"}`} {
		result := requireVelrError(t, newRuntimeError(CodeQuery, report, payload), CodeQuery)
		if result.Report != report || result.Message != "SyntaxError at compile time Error: not_found permission_denied ╰─ source" {
			t.Fatalf("fallback lost report: %#v", result)
		}
		if result.Kind != "" || result.Category != "" || result.Detail != "" || result.Phase != "" || result.Line != 0 || result.IOKind != "" || errors.Is(result, fs.ErrNotExist) || errors.Is(result, fs.ErrPermission) {
			t.Fatalf("fallback inferred fields from prose: %#v", result)
		}
	}
}

func TestStructuredFilesystemErrors(t *testing.T) {
	for _, test := range []struct {
		kind string
		want error
	}{
		{"not_found", fs.ErrNotExist},
		{"permission_denied", fs.ErrPermission},
		{"already_exists", fs.ErrExist},
	} {
		payload := fmt.Sprintf(`{"version":1,"kind":"io","io_kind":%q,"message":"Could not open database.","operation":"open","path":"/missing/graph.db"}`, test.kind)
		result := requireVelrError(t, newRuntimeError(CodeQuery, "original report", payload), CodeQuery)
		if result.IOKind != test.kind || !errors.Is(result, test.want) {
			t.Fatalf("filesystem error %q = %#v", test.kind, result)
		}
		var pathError *fs.PathError
		if !errors.As(result, &pathError) || pathError.Op != "open" || pathError.Path != "/missing/graph.db" {
			t.Fatalf("filesystem path error = %#v", result)
		}
	}
	result := newRuntimeError(CodeQuery, "not found", `{"version":1,"kind":"query","io_kind":"not_found","message":"not found"}`)
	if errors.Is(result, fs.ErrNotExist) {
		t.Fatal("a query error's text or unclassified IO field became a filesystem cause")
	}
}

func TestStructuredFilesystemPathSurvivesUnknownSentinel(t *testing.T) {
	for _, kind := range []string{"is_a_directory", "future_io_kind"} {
		payload := fmt.Sprintf(`{"version":1,"kind":"io","io_kind":%q,"message":"not_found permission_denied already_exists","operation":"open","path":"/database/path"}`, kind)
		result := requireVelrError(t, newRuntimeError(CodeQuery, "original report", payload), CodeQuery)
		var pathError *fs.PathError
		if !errors.As(result, &pathError) || pathError.Op != "open" || pathError.Path != "/database/path" {
			t.Fatalf("filesystem operation/path metadata lost for %q: %#v", kind, result)
		}
		if result.IOKind != kind || result.Report != "original report" {
			t.Fatalf("filesystem classification/report changed: %#v", result)
		}
		for _, sentinel := range []error{fs.ErrNotExist, fs.ErrPermission, fs.ErrExist} {
			if errors.Is(result, sentinel) {
				t.Fatalf("unknown filesystem kind %q guessed %v from its text", kind, sentinel)
			}
		}
	}
}

func TestStructuredResultErrorUsesGoMethodHint(t *testing.T) {
	const report = "query produced multiple tables; use the streaming query API"
	for _, detail := range []string{"NoResultTables", "MultipleResultTables"} {
		payload := fmt.Sprintf(`{"version":1,"kind":"state","category":"ResultError","detail":%q,"message":"use the streaming query API","hint":"stream results"}`, detail)
		result := requireVelrError(t, newRuntimeError(CodeQuery, report, payload), CodeQuery)
		if result.Report != report || result.Detail != detail || !strings.Contains(result.Hint, "Use Exec") || strings.Contains(result.Message, "streaming query API") {
			t.Fatalf("Go result diagnostic did not preserve report and expose its method hint: %#v", result)
		}
	}
	result := requireVelrError(t, newRuntimeError(CodeQuery, report, `{"version":1,"category":"ResultError","detail":"FutureResultError","message":"future summary","hint":"future hint"}`), CodeQuery)
	if result.Message != "future summary" || result.Hint != "future hint" {
		t.Fatalf("unrecognized result detail was rewritten: %#v", result)
	}
}

func TestErrorSentinelsAndWrappedCauses(t *testing.T) {
	for _, test := range []struct {
		err  error
		want error
	}{
		{newError(CodeCanceled, "query canceled"), context.Canceled},
		{newError(CodeDeadline, "query deadline exceeded"), context.DeadlineExceeded},
		{stateError(ErrClosed, "handle closed"), ErrClosed},
		{stateError(ErrTxDone, "transaction done"), ErrTxDone},
		{busyError("connection busy"), ErrConnBusy},
	} {
		if !errors.Is(fmt.Errorf("request: %w", test.err), test.want) {
			t.Fatalf("%v does not match %v", test.err, test.want)
		}
	}
	var target map[string]any
	err := (Cell{Type: JSON, Bytes: []byte(`{"x":`)}).DecodeJSON(&target)
	requireVelrError(t, err, CodeArgument)
	var syntax *json.SyntaxError
	if !errors.As(err, &syntax) {
		t.Fatalf("JSON cause was lost: %v", err)
	}
}

func TestQueryArgumentErrorsAreTyped(t *testing.T) {
	db := openSmokeDB(t)
	defer db.Close()
	for _, test := range []struct {
		name string
		run  func() error
	}{
		{"query NUL", func() error { return db.Run("RETURN 1\x00") }},
		{"nil context", func() error { return db.RunContext(nil, "RETURN 1") }},
		{"negative row cap", func() error { return db.Run("RETURN 1", MaxResultRows(-1)) }},
		{"multiple options", func() error { return db.Run("RETURN 1", QueryOptions{}, QueryOptions{}) }},
		{"empty parameter name", func() error { return db.RunWithParams("RETURN 1", Params{"": 1}) }},
		{"leading dollar", func() error { return db.RunWithParams("RETURN 1", Params{"$x": 1}) }},
		{"parameter NUL", func() error { return db.RunWithParams("RETURN $x", Params{"x": "a\x00b"}) }},
		{"unsupported parameter", func() error { return db.RunWithParams("RETURN $x", Params{"x": time.Now()}) }},
		{"integer overflow", func() error { return db.RunWithParams("RETURN $x", Params{"x": uint64(math.MaxUint64)}) }},
		{"nonfinite float", func() error { return db.RunWithParams("RETURN $x", Params{"x": math.Inf(1)}) }},
		{"bad JSON parameter", func() error { return db.RunWithParams("RETURN $x", Params{"x": json.RawMessage(`{`)}) }},
		{"empty Arrow", func() error { return db.BindArrowIPC("rows", nil) }},
		{"scan width", func() error { var x int64; return Scan([]Cell{{Type: Int64}, {Type: Int64}}, &x) }},
		{"scan target", func() error { return (Cell{Type: Int64}).AssignTo(1) }},
	} {
		t.Run(test.name, func(t *testing.T) { requireVelrError(t, test.run(), CodeArgument) })
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := db.RunContext(ctx, "RETURN 1")
	requireVelrError(t, err, CodeCanceled)
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	ctx, cancel = context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	err = db.RunContext(ctx, "RETURN 1")
	requireVelrError(t, err, CodeDeadline)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}

func TestStructuredRuntimeErrorIntegration(t *testing.T) {
	db := openSmokeDB(t)
	defer db.Close()
	err := db.Run("RETURN missing")
	result := requireVelrError(t, err, CodeQuery)
	if result.Category == "" {
		if os.Getenv("VELR_REQUIRE_ERROR_DETAILS") == "1" {
			t.Fatalf("selected runtime did not provide structured diagnostics: %v", err)
		}
		t.Skip("loaded runtime does not provide structured error details")
	}
	if result.Kind != "query" || result.Category != "SyntaxError" || result.Detail != "UndefinedVariable" || result.Phase != "compile" {
		t.Fatalf("query classification = %#v", result)
	}
	if result.Line != 1 || result.Column != 8 || len(result.Locations) == 0 {
		t.Fatalf("query source location = %#v", result)
	}
	if result.Report == "" || !strings.Contains(result.Report, "RETURN missing") || !strings.Contains(result.Report, "\n") {
		t.Fatalf("full report was lost: %#v", result)
	}

	missing := filepath.Join(t.TempDir(), "missing", "graph.db")
	connection, err := Open(missing)
	if connection != nil {
		_ = connection.Close()
	}
	result = requireVelrError(t, err, CodeQuery)
	if result.Kind != "io" || result.IOKind != "not_found" || !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing parent error = %#v", result)
	}
	var pathError *fs.PathError
	if !errors.As(err, &pathError) || pathError.Path != missing {
		t.Fatalf("missing parent path = %v", err)
	}

	existing := filepath.Join(t.TempDir(), "graph.db")
	connection, err = Open(existing)
	if err != nil {
		t.Fatal(err)
	}
	if err := connection.Close(); err != nil {
		t.Fatal(err)
	}
	connection, err = Create(existing, CreateOptions{})
	if connection != nil {
		_ = connection.Close()
	}
	result = requireVelrError(t, err, CodeQuery)
	if result.Kind != "io" || result.IOKind != "already_exists" || !errors.Is(err, fs.ErrExist) {
		t.Fatalf("existing file creation error = %#v", result)
	}
}
