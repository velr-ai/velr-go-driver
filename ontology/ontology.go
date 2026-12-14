// Package ontology validates ontology documents and applies reviewed schema
// plans to Velr databases.
package ontology

import (
	"bytes"
	"encoding/json"
	"os"
	"unicode/utf8"

	velr "github.com/velr-ai/velr-go-driver"
	"github.com/velr-ai/velr-go-driver/internal/addon"
)

var bundled addon.Bundle

// Diagnostic identifies a document location and explains a validation or
// planning result. Path is an RFC 6901 JSON Pointer. An empty path refers to the
// entire document.
type Diagnostic struct {
	Code    string `json:"code"`
	Path    string `json:"path"`
	Message string `json:"message"`
}

// ValidationReport contains the validated document or its diagnostics.
// The model preserves metadata and represents numbers as json.Number.
type ValidationReport struct {
	Model       map[string]any `json:"model"`
	Diagnostics []Diagnostic   `json:"diagnostics"`
}

// PlanOptions controls catalog inspection and graph structure enforcement.
type PlanOptions struct {
	// DB may be a read-only or writable connection. When both DB and Snapshot
	// are omitted, planning is offline.
	DB *velr.DB `json:"-"`
	// Snapshot is an opaque catalog snapshot from an earlier plan. Supply
	// either a snapshot or a database connection.
	Snapshot *string `json:"-"`
	// EnforceStructure includes implied labels and relationship endpoint
	// labels. The default plans property constraints.
	EnforceStructure bool `json:"enforce_structure"`
}

// OntologyPlan is a JSON-serializable review of proposed schema changes.
// Preserve the entire plan, including the source and snapshot, when saving it.
type OntologyPlan struct {
	Format       uint32       `json:"format"`
	Source       string       `json:"source"`
	Snapshot     *string      `json:"snapshot"`
	Options      PlanOptions  `json:"options"`
	ModelID      *string      `json:"model_id"`
	ModelVersion *string      `json:"model_version"`
	Statements   []string     `json:"statements"`
	Diagnostics  []Diagnostic `json:"diagnostics"`
	Notes        []Diagnostic `json:"notes"`
}

// CanApply reports whether the plan has a supported format and no blocking
// diagnostics. A valid plan can have zero statements.
func (plan OntologyPlan) CanApply() bool {
	return plan.Format == 1 && plan.ModelID != nil && len(plan.Diagnostics) == 0
}

// ApplyReport counts the schema statements committed by Apply.
type ApplyReport struct {
	Applied int `json:"applied"`
}

// Error describes a library failure or a rejected ontology request. Code can
// identify a stale plan, a changed plan, or another machine-readable error.
// Database errors are returned by the Velr driver.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	cause   error
}

func (e *Error) Error() string {
	return "velr ontology: " + e.Code + ": " + e.Message
}

// Unwrap returns the underlying library or encoding error when available.
func (e *Error) Unwrap() error {
	return e.cause
}

// Validate checks a YAML or JSON document without opening a database.
// Invalid documents are reported in Diagnostics.
func Validate(source string) (ValidationReport, error) {
	var report ValidationReport
	err := run(request{Command: "validate", Source: &source}, &report)
	return report, err
}

// Plan validates the source and previews the schema statements Velr can apply.
// Pass at most one PlanOptions. Unsupported or conflicting rules appear in
// Diagnostics and leave the statement list empty.
func Plan(source string, options ...PlanOptions) (OntologyPlan, error) {
	var report OntologyPlan
	var opts PlanOptions
	if len(options) > 1 {
		return report, &Error{Code: "invalid_options", Message: "provide at most one PlanOptions"}
	}
	if len(options) == 1 {
		opts = options[0]
	}
	snapshot := opts.Snapshot
	if opts.DB != nil {
		if snapshot != nil {
			return report, &Error{Code: "invalid_options", Message: "provide either a database or a snapshot"}
		}
		var err error
		snapshot, err = readSnapshot(opts.DB)
		if err != nil {
			return report, err
		}
	}
	err := run(request{
		Command:          "plan",
		Source:           &source,
		Snapshot:         snapshot,
		EnforceStructure: opts.EnforceStructure,
	}, &report)
	return report, err
}

