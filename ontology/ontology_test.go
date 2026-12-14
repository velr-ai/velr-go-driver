package ontology

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	velr "github.com/velr-ai/velr-go-driver"
)

const assets = `
schema: https://neo4j.com/docs/ontology-graph-spec/3.0.0/schema.json
id: assets
version: '1'
extensions:
  custom:
    exact: 9007199254740993
nodes:
  component:
    labels:
      identifier: Component
      implied: [Asset]
    properties:
      code: {type: STRING, key: true}
      model: {type: STRING, must_exist: true}
    constraints:
      model_type: {type: PROPERTY_TYPE, properties: [model]}
  site:
    label: Site
relationships:
  installed:
    type: INSTALLED_AT
    from: {node: component}
    to: {node: site}
    properties:
      date: {type: DATE, must_exist: true}
    constraints:
      date_type: {type: PROPERTY_TYPE, properties: [date]}
`

func requireLibrary(t *testing.T) {
	t.Helper()
	if len(bundled.Compressed) == 0 && os.Getenv("VELR_ONTOLOGY_LIBRARY") == "" &&
		os.Getenv("VELR_REQUIRE_GO_ONTOLOGY") != "1" {
		t.Skip("set VELR_ONTOLOGY_LIBRARY or build with the packaged ontology library")
	}
}

func assertCode(t *testing.T, err error, code string) {
	t.Helper()
	var diagnostic *Error
	if !errors.As(err, &diagnostic) || diagnostic.Code != code {
		t.Fatalf("got error %v, want ontology code %s", err, code)
	}
}

func assertApplicable(t *testing.T, plan OntologyPlan, err error) {
	t.Helper()
	if err != nil || !plan.CanApply() {
		t.Fatalf("plan cannot apply: %v, diagnostics: %+v", err, plan.Diagnostics)
	}
}

func TestOfflineValidationAndPlanning(t *testing.T) {
	requireLibrary(t)
	validated, err := Validate(assets)
	if err != nil || len(validated.Diagnostics) != 0 || validated.Model["id"] != "assets" {
		t.Fatalf("validating YAML: %+v, %v", validated, err)
	}
	extensions := validated.Model["extensions"].(map[string]any)
	exact := extensions["custom"].(map[string]any)["exact"]
	if exact != json.Number("9007199254740993") {
		t.Fatalf("extension value lost precision: %v (%T)", exact, exact)
	}
	invalid, err := Validate(`{"id":"assets"}`)
	if err != nil || invalid.Model != nil || len(invalid.Diagnostics) != 1 ||
		invalid.Diagnostics[0].Code != "missing_schema" || invalid.Diagnostics[0].Path != "/schema" {
		t.Fatalf("validating invalid JSON: %+v, %v", invalid, err)
	}
	report, err := Plan(assets)
	assertApplicable(t, report, err)
	if len(report.Statements) != 5 || len(report.Notes) != 3 || report.Snapshot != nil {
		t.Fatalf("unexpected offline property plan: %+v", report)
	}
	structure, err := Plan(assets, PlanOptions{EnforceStructure: true})
	assertApplicable(t, structure, err)
	if len(structure.Statements) != 2 || !strings.HasPrefix(structure.Statements[0], "ALTER CURRENT GRAPH TYPE ADD") {
		t.Fatalf("unexpected offline structure plan: %+v", structure)
	}
	unsupported := strings.Replace(assets, "model: {type: STRING", "model: {type: UUID", 1)
	blocked, err := Plan(unsupported)
	if err != nil || blocked.CanApply() || len(blocked.Statements) != 0 ||
		len(blocked.Diagnostics) != 1 || blocked.Diagnostics[0].Code != "unsupported_property_type" {
		t.Fatalf("unexpected unsupported type plan: %+v, %v", blocked, err)
	}
}

