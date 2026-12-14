package velr

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestCellValueExactJSONIntegers(t *testing.T) {
	for _, test := range []struct {
		name string
		json string
		want any
	}{
		{"nested", `{"items":[1,9007199254740993,{"id":-9007199254740993}],"null":null}`, map[string]any{
			"items": []any{int64(1), int64(9007199254740993), map[string]any{"id": int64(-9007199254740993)}},
			"null":  nil,
		}},
		{"int64 bounds", `[-9223372036854775808,9223372036854775807]`, []any{int64(-9223372036854775808), int64(9223372036854775807)}},
		{"integer overflow", `[-9223372036854775809,9223372036854775808]`, []any{json.Number("-9223372036854775809"), json.Number("9223372036854775808")}},
		{"floating tokens", `[1.0,1e0,1.25,1E3]`, []any{float64(1), float64(1), 1.25, float64(1000)}},
		{"floating overflow", `[1e400]`, []any{json.Number("1e400")}},
		{"whitespace", " \n 9007199254740993\t", int64(9007199254740993)},
		{"invalid", `{"id":`, `{"id":`},
		{"trailing value", `1 2`, `1 2`},
		{"trailing garbage", `1 x`, `1 x`},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := (Cell{Type: JSON, Bytes: []byte(test.json)}).Value()
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("Value() = %#v, want %#v", got, test.want)
			}
		})
	}
}

func TestQueryExactNestedIntegers(t *testing.T) {
	db := openSmokeDB(t)
	defer db.Close()
	for _, test := range []struct {
		query string
		want  any
	}{
		{"RETURN 9007199254740993 AS value", int64(9007199254740993)},
		{"RETURN [1,9007199254740993] AS value", []any{int64(1), int64(9007199254740993)}},
		{"RETURN {small:1,large:9007199254740993} AS value", map[string]any{"small": int64(1), "large": int64(9007199254740993)}},
	} {
		rows, err := db.Query(test.query)
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) != 1 || !reflect.DeepEqual(rows[0]["value"], test.want) {
			t.Fatalf("%s returned %#v, want %#v", test.query, rows, test.want)
		}
	}
	rows, err := db.Query("CREATE (n:ExactInteger {id:9007199254740993}) RETURN n AS value")
	if err != nil {
		t.Fatal(err)
	}
	node, ok := rows[0]["value"].(map[string]any)
	if !ok {
		t.Fatalf("node result changed shape: %#v", rows)
	}
	properties, ok := node["properties"].(map[string]any)
	if !ok || properties["id"] != int64(9007199254740993) {
		t.Fatalf("node properties lost integer precision: %#v", node)
	}
}