// Apply checks the reviewed plan against a writable connection's live catalog,
// re-derives the statements, and installs them in one transaction. If a
// constraint rejects existing data, the transaction rolls back every change.
func Apply(db *velr.DB, plan OntologyPlan) (ApplyReport, error) {
	if db == nil {
		return ApplyReport{}, &Error{Code: "invalid_database", Message: "apply requires a database"}
	}
	var report ApplyReport
	err := db.Transaction(func(tx *velr.Tx) error {
		snapshot, err := readSnapshot(tx)
		if err != nil {
			return err
		}
		var prepared struct {
			Statements []string `json:"statements"`
		}
		if err := run(request{Command: "prepare_apply", Plan: &plan, Snapshot: snapshot}, &prepared); err != nil {
			return err
		}
		if prepared.Statements == nil {
			return &Error{Code: "invalid_response", Message: "missing prepared statements"}
		}
		for _, statement := range prepared.Statements {
			if err := tx.Run(statement); err != nil {
				return err
			}
		}
		report.Applied = len(prepared.Statements)
		return nil
	})
	if err != nil {
		return ApplyReport{}, err
	}
	return report, nil
}

type request struct {
	Command          string        `json:"command"`
	Source           *string       `json:"source,omitempty"`
	Snapshot         *string       `json:"snapshot,omitempty"`
	EnforceStructure bool          `json:"enforce_structure,omitempty"`
	Plan             *OntologyPlan `json:"plan,omitempty"`
}

func run(input request, report any) error {
	if input.Source != nil && !utf8.ValidString(*input.Source) {
		return &Error{Code: "invalid_source", Message: "source must be valid UTF-8"}
	}
	payload, err := json.Marshal(input)
	if err != nil {
		return &Error{Code: "invalid_request", Message: err.Error(), cause: err}
	}
	path, err := bundled.Resolve(os.Getenv("VELR_ONTOLOGY_LIBRARY"))
	if err != nil {
		return &Error{Code: "library_error", Message: err.Error(), cause: err}
	}
	data, err := addon.Call(path, "velr_ontology", 1, payload)
	if err != nil {
		return &Error{Code: "library_error", Message: err.Error(), cause: err}
	}
	var response struct {
		OK     *bool           `json:"ok"`
		Report json.RawMessage `json:"report"`
		Error  *Error          `json:"error"`
	}
	if err := json.Unmarshal(data, &response); err != nil {
		return &Error{Code: "invalid_response", Message: err.Error(), cause: err}
	}
	if response.OK != nil {
		if !*response.OK && response.Error != nil {
			return response.Error
		}
		if *response.OK && len(response.Report) > 0 && response.Report[0] == '{' {
			decoder := json.NewDecoder(bytes.NewReader(response.Report))
			decoder.UseNumber()
			if err := decoder.Decode(report); err != nil {
				return &Error{Code: "invalid_response", Message: err.Error(), cause: err}
			}
			return nil
		}
	}
	return &Error{Code: "invalid_response", Message: "missing library result"}
}

type catalogReader interface {
	ExecOne(string, ...velr.QueryOptions) (*velr.Table, error)
}

func readSnapshot(reader catalogReader) (*string, error) {
	var queries struct {
		Constraints string `json:"constraints"`
		Indexes     string `json:"indexes"`
	}
	if err := run(request{Command: "snapshot_queries"}, &queries); err != nil {
		return nil, err
	}
	if queries.Constraints == "" || queries.Indexes == "" {
		return nil, &Error{Code: "invalid_response", Message: "missing catalog queries"}
	}
	constraints, err := catalogRows(reader, queries.Constraints)
	if err != nil {
		return nil, err
	}
	indexes, err := catalogRows(reader, queries.Indexes)
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(struct {
		Constraints [][]any `json:"constraints"`
		Indexes     [][]any `json:"indexes"`
	}{Constraints: constraints, Indexes: indexes})
	if err != nil {
		return nil, &Error{Code: "invalid_catalog", Message: err.Error(), cause: err}
	}
	snapshot := string(data)
	return &snapshot, nil
}

func catalogRows(reader catalogReader, query string) ([][]any, error) {
	table, err := reader.ExecOne(query)
	if err != nil {
		return nil, err
	}
	defer table.Close()
	rows := make([][]any, 0)
	err = table.ForEachRow(func(cells []velr.Cell) error {
		row := make([]any, len(cells))
		for i, cell := range cells {
			row[i] = cell.Value()
		}
		rows = append(rows, row)
		return nil
	})
	return rows, err
}