func TestReadOnlyPlanAndApplyReviewedJSON(t *testing.T) {
	requireLibrary(t)
	path := filepath.Join(t.TempDir(), "assets.db")
	db, err := velr.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	reader, err := velr.OpenReadonly(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	plan, err := Plan(assets, PlanOptions{DB: reader, EnforceStructure: true})
	assertApplicable(t, plan, err)
	if plan.Snapshot == nil {
		t.Fatal("database plan has no snapshot")
	}
	withSnapshot, err := Plan(assets, PlanOptions{Snapshot: plan.Snapshot, EnforceStructure: true})
	assertApplicable(t, withSnapshot, err)
	if !reflect.DeepEqual(withSnapshot, plan) {
		t.Fatalf("planning with a saved snapshot changed the result: %+v", withSnapshot)
	}
	_, err = Plan(assets, PlanOptions{DB: reader, Snapshot: plan.Snapshot})
	assertCode(t, err, "invalid_options")
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}

	data, err := json.Marshal(plan)
	if err != nil {
		t.Fatal(err)
	}
	var reviewed OntologyPlan
	if err := json.Unmarshal(data, &reviewed); err != nil || !reflect.DeepEqual(reviewed, plan) {
		t.Fatalf("round-tripping plan: %+v, %v", reviewed, err)
	}
	report, err := Apply(db, reviewed)
	if err != nil || report.Applied != 2 {
		t.Fatalf("applying reviewed plan: %+v, %v", report, err)
	}
	if err := db.Run("CREATE (c:Component:Asset {code:'A', model:'M'}), (s:Site) CREATE (c)-[:INSTALLED_AT {date:date('2026-01-01')}]->(s)"); err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{
		"CREATE (:Component {code:'B', model:'M'})",
		"CREATE (:Component:Asset {code:'A', model:'M'})",
		"CREATE (:Component:Asset {code:'B', model:1})",
		"MATCH (c:Component) CREATE (c)-[:INSTALLED_AT {date:date('2026-01-01')}]->(:Warehouse)",
		"MATCH (c:Component), (s:Site) CREATE (c)-[:INSTALLED_AT]->(s)",
	} {
		if err := db.Run(query); !errors.Is(err, velr.ErrConstraint) {
			t.Errorf("query %q returned %v, want a constraint violation", query, err)
		}
	}
	repeated, err := Plan(assets, PlanOptions{DB: db, EnforceStructure: true})
	assertApplicable(t, repeated, err)
	report, err = Apply(db, repeated)
	if err != nil || report.Applied != 0 {
		t.Fatalf("applying existing rules: %+v, %v", report, err)
	}
}

func TestApplyRejectsStaleAndEditedPlans(t *testing.T) {
	requireLibrary(t)
	db, err := velr.OpenInMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	plan, err := Plan(assets, PlanOptions{DB: db})
	assertApplicable(t, plan, err)
	edited := plan
	edited.Statements = append([]string{"CREATE (:Injected)"}, plan.Statements...)
	_, err = Apply(db, edited)
	assertCode(t, err, "plan_changed")
	if err := db.Run("CREATE RANGE INDEX another FOR (n:Other) ON (n.code)"); err != nil {
		t.Fatal(err)
	}
	_, err = Apply(db, plan)
	assertCode(t, err, "stale_plan")
	for _, query := range []string{"MATCH (n:Injected) RETURN n", "SHOW CONSTRAINTS YIELD name"} {
		rows, err := db.Query(query)
		if err != nil || len(rows) != 0 {
			t.Fatalf("rejected plan wrote data: %s: %v, %v", query, rows, err)
		}
	}
}

func TestApplyRollsBackEarlierConstraintsAndOwnedIndexes(t *testing.T) {
	requireLibrary(t)
	const source = `
schema: https://neo4j.com/docs/ontology-graph-spec/3.0.0/schema.json
id: rollback
version: '1'
nodes:
  device:
    label: Device
    properties:
      alpha: {unique: true}
      beta: {must_exist: true}
`
	db, err := velr.OpenInMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Run("CREATE (:Device {alpha:'ok'})"); err != nil {
		t.Fatal(err)
	}
	query := "SHOW INDEXES YIELD name RETURN name ORDER BY name"
	indexesBefore, err := db.Query(query)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := Plan(source, PlanOptions{DB: db})
	assertApplicable(t, plan, err)
	if len(plan.Statements) != 2 || !strings.Contains(plan.Statements[0], "IS UNIQUE") {
		t.Fatalf("expected uniqueness before the failing existence rule: %+v", plan)
	}
	report, err := Apply(db, plan)
	if !errors.Is(err, velr.ErrConstraint) || report.Applied != 0 {
		t.Fatalf("applying invalid data: %+v, %v", report, err)
	}
	rules, err := db.Query("SHOW CONSTRAINTS YIELD name")
	if err != nil || len(rules) != 0 {
		t.Fatalf("rollback left constraints: %v, %v", rules, err)
	}
	indexesAfter, err := db.Query(query)
	if err != nil || !reflect.DeepEqual(indexesAfter, indexesBefore) {
		t.Fatalf("rollback changed indexes: before=%v, after=%v, err=%v", indexesBefore, indexesAfter, err)
	}
	if err := db.Run("CREATE (:Device {alpha:'ok'})"); err != nil {
		t.Fatalf("rolled-back uniqueness should allow the duplicate: %v", err)
	}
}
