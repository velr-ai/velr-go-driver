// Package velr provides Go bindings for the embedded Velr graph database.
//
// Velr executes openCypher queries with the syntax and function support
// described in the README's query language reference.
// The module bundles native runtime binaries for supported platforms.
// Applications do not need a Velr source checkout or separate runtime install.
//
// OpenInMemory opens an ephemeral graph. Open opens or creates a file-backed
// graph. OpenReadonly opens an existing graph without creating, initializing,
// migrating, or repairing it. Fulltext and vector indexes require a file-backed
// database. Close the connection only after its result handles are finished.
// Opening does not migrate automatically. Migrate supported older databases
// on a writable connection before graph queries or transactions, then reopen
// read-only connections before querying the migrated file.
//
// Query execution is synchronous. DB.Run discards result tables, DB.Exec returns
// a stream for statements that can produce multiple tables, DB.ExecOne requires
// exactly one table, and DB.Query converts one table to []map[string]any.
// Transaction methods provide the same shape on Tx. QueryOptions carries named
// parameters and an optional max-result-row cap; the WithParams,
// RunWithParams, QueryWithParams, and related helpers are convenience wrappers.
//
// Use DB.RunContext, DB.ExecContext, DB.ExecOneContext, or DB.QueryContext with a
// context.Context to cancel a query or set its deadline. Tx provides the same
// methods. The context covers execution and result fetching. Keep it active
// until you consume or close the results. Use errors.Is with context.Canceled
// or context.DeadlineExceeded to distinguish the two outcomes.
//
// Query, database, handle-state, and query-argument failures expose *Error through
// errors.As. Code is a numeric operation status; the exported Code constants
// retain statuses -1 through -6. Kind, Category, Detail, Phase, Hint, and source
// locations provide structured diagnostics when supported by the runtime.
// Message and Error() are single-line summaries. Report retains the full
// diagnostic, including query source and markers; use it for terminal rendering.
// Older runtimes retain Report but leave query classification and source fields empty.
// Use errors.Is for cancellation, handle-state sentinels, and structured
// filesystem failures such as fs.ErrNotExist, fs.ErrPermission, and fs.ErrExist.
// Check errors when starting a query, advancing tables, and fetching rows.
//
// Result data is exposed as Table, Rows, and Cell. Cell.Value returns plain Go
// values; stricter conversions are available through AsBool, AsInt64,
// AsFloat64, AsString, DecodeJSON, AssignTo, Scan, and Rows.NextInto.
// Cell.AsPropertyValue returns typed scalar/list property values. Cell.AsProperty
// decodes canonical Velr values into richer graph values such as Node,
// Relationship, Path, and GeoJSON. Node and Relationship properties are exposed
// as map[string]PropertyValue. Cell.Value preserves JSON integer tokens as int64
// throughout lists and maps. Decimal and exponent tokens become float64;
// numbers outside those ranges remain json.Number.
//
// Transactions are explicit. DB.Transaction commits when its callback returns
// nil and attempts rollback when the callback returns an error. Rollback failures
// are joined with callback or commit errors, and the transaction always closes.
// Callback panics propagate after cleanup. BeginTx gives direct
// access to Commit, Rollback, Close, Savepoint, SavepointNamed, RollbackTo, and
// ReleaseSavepoint. Active savepoint handles roll back and release on Close;
// call Release to retain changes, including for named handles.
// Complete savepoints newest first. Savepoints remain active until explicitly
// completed or the transaction closes; garbage collection does not roll them back.
//
// SchemaVersion, CurrentSchemaVersion, NeedsMigration, and Migrate expose the
// driver migration API. Explain and ExplainAnalyze return ExplainTrace handles
// with both compact and structured plan access.
//
// Fulltext and vector SEARCH is available through Cypher with runtime 0.2.62
// or newer. Use MATCH with SEARCH and SCORE AS, or the compatible fulltext/vector
// CALL procedures. Cosine SEARCH and vector procedure scores use the same
// normalized scale. For Euclidean/L2, SEARCH returns 1 / (1 + squaredDistance)
// and the procedures return -squaredDistance.
// Vector indexes can index stored
// vector/list properties directly, or use RegisterVectorEmbedder to call a Go
// VectorEmbedder for text-to-vector search; callback fields carry typed
// PropertyValue values. CREATE VECTOR INDEX ... OPTIONS { indexConfig: ... }
// configures Velr vector indexes. Prefer vector.dimensions and
// vector.similarity_function where they exist; dimensions and metric are
// accepted aliases. embedder names a registered callback for ON EACH [...]
// indexes, embedder_fingerprint stores application model/version metadata, and
// cache_policy controls embedder-output caching with required, best_effort, or
// none. It defaults to required with an embedder and none without one.
// Stored-vector indexes require none. HNSW tuning accepts integer values:
// vector.hnsw.m (1..512), vector.hnsw.ef_construction (1..3200), and vector.hnsw.ef_search
// (1..3200; default 64). Increasing these settings trades memory, disk usage,
// build time, or query latency for improved recall.
// Arrow IPC bytes are supported with BindArrowIPC and Table.ToArrowIPC; Arrow C
// Data Interface columns are supported with BindArrow and BindArrowChunks.
// Bound Arrow names are consumed from Cypher with UNWIND BIND('name') AS row.
//
// DB and its handles may be shared across goroutines. Share pointers to these
// handles; do not copy their values. Access to a connection
// is serialized; multi-step query and result workflows may interleave, so
// coordinate their use and closure in the application. An open Stream or Tx
// reserves the connection; unrelated operations return ErrConnBusy. Close an
// active TxStream before starting another query in its transaction. A table
// supports one open row cursor; close it before another cursor or Arrow export.
// Close cursors before tables, tables before streams, and remaining results
// before transactions and connections. Closing an ancestor invalidates its
// dependent handles with ErrClosed; close those handles to release resources.
// Completed transactions report ErrTxDone. Cells own their Go data and can be
// kept after closing results. ExplainTrace owns its data independently of the
// producing connection or transaction. Close waits for an in-flight database
// operation and is idempotent. Cancellation functions may be invoked from
// another goroutine.
//
// The README links the task guide, query language reference, examples, platform
// requirements, deployment options, and community support.
package velr
