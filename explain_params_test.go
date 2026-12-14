package velr

import (
	"errors"
	"strings"
	"testing"
)

func TestExplainWithParams(t *testing.T) {
	clearRuntimeOverrides(t)
	db, err := OpenInMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	trace, err := db.ExplainWithParams("RETURN $id AS id", Params{"id": int64(9007199254740993)})
	if err != nil {
		t.Fatal(err)
	}
	defer trace.Close()
	plans, err := trace.Snapshot()
	if err != nil || len(plans) == 0 {
		t.Fatalf("parameterized explain returned %d plans, %v", len(plans), err)
	}
	for _, params := range []Params{nil, {}} {
		emptyTrace, err := db.ExplainWithParams("RETURN 1 AS value", params)
		if err != nil {
			t.Fatalf("explain with empty parameters: %v", err)
		}
		if plans, err := emptyTrace.Snapshot(); err != nil || len(plans) == 0 {
			_ = emptyTrace.Close()
			t.Fatalf("explain with empty parameters returned %d plans, %v", len(plans), err)
		}
		if err := emptyTrace.Close(); err != nil {
			t.Fatal(err)
		}
		_, err = db.ExplainWithParams("RETURN $missing", params)
		queryError := requireVelrError(t, err, CodeQuery)
		if !strings.Contains(queryError.Report, "$missing") {
			t.Fatalf("missing parameter did not identify its required key: %#v", queryError)
		}
	}
	if _, err := db.ExplainWithParams("RETURN $id", Params{"id": make(chan int)}); err == nil {
		t.Fatal("unsupported parameter accepted")
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExplainWithParams("RETURN $id", Params{"id": 1}); !errors.Is(err, ErrClosed) {
		t.Fatalf("explain on closed connection: %v", err)
	}
}

func TestScanDestinationCountDiagnostic(t *testing.T) {
	var dest int64
	err := Scan([]Cell{{Type: Int64, Int64: 1}, {Type: Int64, Int64: 2}}, &dest)
	if err == nil || !strings.Contains(err.Error(), "expected 2 destinations, got 1") {
		t.Fatalf("scan destination diagnostic: %v", err)
	}
}
