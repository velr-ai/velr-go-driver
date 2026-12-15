package velr

/*
#cgo !windows LDFLAGS: -ldl

#include <stdlib.h>
#include <stdint.h>
#include <stddef.h>
#include <string.h>
#include <stdio.h>

#ifdef _WIN32
#include <windows.h>
static void *velr_go_open_library(const char *path) { return (void*)LoadLibraryA(path); }
static void *velr_go_symbol(void *handle, const char *name) { return (void*)GetProcAddress((HMODULE)handle, name); }
static const char *velr_go_last_error(void) { return "failed to load Velr native runtime"; }
static void velr_go_close_library(void *handle) { if (handle) FreeLibrary((HMODULE)handle); }
#else
#include <dlfcn.h>
static void *velr_go_open_library(const char *path) { return dlopen(path, RTLD_NOW | RTLD_LOCAL); }
static void *velr_go_symbol(void *handle, const char *name) { return dlsym(handle, name); }
static const char *velr_go_last_error(void) {
	const char *err = dlerror();
	return err ? err : "unknown dynamic loader error";
}
static void velr_go_close_library(void *handle) { if (handle) dlclose(handle); }
#endif

typedef struct velr_db velr_db;
typedef struct velr_stream velr_stream;
typedef struct velr_table velr_table;
typedef struct velr_rows velr_rows;
typedef struct velr_tx velr_tx;
typedef struct velr_sp velr_sp;
typedef struct velr_stream_tx velr_stream_tx;
typedef struct velr_query_params velr_query_params;
typedef struct velr_query_control velr_query_control;
typedef struct velr_explain_trace velr_explain_trace;
struct ArrowSchema;
struct ArrowArray;

typedef int velr_code;

enum {
	VELR_GO_OK = 0,
	VELR_GO_EARG = -1,
	VELR_GO_EUTF = -2,
	VELR_GO_ESTATE = -3,
	VELR_GO_EERR = -4,
	VELR_GO_ECANCELLED = -5,
	VELR_GO_EDEADLINE = -6
};

enum {
	VELR_GO_NULL = 0,
	VELR_GO_BOOL = 1,
	VELR_GO_INT64 = 2,
	VELR_GO_DOUBLE = 3,
	VELR_GO_TEXT = 4,
	VELR_GO_JSON = 5
};

typedef struct velr_cell {
	int ty;
	int64_t i64_;
	double f64_;
	const uint8_t *ptr;
	size_t len;
} velr_cell;

typedef struct velr_strview {
	const uint8_t *ptr;
	size_t len;
} velr_strview;

typedef struct velr_query_options {
	int has_max_result_rows;
	size_t max_result_rows;
	const velr_query_params *params;
} velr_query_options;

typedef struct velr_param_map_entry {
	size_t row_index;
	velr_strview key;
	velr_cell value;
} velr_param_map_entry;

typedef struct velr_migration_report {
	int32_t from_version;
	int32_t to_version;
	int status;
	size_t step_count;
	char *steps;
} velr_migration_report;

typedef enum velr_vector_embedding_purpose {
	VELR_VECTOR_EMBEDDING_INDEX_ENTITY = 0,
	VELR_VECTOR_EMBEDDING_QUERY = 1
} velr_vector_embedding_purpose;

typedef enum velr_vector_entity_kind {
	VELR_VECTOR_ENTITY_NONE = 0,
	VELR_VECTOR_ENTITY_NODE = 1,
	VELR_VECTOR_ENTITY_RELATIONSHIP = 2
} velr_vector_entity_kind;

typedef enum velr_property_value_type {
	VELR_PROPERTY_NULL = 0,
	VELR_PROPERTY_BOOL = 1,
	VELR_PROPERTY_INT64 = 2,
	VELR_PROPERTY_DOUBLE = 3,
	VELR_PROPERTY_STRING = 4,
	VELR_PROPERTY_DATE = 5,
	VELR_PROPERTY_LOCAL_TIME = 6,
	VELR_PROPERTY_ZONED_TIME = 7,
	VELR_PROPERTY_LOCAL_DATETIME = 8,
	VELR_PROPERTY_ZONED_DATETIME = 9,
	VELR_PROPERTY_DURATION = 10,
	VELR_PROPERTY_POINT = 11,
	VELR_PROPERTY_GEOMETRY = 12,
	VELR_PROPERTY_GEOGRAPHY = 13,
	VELR_PROPERTY_LIST = 14,
	VELR_PROPERTY_VECTOR = 15,
	VELR_PROPERTY_BYTES = 16
} velr_property_value_type;

typedef enum velr_storage_value_type {
	VELR_STORAGE_NULL = 0,
	VELR_STORAGE_INT64 = 1,
	VELR_STORAGE_DOUBLE = 2,
	VELR_STORAGE_TEXT = 3,
	VELR_STORAGE_BLOB = 4
} velr_storage_value_type;

typedef struct velr_vector_embedding_field {
	int has_name;
	velr_strview name;
	velr_property_value_type value_type;
	velr_storage_value_type storage_type;
	int64_t i64_;
	double f64_;
	velr_strview bytes;
	velr_strview json;
	velr_strview display;
} velr_vector_embedding_field;

typedef struct velr_vector_embedding_input {
	velr_strview index_name;
	size_t dimensions;
	velr_vector_embedding_purpose purpose;
	velr_vector_entity_kind entity_kind;
	int has_entity_id;
	int64_t entity_id;
	const velr_vector_embedding_field *fields;
	size_t field_count;
} velr_vector_embedding_input;

typedef velr_code (*velr_vector_embedder_callback)(
	void *user_data,
	const velr_vector_embedding_input *inputs,
	size_t input_count,
	size_t dimensions,
	float *out_vectors,
	char *err_buf,
	size_t err_buf_len);

typedef void (*velr_vector_embedder_free_callback)(void *user_data);

typedef struct velr_arrow_chunks {
	const struct ArrowSchema* const* schemas;
	const struct ArrowArray* const* arrays;
	size_t chunk_count;
} velr_arrow_chunks;

extern velr_code velrGoVectorEmbedder(
	void *user_data,
	const velr_vector_embedding_input *inputs,
	size_t input_count,
	size_t dimensions,
	float *out_vectors,
	char *err_buf,
	size_t err_buf_len);

extern void velrGoVectorEmbedderFree(void *user_data);

typedef struct velr_explain_plan_meta {
	velr_strview plan_id;
	velr_strview cypher;
	size_t step_count;
} velr_explain_plan_meta;

typedef struct velr_explain_step_meta {
	size_t step_no;
	velr_strview group_id;
	velr_strview op_index;
	velr_strview phase;
	velr_strview title;
	velr_strview source;
	velr_strview note;
	size_t statement_count;
} velr_explain_step_meta;

typedef struct velr_explain_stmt_meta {
	velr_strview stmt_id;
	velr_strview kind;
	velr_strview sql;
	velr_strview note;
	size_t sqlite_plan_count;
} velr_explain_stmt_meta;

typedef void (*fn_velr_string_free)(char*);
typedef char* (*fn_velr_error_details_json)(const char*);
typedef void (*fn_velr_free)(uint8_t*, size_t);
typedef velr_code (*fn_velr_open)(const char*, velr_db**, char**);
typedef struct velr_extension_config {
	const char *path;
	size_t memory_limit_bytes;
} velr_extension_config;
typedef velr_code (*fn_velr_open_with_extensions)(const char*, const velr_extension_config*, size_t, velr_db**, char**);
typedef velr_code (*fn_velr_create)(const char*, const char* const*, size_t, velr_db**, char**);
typedef velr_code (*fn_velr_inline_edge_properties_json)(velr_db*, char**, char**);
typedef velr_code (*fn_velr_open_existing_readonly)(const char*, velr_db**, char**);
typedef void (*fn_velr_close)(velr_db*);
typedef velr_query_params* (*fn_velr_query_params_new)(void);
typedef void (*fn_velr_query_params_free)(velr_query_params*);
typedef velr_code (*fn_velr_query_params_set_null)(velr_query_params*, velr_strview, char**);
typedef velr_code (*fn_velr_query_params_set_bool)(velr_query_params*, velr_strview, int, char**);
typedef velr_code (*fn_velr_query_params_set_i64)(velr_query_params*, velr_strview, int64_t, char**);
typedef velr_code (*fn_velr_query_params_set_f64)(velr_query_params*, velr_strview, double, char**);
typedef velr_code (*fn_velr_query_params_set_text)(velr_query_params*, velr_strview, velr_strview, char**);
typedef velr_code (*fn_velr_query_params_set_json)(velr_query_params*, velr_strview, velr_strview, char**);
typedef velr_code (*fn_velr_query_param_row_map_required_columns)(velr_strview, velr_strview, char**, char**);
typedef velr_code (*fn_velr_query_params_set_row_maps)(velr_query_params*, velr_strview, size_t, const velr_param_map_entry*, size_t, char**);
typedef velr_code (*fn_velr_query_params_set_row_map_columns)(velr_query_params*, velr_strview, size_t, const velr_strview*, size_t, const velr_cell*, const uint8_t*, char**);
typedef velr_code (*fn_velr_query_params_set_row_map_packed_columns_u8_u32)(velr_query_params*, velr_strview, size_t, const velr_strview*, size_t, const uint8_t*, const int64_t*, const double*, const uint32_t*, const uint32_t*, const uint8_t*, size_t, const uint8_t*, char**);
typedef velr_code (*fn_velr_schema_version)(velr_db*, int32_t*, char**);
typedef velr_code (*fn_velr_current_schema_version)(velr_db*, int32_t*, char**);
typedef velr_code (*fn_velr_needs_migration)(velr_db*, int*, char**);
typedef velr_code (*fn_velr_migrate)(velr_db*, velr_migration_report*, char**);
typedef velr_code (*fn_velr_vacuum)(velr_db*, char**);
typedef void (*fn_velr_migration_report_clear)(velr_migration_report*);
typedef velr_code (*fn_velr_register_vector_embedder)(velr_db*, velr_strview, velr_vector_embedder_callback, void*, velr_vector_embedder_free_callback, char**);
typedef velr_query_control* (*fn_velr_query_control_new)(uint64_t);
typedef void (*fn_velr_query_control_cancel)(const velr_query_control*);
typedef void (*fn_velr_query_control_free)(velr_query_control*);
typedef velr_code (*fn_velr_exec_start_with_control)(velr_db*, const char*, const velr_query_options*, const velr_query_control*, velr_stream**, char**);
typedef velr_code (*fn_velr_exec_one_with_control)(velr_db*, const char*, const velr_query_options*, const velr_query_control*, velr_table**, char**);
typedef velr_code (*fn_velr_run_with_control)(velr_db*, const char*, const velr_query_options*, const velr_query_control*, char**);
typedef velr_code (*fn_velr_tx_exec_start_with_control)(velr_tx*, const char*, const velr_query_options*, const velr_query_control*, velr_stream_tx**, char**);
typedef velr_code (*fn_velr_tx_run_with_control)(velr_tx*, const char*, const velr_query_options*, const velr_query_control*, char**);
typedef velr_code (*fn_velr_exec_start)(velr_db*, const char*, velr_stream**, char**);
typedef velr_code (*fn_velr_exec_start_with_options)(velr_db*, const char*, const velr_query_options*, velr_stream**, char**);
typedef velr_code (*fn_velr_run)(velr_db*, const char*, char**);
typedef velr_code (*fn_velr_run_with_options)(velr_db*, const char*, const velr_query_options*, char**);
typedef void (*fn_velr_exec_close)(velr_stream*);
typedef velr_code (*fn_velr_stream_next_table)(velr_stream*, velr_table**, int*, char**);
typedef velr_code (*fn_velr_exec_one)(velr_db*, const char*, velr_table**, char**);
typedef velr_code (*fn_velr_exec_one_with_options)(velr_db*, const char*, const velr_query_options*, velr_table**, char**);
typedef void (*fn_velr_table_close)(velr_table*);
typedef size_t (*fn_velr_table_column_count)(velr_table*);
typedef velr_code (*fn_velr_table_column_name)(velr_table*, size_t, const uint8_t**, size_t*);
typedef velr_code (*fn_velr_table_rows_open)(velr_table*, velr_rows**, char**);
typedef void (*fn_velr_rows_close)(velr_rows*);
typedef int (*fn_velr_rows_next)(velr_rows*, velr_cell*, size_t, size_t*, char**);
typedef velr_code (*fn_velr_table_ipc_file_malloc)(velr_table*, uint8_t**, size_t*, char**);
typedef velr_code (*fn_velr_bind_arrow)(velr_db*, const char*, const struct ArrowSchema* const*, const struct ArrowArray* const*, const velr_strview*, size_t, char**);
typedef velr_code (*fn_velr_bind_arrow_ipc)(velr_db*, const char*, const uint8_t*, size_t, char**);
typedef velr_code (*fn_velr_bind_arrow_chunks)(velr_db*, const char*, const velr_arrow_chunks*, const velr_strview*, size_t, char**);
typedef velr_code (*fn_velr_tx_begin)(velr_db*, velr_tx**, char**);
typedef velr_code (*fn_velr_tx_commit)(velr_tx*, char**);
typedef velr_code (*fn_velr_tx_rollback)(velr_tx*, char**);
typedef void (*fn_velr_tx_close)(velr_tx*);
typedef velr_code (*fn_velr_tx_exec_start)(velr_tx*, const char*, velr_stream_tx**, char**);
typedef velr_code (*fn_velr_tx_exec_start_with_options)(velr_tx*, const char*, const velr_query_options*, velr_stream_tx**, char**);
typedef velr_code (*fn_velr_tx_run)(velr_tx*, const char*, char**);
typedef velr_code (*fn_velr_tx_run_with_options)(velr_tx*, const char*, const velr_query_options*, char**);
typedef velr_code (*fn_velr_stream_tx_next_table)(velr_stream_tx*, velr_table**, int*, char**);
typedef void (*fn_velr_exec_tx_close)(velr_stream_tx*);
typedef velr_code (*fn_velr_tx_savepoint)(velr_tx*, velr_sp**, char**);
typedef velr_code (*fn_velr_tx_savepoint_named)(velr_tx*, const char*, velr_sp**, char**);
typedef velr_code (*fn_velr_tx_rollback_to)(velr_tx*, const char*, char**);
typedef velr_code (*fn_velr_sp_release)(velr_sp*, char**);
typedef velr_code (*fn_velr_sp_rollback)(velr_sp*, char**);
typedef void (*fn_velr_sp_close)(velr_sp*);
typedef velr_code (*fn_velr_tx_bind_arrow)(velr_tx*, const char*, const struct ArrowSchema* const*, const struct ArrowArray* const*, const velr_strview*, size_t, char**);
typedef velr_code (*fn_velr_tx_bind_arrow_ipc)(velr_tx*, const char*, const uint8_t*, size_t, char**);
typedef velr_code (*fn_velr_tx_bind_arrow_chunks)(velr_tx*, const char*, const velr_arrow_chunks*, const velr_strview*, size_t, char**);
typedef velr_code (*fn_velr_explain)(velr_db*, const char*, velr_explain_trace**, char**);
typedef velr_code (*fn_velr_explain_with_params)(velr_db*, const char*, const velr_query_params*, velr_explain_trace**, char**);
typedef velr_code (*fn_velr_explain_analyze)(velr_db*, const char*, velr_explain_trace**, char**);
typedef velr_code (*fn_velr_tx_explain)(velr_tx*, const char*, velr_explain_trace**, char**);
typedef velr_code (*fn_velr_tx_explain_analyze)(velr_tx*, const char*, velr_explain_trace**, char**);
typedef void (*fn_velr_explain_trace_close)(velr_explain_trace*);
typedef size_t (*fn_velr_explain_trace_plan_count)(velr_explain_trace*);
typedef velr_code (*fn_velr_explain_trace_plan_meta)(velr_explain_trace*, size_t, velr_explain_plan_meta*);
typedef size_t (*fn_velr_explain_trace_step_count)(velr_explain_trace*, size_t);
typedef velr_code (*fn_velr_explain_trace_step_meta)(velr_explain_trace*, size_t, size_t, velr_explain_step_meta*);
typedef size_t (*fn_velr_explain_trace_statement_count)(velr_explain_trace*, size_t, size_t);
typedef velr_code (*fn_velr_explain_trace_statement_meta)(velr_explain_trace*, size_t, size_t, size_t, velr_explain_stmt_meta*);
typedef size_t (*fn_velr_explain_trace_sqlite_plan_count)(velr_explain_trace*, size_t, size_t, size_t);
typedef velr_code (*fn_velr_explain_trace_sqlite_plan_detail)(velr_explain_trace*, size_t, size_t, size_t, size_t, velr_strview*);
typedef velr_code (*fn_velr_explain_trace_compact_len)(velr_explain_trace*, size_t*, char**);
typedef velr_code (*fn_velr_explain_trace_compact_write)(velr_explain_trace*, uint8_t*, size_t, size_t*, char**);
typedef velr_code (*fn_velr_explain_trace_compact_malloc)(velr_explain_trace*, uint8_t**, size_t*, char**);

typedef struct velr_api {
	void *handle;
	char err[1024];
	fn_velr_string_free velr_string_free;
	fn_velr_error_details_json velr_error_details_json;
	fn_velr_free velr_free;
	fn_velr_open velr_open;
	fn_velr_open_with_extensions velr_open_with_extensions;
	fn_velr_open_with_extensions velr_open_existing_readonly_with_extensions;
	fn_velr_create velr_create;
	fn_velr_inline_edge_properties_json velr_inline_edge_properties_json;
	fn_velr_open_existing_readonly velr_open_existing_readonly;
	fn_velr_close velr_close;
	fn_velr_query_params_new velr_query_params_new;
	fn_velr_query_params_free velr_query_params_free;
	fn_velr_query_params_set_null velr_query_params_set_null;
	fn_velr_query_params_set_bool velr_query_params_set_bool;
	fn_velr_query_params_set_i64 velr_query_params_set_i64;
	fn_velr_query_params_set_f64 velr_query_params_set_f64;
	fn_velr_query_params_set_text velr_query_params_set_text;
	fn_velr_query_params_set_json velr_query_params_set_json;
	fn_velr_query_param_row_map_required_columns velr_query_param_row_map_required_columns;
	fn_velr_query_params_set_row_maps velr_query_params_set_row_maps;
	fn_velr_query_params_set_row_map_columns velr_query_params_set_row_map_columns;
	fn_velr_query_params_set_row_map_packed_columns_u8_u32 velr_query_params_set_row_map_packed_columns_u8_u32;
	fn_velr_schema_version velr_schema_version;
	fn_velr_current_schema_version velr_current_schema_version;
	fn_velr_needs_migration velr_needs_migration;
	fn_velr_migrate velr_migrate;
	fn_velr_vacuum velr_vacuum;
	fn_velr_migration_report_clear velr_migration_report_clear;
	fn_velr_register_vector_embedder velr_register_vector_embedder;
	fn_velr_query_control_new velr_query_control_new;
	fn_velr_query_control_cancel velr_query_control_cancel;
	fn_velr_query_control_free velr_query_control_free;
	fn_velr_exec_start_with_control velr_exec_start_with_control;
	fn_velr_exec_one_with_control velr_exec_one_with_control;
	fn_velr_run_with_control velr_run_with_control;
	fn_velr_tx_exec_start_with_control velr_tx_exec_start_with_control;
	fn_velr_tx_run_with_control velr_tx_run_with_control;
	fn_velr_exec_start velr_exec_start;
	fn_velr_exec_start_with_options velr_exec_start_with_options;
	fn_velr_run velr_run;
	fn_velr_run_with_options velr_run_with_options;
	fn_velr_exec_close velr_exec_close;
	fn_velr_stream_next_table velr_stream_next_table;
	fn_velr_exec_one velr_exec_one;
	fn_velr_exec_one_with_options velr_exec_one_with_options;
	fn_velr_table_close velr_table_close;
	fn_velr_table_column_count velr_table_column_count;
	fn_velr_table_column_name velr_table_column_name;
	fn_velr_table_rows_open velr_table_rows_open;
	fn_velr_rows_close velr_rows_close;
	fn_velr_rows_next velr_rows_next;
	fn_velr_table_ipc_file_malloc velr_table_ipc_file_malloc;
	fn_velr_bind_arrow velr_bind_arrow;
	fn_velr_bind_arrow_ipc velr_bind_arrow_ipc;
	fn_velr_bind_arrow_chunks velr_bind_arrow_chunks;
	fn_velr_tx_begin velr_tx_begin;
	fn_velr_tx_commit velr_tx_commit;
	fn_velr_tx_rollback velr_tx_rollback;
	fn_velr_tx_close velr_tx_close;
	fn_velr_tx_exec_start velr_tx_exec_start;
	fn_velr_tx_exec_start_with_options velr_tx_exec_start_with_options;
	fn_velr_tx_run velr_tx_run;
	fn_velr_tx_run_with_options velr_tx_run_with_options;
	fn_velr_stream_tx_next_table velr_stream_tx_next_table;
	fn_velr_exec_tx_close velr_exec_tx_close;
	fn_velr_tx_savepoint velr_tx_savepoint;
	fn_velr_tx_savepoint_named velr_tx_savepoint_named;
	fn_velr_tx_rollback_to velr_tx_rollback_to;
	fn_velr_sp_release velr_sp_release;
	fn_velr_sp_rollback velr_sp_rollback;
	fn_velr_sp_close velr_sp_close;
	fn_velr_tx_bind_arrow velr_tx_bind_arrow;
	fn_velr_tx_bind_arrow_ipc velr_tx_bind_arrow_ipc;
	fn_velr_tx_bind_arrow_chunks velr_tx_bind_arrow_chunks;
	fn_velr_explain velr_explain;
	fn_velr_explain_with_params velr_explain_with_params;
	fn_velr_explain_analyze velr_explain_analyze;
	fn_velr_tx_explain velr_tx_explain;
	fn_velr_tx_explain_analyze velr_tx_explain_analyze;
	fn_velr_explain_trace_close velr_explain_trace_close;
	fn_velr_explain_trace_plan_count velr_explain_trace_plan_count;
	fn_velr_explain_trace_plan_meta velr_explain_trace_plan_meta;
	fn_velr_explain_trace_step_count velr_explain_trace_step_count;
	fn_velr_explain_trace_step_meta velr_explain_trace_step_meta;
	fn_velr_explain_trace_statement_count velr_explain_trace_statement_count;
	fn_velr_explain_trace_statement_meta velr_explain_trace_statement_meta;
	fn_velr_explain_trace_sqlite_plan_count velr_explain_trace_sqlite_plan_count;
	fn_velr_explain_trace_sqlite_plan_detail velr_explain_trace_sqlite_plan_detail;
	fn_velr_explain_trace_compact_len velr_explain_trace_compact_len;
	fn_velr_explain_trace_compact_write velr_explain_trace_compact_write;
	fn_velr_explain_trace_compact_malloc velr_explain_trace_compact_malloc;
} velr_api;

static int velr_go_load_symbol(velr_api *api, const char *name, void **out) {
	*out = velr_go_symbol(api->handle, name);
	if (!*out) {
		snprintf(api->err, sizeof(api->err), "missing Velr runtime symbol %s: %s", name, velr_go_last_error());
		return -1;
	}
	return 0;
}

#define VELR_GO_LOAD(name) if (velr_go_load_symbol(api, #name, (void**)&api->name) != 0) return -1

static int velr_go_api_load(velr_api *api, const char *path) {
	memset(api, 0, sizeof(*api));
	api->handle = velr_go_open_library(path);
	if (!api->handle) {
		snprintf(api->err, sizeof(api->err), "failed to load Velr runtime %s: %s", path, velr_go_last_error());
		return -1;
	}
	VELR_GO_LOAD(velr_string_free);
	VELR_GO_LOAD(velr_free);
	VELR_GO_LOAD(velr_open);
	api->velr_open_with_extensions = (fn_velr_open_with_extensions)velr_go_symbol(api->handle, "velr_open_with_extensions");
	api->velr_open_existing_readonly_with_extensions = (fn_velr_open_with_extensions)velr_go_symbol(api->handle, "velr_open_existing_readonly_with_extensions");
	api->velr_create = (fn_velr_create)velr_go_symbol(api->handle, "velr_create");
	api->velr_inline_edge_properties_json = (fn_velr_inline_edge_properties_json)velr_go_symbol(api->handle, "velr_inline_edge_properties_json");
	VELR_GO_LOAD(velr_open_existing_readonly);
	VELR_GO_LOAD(velr_close);
	VELR_GO_LOAD(velr_query_params_new);
	VELR_GO_LOAD(velr_query_params_free);
	VELR_GO_LOAD(velr_query_params_set_null);
	VELR_GO_LOAD(velr_query_params_set_bool);
	VELR_GO_LOAD(velr_query_params_set_i64);
	VELR_GO_LOAD(velr_query_params_set_f64);
	VELR_GO_LOAD(velr_query_params_set_text);
	VELR_GO_LOAD(velr_query_params_set_json);
	VELR_GO_LOAD(velr_query_param_row_map_required_columns);
	VELR_GO_LOAD(velr_query_params_set_row_maps);
	VELR_GO_LOAD(velr_query_params_set_row_map_columns);
	VELR_GO_LOAD(velr_query_params_set_row_map_packed_columns_u8_u32);
	VELR_GO_LOAD(velr_schema_version);
	VELR_GO_LOAD(velr_current_schema_version);
	VELR_GO_LOAD(velr_needs_migration);
	VELR_GO_LOAD(velr_migrate);
	VELR_GO_LOAD(velr_vacuum);
	VELR_GO_LOAD(velr_migration_report_clear);
	VELR_GO_LOAD(velr_register_vector_embedder);
	VELR_GO_LOAD(velr_exec_start);
	VELR_GO_LOAD(velr_exec_start_with_options);
	VELR_GO_LOAD(velr_run);
	VELR_GO_LOAD(velr_run_with_options);
	VELR_GO_LOAD(velr_exec_close);
	VELR_GO_LOAD(velr_stream_next_table);
	VELR_GO_LOAD(velr_exec_one);
	VELR_GO_LOAD(velr_exec_one_with_options);
	VELR_GO_LOAD(velr_table_close);
	VELR_GO_LOAD(velr_table_column_count);
	VELR_GO_LOAD(velr_table_column_name);
	VELR_GO_LOAD(velr_table_rows_open);
	VELR_GO_LOAD(velr_rows_close);
	VELR_GO_LOAD(velr_rows_next);
	VELR_GO_LOAD(velr_table_ipc_file_malloc);
	VELR_GO_LOAD(velr_bind_arrow);
	VELR_GO_LOAD(velr_bind_arrow_ipc);
	VELR_GO_LOAD(velr_bind_arrow_chunks);
	VELR_GO_LOAD(velr_tx_begin);
	VELR_GO_LOAD(velr_tx_commit);
	VELR_GO_LOAD(velr_tx_rollback);
	VELR_GO_LOAD(velr_tx_close);
	VELR_GO_LOAD(velr_tx_exec_start);
	VELR_GO_LOAD(velr_tx_exec_start_with_options);
	VELR_GO_LOAD(velr_tx_run);
	VELR_GO_LOAD(velr_tx_run_with_options);
	VELR_GO_LOAD(velr_stream_tx_next_table);
	VELR_GO_LOAD(velr_exec_tx_close);
	VELR_GO_LOAD(velr_tx_savepoint);
	VELR_GO_LOAD(velr_tx_savepoint_named);
	VELR_GO_LOAD(velr_tx_rollback_to);
	VELR_GO_LOAD(velr_sp_release);
	VELR_GO_LOAD(velr_sp_rollback);
	VELR_GO_LOAD(velr_sp_close);
	VELR_GO_LOAD(velr_tx_bind_arrow);
	VELR_GO_LOAD(velr_tx_bind_arrow_ipc);
	VELR_GO_LOAD(velr_tx_bind_arrow_chunks);
	VELR_GO_LOAD(velr_explain);
	VELR_GO_LOAD(velr_explain_analyze);
	VELR_GO_LOAD(velr_tx_explain);
	VELR_GO_LOAD(velr_tx_explain_analyze);
	VELR_GO_LOAD(velr_explain_trace_close);
	VELR_GO_LOAD(velr_explain_trace_plan_count);
	VELR_GO_LOAD(velr_explain_trace_plan_meta);
	VELR_GO_LOAD(velr_explain_trace_step_count);
	VELR_GO_LOAD(velr_explain_trace_step_meta);
	VELR_GO_LOAD(velr_explain_trace_statement_count);
	VELR_GO_LOAD(velr_explain_trace_statement_meta);
	VELR_GO_LOAD(velr_explain_trace_sqlite_plan_count);
	VELR_GO_LOAD(velr_explain_trace_sqlite_plan_detail);
	VELR_GO_LOAD(velr_explain_trace_compact_len);
	VELR_GO_LOAD(velr_explain_trace_compact_write);
	VELR_GO_LOAD(velr_explain_trace_compact_malloc);
	api->velr_query_control_new = (fn_velr_query_control_new)velr_go_symbol(api->handle, "velr_query_control_new");
	api->velr_query_control_cancel = (fn_velr_query_control_cancel)velr_go_symbol(api->handle, "velr_query_control_cancel");
	api->velr_query_control_free = (fn_velr_query_control_free)velr_go_symbol(api->handle, "velr_query_control_free");
	api->velr_exec_start_with_control = (fn_velr_exec_start_with_control)velr_go_symbol(api->handle, "velr_exec_start_with_control");
	api->velr_exec_one_with_control = (fn_velr_exec_one_with_control)velr_go_symbol(api->handle, "velr_exec_one_with_control");
	api->velr_run_with_control = (fn_velr_run_with_control)velr_go_symbol(api->handle, "velr_run_with_control");
	api->velr_tx_exec_start_with_control = (fn_velr_tx_exec_start_with_control)velr_go_symbol(api->handle, "velr_tx_exec_start_with_control");
	api->velr_tx_run_with_control = (fn_velr_tx_run_with_control)velr_go_symbol(api->handle, "velr_tx_run_with_control");
	api->velr_explain_with_params = (fn_velr_explain_with_params)velr_go_symbol(api->handle, "velr_explain_with_params");
	api->velr_error_details_json = (fn_velr_error_details_json)velr_go_symbol(api->handle, "velr_error_details_json");
	return 0;
}

static const char *velr_go_api_error(velr_api *api) { return api->err; }

static void velr_go_string_free(velr_api *api, char *s) { api->velr_string_free(s); }
static char *velr_go_error_details_json(velr_api *api, const char *error) { return api->velr_error_details_json ? api->velr_error_details_json(error) : NULL; }
static void velr_go_free(velr_api *api, uint8_t *p, size_t len) { api->velr_free(p, len); }
static velr_code velr_go_open(velr_api *api, const char *path, velr_db **out, char **err) { return api->velr_open(path, out, err); }
static fn_velr_open_with_extensions velr_go_extension_opener(velr_api *api, int readonly) {
	return readonly ? api->velr_open_existing_readonly_with_extensions : api->velr_open_with_extensions;
}
static velr_code velr_go_open_with_extensions(fn_velr_open_with_extensions open, const char *path, const velr_extension_config *extensions, size_t count, velr_db **out, char **err) {
	return open(path, extensions, count, out, err);
}
static int velr_go_has_create(velr_api *api) { return api->velr_create != NULL; }
static int velr_go_has_inline_edge_properties(velr_api *api) { return api->velr_inline_edge_properties_json != NULL; }
static velr_code velr_go_create(velr_api *api, const char *path, char **names, size_t count, velr_db **out, char **err) { return api->velr_create(path, (const char* const*)names, count, out, err); }
static velr_code velr_go_inline_edge_properties_json(velr_api *api, velr_db *db, char **out, char **err) { return api->velr_inline_edge_properties_json(db, out, err); }
static velr_code velr_go_open_existing_readonly(velr_api *api, const char *path, velr_db **out, char **err) { return api->velr_open_existing_readonly(path, out, err); }
static void velr_go_close(velr_api *api, velr_db *db) { api->velr_close(db); }
static velr_query_params *velr_go_query_params_new(velr_api *api) { return api->velr_query_params_new(); }
static void velr_go_query_params_free(velr_api *api, velr_query_params *params) { api->velr_query_params_free(params); }
static velr_code velr_go_query_params_set_null(velr_api *api, velr_query_params *params, velr_strview name, char **err) { return api->velr_query_params_set_null(params, name, err); }
static velr_code velr_go_query_params_set_bool(velr_api *api, velr_query_params *params, velr_strview name, int value, char **err) { return api->velr_query_params_set_bool(params, name, value, err); }
static velr_code velr_go_query_params_set_i64(velr_api *api, velr_query_params *params, velr_strview name, int64_t value, char **err) { return api->velr_query_params_set_i64(params, name, value, err); }
static velr_code velr_go_query_params_set_f64(velr_api *api, velr_query_params *params, velr_strview name, double value, char **err) { return api->velr_query_params_set_f64(params, name, value, err); }
static velr_code velr_go_query_params_set_text(velr_api *api, velr_query_params *params, velr_strview name, velr_strview value, char **err) { return api->velr_query_params_set_text(params, name, value, err); }
static velr_code velr_go_query_params_set_json(velr_api *api, velr_query_params *params, velr_strview name, velr_strview value, char **err) { return api->velr_query_params_set_json(params, name, value, err); }
static velr_code velr_go_query_param_row_map_required_columns(velr_api *api, velr_strview cypher, velr_strview param_name, char **out_json, char **err) { return api->velr_query_param_row_map_required_columns(cypher, param_name, out_json, err); }
static velr_code velr_go_query_params_set_row_maps(velr_api *api, velr_query_params *params, velr_strview name, size_t row_count, const velr_param_map_entry *entries, size_t entry_count, char **err) { return api->velr_query_params_set_row_maps(params, name, row_count, entries, entry_count, err); }
static velr_code velr_go_query_params_set_row_map_columns(velr_api *api, velr_query_params *params, velr_strview name, size_t row_count, const velr_strview *colnames, size_t col_count, const velr_cell *cells, const uint8_t *present, char **err) { return api->velr_query_params_set_row_map_columns(params, name, row_count, colnames, col_count, cells, present, err); }
static velr_code velr_go_query_params_set_row_map_packed_columns_u8_u32(velr_api *api, velr_query_params *params, velr_strview name, size_t row_count, const velr_strview *colnames, size_t col_count, const uint8_t *cell_types, const int64_t *i64_values, const double *f64_values, const uint32_t *byte_offsets, const uint32_t *byte_lens, const uint8_t *bytes, size_t bytes_len, const uint8_t *present, char **err) { return api->velr_query_params_set_row_map_packed_columns_u8_u32(params, name, row_count, colnames, col_count, cell_types, i64_values, f64_values, byte_offsets, byte_lens, bytes, bytes_len, present, err); }
static velr_code velr_go_schema_version(velr_api *api, velr_db *db, int32_t *out, char **err) { return api->velr_schema_version(db, out, err); }
static velr_code velr_go_current_schema_version(velr_api *api, velr_db *db, int32_t *out, char **err) { return api->velr_current_schema_version(db, out, err); }
static velr_code velr_go_needs_migration(velr_api *api, velr_db *db, int *out, char **err) { return api->velr_needs_migration(db, out, err); }
static velr_code velr_go_migrate(velr_api *api, velr_db *db, velr_migration_report *out, char **err) { return api->velr_migrate(db, out, err); }
static velr_code velr_go_vacuum(velr_api *api, velr_db *db, char **err) { return api->velr_vacuum(db, err); }
static void velr_go_migration_report_clear(velr_api *api, velr_migration_report *report) { api->velr_migration_report_clear(report); }
static velr_code velr_go_register_vector_embedder(velr_api *api, velr_db *db, velr_strview name, uintptr_t user_data, char **err) {
	return api->velr_register_vector_embedder(db, name, velrGoVectorEmbedder, (void*)user_data, velrGoVectorEmbedderFree, err);
}
static int velr_go_has_query_control(const velr_api *api) {
	return api->velr_query_control_new &&
		api->velr_query_control_cancel &&
		api->velr_query_control_free &&
		api->velr_exec_start_with_control &&
		api->velr_exec_one_with_control &&
		api->velr_run_with_control &&
		api->velr_tx_exec_start_with_control &&
		api->velr_tx_run_with_control;
}
static velr_query_control* velr_go_query_control_new(velr_api *api, uint64_t timeout_ns) { return api->velr_query_control_new(timeout_ns); }
static void velr_go_query_control_cancel(velr_api *api, const velr_query_control *control) { api->velr_query_control_cancel(control); }
static void velr_go_query_control_free(velr_api *api, velr_query_control *control) { api->velr_query_control_free(control); }
static velr_code velr_go_exec_start_with_control(velr_api *api, velr_db *db, const char *cypher, const velr_query_options *opts, const velr_query_control *control, velr_stream **out, char **err) { return api->velr_exec_start_with_control(db, cypher, opts, control, out, err); }
static velr_code velr_go_exec_one_with_control(velr_api *api, velr_db *db, const char *cypher, const velr_query_options *opts, const velr_query_control *control, velr_table **out, char **err) { return api->velr_exec_one_with_control(db, cypher, opts, control, out, err); }
static velr_code velr_go_run_with_control(velr_api *api, velr_db *db, const char *cypher, const velr_query_options *opts, const velr_query_control *control, char **err) { return api->velr_run_with_control(db, cypher, opts, control, err); }
static velr_code velr_go_tx_exec_start_with_control(velr_api *api, velr_tx *db, const char *cypher, const velr_query_options *opts, const velr_query_control *control, velr_stream_tx **out, char **err) { return api->velr_tx_exec_start_with_control(db, cypher, opts, control, out, err); }
static velr_code velr_go_tx_run_with_control(velr_api *api, velr_tx *db, const char *cypher, const velr_query_options *opts, const velr_query_control *control, char **err) { return api->velr_tx_run_with_control(db, cypher, opts, control, err); }
static velr_code velr_go_exec_start(velr_api *api, velr_db *db, const char *cypher, velr_stream **out, char **err) { return api->velr_exec_start(db, cypher, out, err); }
static velr_code velr_go_exec_start_with_options(velr_api *api, velr_db *db, const char *cypher, const velr_query_options *opts, velr_stream **out, char **err) { return api->velr_exec_start_with_options(db, cypher, opts, out, err); }
static velr_code velr_go_run(velr_api *api, velr_db *db, const char *cypher, char **err) { return api->velr_run(db, cypher, err); }
static velr_code velr_go_run_with_options(velr_api *api, velr_db *db, const char *cypher, const velr_query_options *opts, char **err) { return api->velr_run_with_options(db, cypher, opts, err); }
static void velr_go_exec_close(velr_api *api, velr_stream *stream) { api->velr_exec_close(stream); }
static velr_code velr_go_stream_next_table(velr_api *api, velr_stream *stream, velr_table **out, int *has, char **err) { return api->velr_stream_next_table(stream, out, has, err); }
static velr_code velr_go_exec_one(velr_api *api, velr_db *db, const char *cypher, velr_table **out, char **err) { return api->velr_exec_one(db, cypher, out, err); }
static velr_code velr_go_exec_one_with_options(velr_api *api, velr_db *db, const char *cypher, const velr_query_options *opts, velr_table **out, char **err) { return api->velr_exec_one_with_options(db, cypher, opts, out, err); }
static void velr_go_table_close(velr_api *api, velr_table *table) { api->velr_table_close(table); }
static size_t velr_go_table_column_count(velr_api *api, velr_table *table) { return api->velr_table_column_count(table); }
static velr_code velr_go_table_column_name(velr_api *api, velr_table *table, size_t idx, const uint8_t **out, size_t *len) { return api->velr_table_column_name(table, idx, out, len); }
static velr_code velr_go_table_rows_open(velr_api *api, velr_table *table, velr_rows **out, char **err) { return api->velr_table_rows_open(table, out, err); }
static void velr_go_rows_close(velr_api *api, velr_rows *rows) { api->velr_rows_close(rows); }
static int velr_go_rows_next(velr_api *api, velr_rows *rows, velr_cell *buf, size_t buf_len, size_t *written, char **err) { return api->velr_rows_next(rows, buf, buf_len, written, err); }
static velr_code velr_go_table_ipc_file_malloc(velr_api *api, velr_table *table, uint8_t **out, size_t *len, char **err) { return api->velr_table_ipc_file_malloc(table, out, len, err); }
static velr_code velr_go_bind_arrow(velr_api *api, velr_db *db, const char *logical, const struct ArrowSchema* const* schemas, const struct ArrowArray* const* arrays, const velr_strview* colnames, size_t col_count, char **err) {
	return api->velr_bind_arrow(db, logical, schemas, arrays, colnames, col_count, err);
}
static velr_code velr_go_bind_arrow_ipc(velr_api *api, velr_db *db, const char *logical, const uint8_t *ptr, size_t len, char **err) { return api->velr_bind_arrow_ipc(db, logical, ptr, len, err); }
static velr_code velr_go_bind_arrow_chunks(velr_api *api, velr_db *db, const char *logical, const velr_arrow_chunks *cols, const velr_strview *colnames, size_t col_count, char **err) {
	return api->velr_bind_arrow_chunks(db, logical, cols, colnames, col_count, err);
}
static velr_code velr_go_tx_begin(velr_api *api, velr_db *db, velr_tx **out, char **err) { return api->velr_tx_begin(db, out, err); }
static velr_code velr_go_tx_commit(velr_api *api, velr_tx *tx, char **err) { return api->velr_tx_commit(tx, err); }
static velr_code velr_go_tx_rollback(velr_api *api, velr_tx *tx, char **err) { return api->velr_tx_rollback(tx, err); }
static void velr_go_tx_close(velr_api *api, velr_tx *tx) { api->velr_tx_close(tx); }
static velr_code velr_go_tx_exec_start(velr_api *api, velr_tx *tx, const char *cypher, velr_stream_tx **out, char **err) { return api->velr_tx_exec_start(tx, cypher, out, err); }
static velr_code velr_go_tx_exec_start_with_options(velr_api *api, velr_tx *tx, const char *cypher, const velr_query_options *opts, velr_stream_tx **out, char **err) { return api->velr_tx_exec_start_with_options(tx, cypher, opts, out, err); }
static velr_code velr_go_tx_run(velr_api *api, velr_tx *tx, const char *cypher, char **err) { return api->velr_tx_run(tx, cypher, err); }
static velr_code velr_go_tx_run_with_options(velr_api *api, velr_tx *tx, const char *cypher, const velr_query_options *opts, char **err) { return api->velr_tx_run_with_options(tx, cypher, opts, err); }
static velr_code velr_go_stream_tx_next_table(velr_api *api, velr_stream_tx *stream, velr_table **out, int *has, char **err) { return api->velr_stream_tx_next_table(stream, out, has, err); }
static void velr_go_exec_tx_close(velr_api *api, velr_stream_tx *stream) { api->velr_exec_tx_close(stream); }
static velr_code velr_go_tx_savepoint(velr_api *api, velr_tx *tx, velr_sp **out, char **err) { return api->velr_tx_savepoint(tx, out, err); }
static velr_code velr_go_tx_savepoint_named(velr_api *api, velr_tx *tx, const char *name, velr_sp **out, char **err) { return api->velr_tx_savepoint_named(tx, name, out, err); }
static velr_code velr_go_tx_rollback_to(velr_api *api, velr_tx *tx, const char *name, char **err) { return api->velr_tx_rollback_to(tx, name, err); }
static velr_code velr_go_sp_release(velr_api *api, velr_sp *sp, char **err) { return api->velr_sp_release(sp, err); }
static velr_code velr_go_sp_rollback(velr_api *api, velr_sp *sp, char **err) { return api->velr_sp_rollback(sp, err); }
static void velr_go_sp_close(velr_api *api, velr_sp *sp) { api->velr_sp_close(sp); }
static velr_code velr_go_tx_bind_arrow(velr_api *api, velr_tx *tx, const char *logical, const struct ArrowSchema* const* schemas, const struct ArrowArray* const* arrays, const velr_strview* colnames, size_t col_count, char **err) {
	return api->velr_tx_bind_arrow(tx, logical, schemas, arrays, colnames, col_count, err);
}
static velr_code velr_go_tx_bind_arrow_ipc(velr_api *api, velr_tx *tx, const char *logical, const uint8_t *ptr, size_t len, char **err) { return api->velr_tx_bind_arrow_ipc(tx, logical, ptr, len, err); }
static velr_code velr_go_tx_bind_arrow_chunks(velr_api *api, velr_tx *tx, const char *logical, const velr_arrow_chunks *cols, const velr_strview *colnames, size_t col_count, char **err) {
	return api->velr_tx_bind_arrow_chunks(tx, logical, cols, colnames, col_count, err);
}
static velr_code velr_go_explain(velr_api *api, velr_db *db, const char *cypher, velr_explain_trace **out, char **err) { return api->velr_explain(db, cypher, out, err); }
static int velr_go_has_explain_with_params(const velr_api *api) { return api->velr_explain_with_params != NULL; }
static velr_code velr_go_explain_with_params(velr_api *api, velr_db *db, const char *cypher, const velr_query_params *params, velr_explain_trace **out, char **err) { return api->velr_explain_with_params(db, cypher, params, out, err); }
static velr_code velr_go_explain_analyze(velr_api *api, velr_db *db, const char *cypher, velr_explain_trace **out, char **err) { return api->velr_explain_analyze(db, cypher, out, err); }
static velr_code velr_go_tx_explain(velr_api *api, velr_tx *tx, const char *cypher, velr_explain_trace **out, char **err) { return api->velr_tx_explain(tx, cypher, out, err); }
static velr_code velr_go_tx_explain_analyze(velr_api *api, velr_tx *tx, const char *cypher, velr_explain_trace **out, char **err) { return api->velr_tx_explain_analyze(tx, cypher, out, err); }
static void velr_go_explain_trace_close(velr_api *api, velr_explain_trace *trace) { api->velr_explain_trace_close(trace); }
static size_t velr_go_explain_trace_plan_count(velr_api *api, velr_explain_trace *trace) { return api->velr_explain_trace_plan_count(trace); }
static velr_code velr_go_explain_trace_plan_meta(velr_api *api, velr_explain_trace *trace, size_t idx, velr_explain_plan_meta *out) { return api->velr_explain_trace_plan_meta(trace, idx, out); }
static size_t velr_go_explain_trace_step_count(velr_api *api, velr_explain_trace *trace, size_t plan_idx) { return api->velr_explain_trace_step_count(trace, plan_idx); }
static velr_code velr_go_explain_trace_step_meta(velr_api *api, velr_explain_trace *trace, size_t plan_idx, size_t step_idx, velr_explain_step_meta *out) { return api->velr_explain_trace_step_meta(trace, plan_idx, step_idx, out); }
static size_t velr_go_explain_trace_statement_count(velr_api *api, velr_explain_trace *trace, size_t plan_idx, size_t step_idx) { return api->velr_explain_trace_statement_count(trace, plan_idx, step_idx); }
static velr_code velr_go_explain_trace_statement_meta(velr_api *api, velr_explain_trace *trace, size_t plan_idx, size_t step_idx, size_t stmt_idx, velr_explain_stmt_meta *out) { return api->velr_explain_trace_statement_meta(trace, plan_idx, step_idx, stmt_idx, out); }
static size_t velr_go_explain_trace_sqlite_plan_count(velr_api *api, velr_explain_trace *trace, size_t plan_idx, size_t step_idx, size_t stmt_idx) { return api->velr_explain_trace_sqlite_plan_count(trace, plan_idx, step_idx, stmt_idx); }
static velr_code velr_go_explain_trace_sqlite_plan_detail(velr_api *api, velr_explain_trace *trace, size_t plan_idx, size_t step_idx, size_t stmt_idx, size_t detail_idx, velr_strview *out) { return api->velr_explain_trace_sqlite_plan_detail(trace, plan_idx, step_idx, stmt_idx, detail_idx, out); }
static velr_code velr_go_explain_trace_compact_len(velr_api *api, velr_explain_trace *trace, size_t *out_len, char **err) { return api->velr_explain_trace_compact_len(trace, out_len, err); }
static velr_code velr_go_explain_trace_compact_write(velr_api *api, velr_explain_trace *trace, uint8_t *dst, size_t dst_len, size_t *written, char **err) { return api->velr_explain_trace_compact_write(trace, dst, dst_len, written, err); }
static velr_code velr_go_explain_trace_compact_malloc(velr_api *api, velr_explain_trace *trace, uint8_t **out, size_t *len, char **err) { return api->velr_explain_trace_compact_malloc(trace, out, len, err); }
*/
import "C"

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"runtime/cgo"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"
)

const (
	errArg       = int(C.VELR_GO_EARG)
	errUTF       = int(C.VELR_GO_EUTF)
	errState     = int(C.VELR_GO_ESTATE)
	errErr       = int(C.VELR_GO_EERR)
	errCancelled = int(C.VELR_GO_ECANCELLED)
	errDeadline  = int(C.VELR_GO_EDEADLINE)
)

type nativeRuntime struct {
	api  *C.velr_api
	path string
}

var globalRuntime struct {
	once sync.Once
	rt   *nativeRuntime
	err  error
}

func runtimeAPI() (*nativeRuntime, error) {
	globalRuntime.once.Do(func() {
		path, err := resolveRuntimePath()
		if err != nil {
			globalRuntime.err = err
			return
		}

		cpath, free, err := cString(path, "runtime path")
		if err != nil {
			globalRuntime.err = err
			return
		}
		defer free()

		// Keep the function table in C memory for the process-wide runtime's
		// lifetime, so cgo does not rescan its pointer fields on every call.
		api := (*C.velr_api)(C.calloc(1, C.size_t(unsafe.Sizeof(C.velr_api{}))))
		if api == nil {
			globalRuntime.err = errors.New("allocate Velr native API table")
			return
		}
		rt := &nativeRuntime{path: path, api: api}
		if C.velr_go_api_load(rt.api, cpath) != 0 {
			globalRuntime.err = errors.New(C.GoString(C.velr_go_api_error(rt.api)))
			C.velr_go_close_library(rt.api.handle)
			C.free(unsafe.Pointer(rt.api))
			return
		}
		globalRuntime.rt = rt
	})
	return globalRuntime.rt, globalRuntime.err
}

func resolveRuntimePath() (string, error) {
	for _, env := range []string{"VELR_RUNTIME_PATH", "VELR_NATIVE_LIBRARY", "VELR_LIB"} {
		if value := os.Getenv(env); value != "" {
			abs, err := filepath.Abs(value)
			if err != nil {
				return "", err
			}
			if _, err := os.Stat(abs); err != nil {
				return "", fmt.Errorf("%s points to an unavailable Velr runtime: %w", env, err)
			}
			return abs, nil
		}
	}

	path, bundledErr := resolveBundledRuntime()
	if path != "" {
		return path, nil
	}

	if path := resolveLocalRuntime(); path != "" {
		return path, nil
	}
	if bundledErr != nil {
		return "", bundledErr
	}

	return "", fmt.Errorf(
		"unable to locate the bundled Velr native runtime for %s/%s; reinstall the Velr Go driver or set VELR_RUNTIME_PATH",
		runtime.GOOS,
		runtime.GOARCH,
	)
}

type runtimePlatform struct {
	packageDir string
	rustDir    string
	names      []string
}

func currentRuntimePlatform() (runtimePlatform, bool) {
	switch {
	case runtime.GOOS == "darwin" && runtime.GOARCH == "arm64":
		return runtimePlatform{
			packageDir: "darwin-arm64",
			rustDir:    "macos-aarch64",
			names:      []string{"libvelrc.dylib", "velrc.dylib"},
		}, true
	case runtime.GOOS == "darwin" && runtime.GOARCH == "amd64":
		return runtimePlatform{
			packageDir: "darwin-x64",
			rustDir:    "macos-x86_64",
			names:      []string{"libvelrc.dylib", "velrc.dylib"},
		}, true
	case runtime.GOOS == "linux" && runtime.GOARCH == "amd64":
		return runtimePlatform{
			packageDir: "linux-x64-gnu",
			rustDir:    "linux-x86_64",
			names:      []string{"libvelrc.so", "velrc.so"},
		}, true
	case runtime.GOOS == "linux" && runtime.GOARCH == "arm64":
		return runtimePlatform{
			packageDir: "linux-arm64-gnu",
			rustDir:    "linux-aarch64",
			names:      []string{"libvelrc.so", "velrc.so"},
		}, true
	case runtime.GOOS == "windows" && runtime.GOARCH == "amd64":
		return runtimePlatform{
			packageDir: "win32-x64-msvc",
			rustDir:    "windows-x86_64",
			names:      []string{"velrc.dll"},
		}, true
	default:
		return runtimePlatform{}, false
	}
}

func materializeRuntime(runtimeBytes []byte, filename string) (string, error) {
	base, err := runtimeCacheDir()
	if err != nil {
		return "", err
	}
	path, err := materializeRuntimeInCacheDir(runtimeBytes, filename, base)
	if err != nil {
		return "", runtimeCacheError(base, err)
	}
	return path, nil
}

func runtimeCacheError(base string, err error) error {
	return fmt.Errorf("extract bundled Velr runtime to %q: %w; set VELR_CACHE_DIR to a writable directory or VELR_RUNTIME_PATH to an existing native library", base, err)
}

func runtimeCacheDir() (string, error) {
	if base := os.Getenv("VELR_CACHE_DIR"); base != "" {
		return base, nil
	}
	base, err := os.UserCacheDir()
	if err != nil || base == "" {
		// A shared, predictable directory under os.TempDir can be precreated by
		// another user. MkdirTemp creates a private directory with mode 0700.
		base, err = os.MkdirTemp("", "velr-go-runtime-")
		if err != nil {
			return "", fmt.Errorf("create private Velr runtime cache: %w; set VELR_CACHE_DIR to a writable private directory", err)
		}
	}
	return base, nil
}

func runtimeCachePath(base, filename string, sum [sha256.Size]byte) string {
	hash := hex.EncodeToString(sum[:])
	return filepath.Join(base, "velr", "go-runtime", runtime.GOOS+"-"+runtime.GOARCH+"-"+hash, filename)
}

func materializeRuntimeInCacheDir(runtimeBytes []byte, filename string, base string) (string, error) {
	sum := sha256.Sum256(runtimeBytes)
	return materializeRuntimeWithDigestInCacheDir(runtimeBytes, filename, base, sum)
}

func materializeRuntimeWithDigestInCacheDir(runtimeBytes []byte, filename, base string, sum [sha256.Size]byte) (string, error) {
	path := runtimeCachePath(base, filename, sum)
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	if runtimeFileMatches(path, sum) {
		return path, nil
	}

	tmp, err := os.CreateTemp(dir, filename+".tmp-*")
	if err != nil {
		return "", err
	}
	tmpName := tmp.Name()
	_, writeErr := tmp.Write(runtimeBytes)
	syncErr := tmp.Sync()
	closeErr := tmp.Close()
	if writeErr != nil {
		_ = os.Remove(tmpName)
		return "", writeErr
	}
	if syncErr != nil {
		_ = os.Remove(tmpName)
		return "", syncErr
	}
	if closeErr != nil {
		_ = os.Remove(tmpName)
		return "", closeErr
	}
	if err := os.Chmod(tmpName, 0o755); err != nil {
		_ = os.Remove(tmpName)
		return "", err
	}
	if runtimeFileMatches(path, sum) {
		_ = os.Remove(tmpName)
		return path, nil
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		if runtimeFileMatches(path, sum) {
			return path, nil
		}
		return "", err
	}
	if !runtimeFileMatches(path, sum) {
		return "", fmt.Errorf("materialized Velr runtime %s failed content verification", path)
	}
	return path, nil
}

func runtimeFileMatches(path string, expected [sha256.Size]byte) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()

	hash := sha256.New()
	_, err = io.Copy(hash, file)
	return err == nil && bytes.Equal(hash.Sum(nil), expected[:])
}

func resolveLocalRuntime() string {
	platform, ok := currentRuntimePlatform()
	if !ok {
		return ""
	}

	_, file, _, ok := runtime.Caller(0)
	var packageRoot string
	if ok {
		packageRoot = filepath.Dir(file)
		for _, path := range packageRuntimeCandidates(packageRoot, platform) {
			if fileExists(path) {
				return path
			}
		}
	}

	for _, start := range []string{packageRoot, "."} {
		if start == "" {
			continue
		}
		if repoRoot := findRepoRoot(start); repoRoot != "" {
			for _, path := range monorepoRuntimeCandidates(repoRoot, platform) {
				if fileExists(path) {
					return path
				}
			}
		}
	}

	return ""
}

func packageRuntimeCandidates(root string, platform runtimePlatform) []string {
	var candidates []string
	for _, name := range platform.names {
		candidates = append(candidates,
			filepath.Join(root, "runtime", platform.packageDir, "prebuilt", name),
			filepath.Join(root, "vendor", name),
			filepath.Join(root, "_vendor", name),
			filepath.Join(root, "prebuilt", name),
			filepath.Join(root, name),
		)
	}
	return candidates
}

func monorepoRuntimeCandidates(root string, platform runtimePlatform) []string {
	var candidates []string
	runtimeRoots := []string{
		filepath.Join(root, "rust", "velr-rust-driver", "runtime", platform.rustDir, "prebuilt"),
		filepath.Join(root, "rust", "target", "release"),
		filepath.Join(root, "rust", "target", "debug"),
		filepath.Join(root, "target", "release"),
		filepath.Join(root, "target", "debug"),
	}
	for _, runtimeRoot := range runtimeRoots {
		for _, name := range platform.names {
			candidates = append(candidates, filepath.Join(runtimeRoot, name))
		}
	}
	return candidates
}

func findRepoRoot(start string) string {
	current, err := filepath.Abs(start)
	if err != nil {
		return ""
	}
	for {
		if fileExists(filepath.Join(current, "Cargo.toml")) &&
			fileExists(filepath.Join(current, "rust", "velr-ffi", "Cargo.toml")) {
			return current
		}
		parent := filepath.Dir(current)
		if parent == current {
			return ""
		}
		current = parent
	}
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func cString(value, what string) (*C.char, func(), error) {
	if strings.IndexByte(value, 0) >= 0 {
		return nil, nil, argumentErrorf("%s contains NUL byte", what)
	}
	p := C.CString(value)
	return p, func() { C.free(unsafe.Pointer(p)) }, nil
}

func strviewFromBytes(bytes []byte) (C.velr_strview, func()) {
	if len(bytes) == 0 {
		return C.velr_strview{}, func() {}
	}
	p := C.CBytes(bytes)
	return C.velr_strview{
			ptr: (*C.uint8_t)(p),
			len: C.size_t(len(bytes)),
		}, func() {
			C.free(p)
		}
}

func strviewFromString(value string) (C.velr_strview, func(), error) {
	if strings.IndexByte(value, 0) >= 0 {
		return C.velr_strview{}, nil, argumentErrorf("string contains NUL byte")
	}
	view, free := strviewFromBytes([]byte(value))
	return view, free, nil
}

func (rt *nativeRuntime) takeErr(p *C.char) string {
	if p == nil {
		return ""
	}
	msg := C.GoString(p)
	C.velr_go_string_free(rt.api, p)
	return msg
}

func (rt *nativeRuntime) rcToErr(rc C.velr_code, errPtr *C.char) error {
	code := int(rc)
	if code == int(C.VELR_GO_OK) {
		if errPtr != nil {
			C.velr_go_string_free(rt.api, errPtr)
		}
		return nil
	}
	var details string
	if errPtr != nil {
		if metadata := C.velr_go_error_details_json(rt.api, errPtr); metadata != nil {
			details = C.GoString(metadata)
			C.velr_go_string_free(rt.api, metadata)
		}
	}
	return newRuntimeError(code, rt.takeErr(errPtr), details)
}

// nativeQueryControl keeps context cancellation active for all live result
// handles. The native stream and tables own their own copies of the control.
type nativeQueryControl struct {
	rt   *nativeRuntime
	ptr  *C.velr_query_control
	ctx  context.Context
	refs atomic.Int32
	stop func() bool
	done chan struct{}
}

func (rt *nativeRuntime) newQueryControl(ctx context.Context) (*nativeQueryControl, error) {
	if ctx == nil {
		return nil, newError(errArg, "query context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return nil, contextError(err)
	}
	deadline, hasDeadline := ctx.Deadline()
	if ctx.Done() == nil && !hasDeadline {
		return nil, nil
	}
	if !rt.supportsQueryControl() {
		return nil, newError(errState, "loaded Velr runtime does not support query cancellation")
	}
	var timeout C.uint64_t
	if hasDeadline {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return nil, contextError(context.DeadlineExceeded)
		}
		timeout = C.uint64_t(remaining.Nanoseconds())
	}
	ptr := C.velr_go_query_control_new(rt.api, timeout)
	if ptr == nil {
		return nil, newError(errErr, "could not create query cancellation control")
	}
	done := make(chan struct{})
	control := &nativeQueryControl{rt: rt, ptr: ptr, ctx: ctx, done: done}
	control.refs.Store(1)
	control.stop = context.AfterFunc(ctx, func() {
		// The engine enforces the deadline and reports it distinctly. A
		// context canceled before its deadline sends a manual cancellation.
		if ctx.Err() == context.Canceled {
			C.velr_go_query_control_cancel(rt.api, ptr)
		}
		close(done)
	})
	return control, nil
}

func (rt *nativeRuntime) supportsQueryControl() bool {
	return C.velr_go_has_query_control(rt.api) != 0
}

// Observe a manual cancellation even when the context callback has not yet run.
// Deadline errors are reported separately by the engine's deadline.
func (c *nativeQueryControl) signal() {
	if c != nil && c.ctx.Err() == context.Canceled {
		C.velr_go_query_control_cancel(c.rt.api, c.ptr)
	}
}

func (c *nativeQueryControl) context() context.Context {
	if c == nil {
		return context.Background()
	}
	return c.ctx
}

func (c *nativeQueryControl) retain() *nativeQueryControl {
	if c != nil {
		c.refs.Add(1)
	}
	return c
}

func (c *nativeQueryControl) release() {
	if c == nil || c.refs.Add(-1) != 0 {
		return
	}
	if !c.stop() {
		<-c.done
	}
	C.velr_go_query_control_free(c.rt.api, c.ptr)
}

func (rt *nativeRuntime) copyOwnedBytes(ptr *C.uint8_t, length C.size_t, what string) ([]byte, error) {
	n := int(length)
	if length > C.size_t(^uint(0)>>1) {
		if ptr != nil {
			C.velr_go_free(rt.api, ptr, length)
		}
		return nil, fmt.Errorf("%s is too large", what)
	}
	if ptr == nil {
		if n == 0 {
			return nil, nil
		}
		return nil, fmt.Errorf("%s returned null pointer with non-zero length", what)
	}
	defer C.velr_go_free(rt.api, ptr, length)
	data := unsafe.Slice((*byte)(unsafe.Pointer(ptr)), n)
	out := make([]byte, n)
	copy(out, data)
	return out, nil
}

func strviewToString(v C.velr_strview, what string) (string, error) {
	if v.len == 0 {
		return "", nil
	}
	if v.ptr == nil {
		return "", fmt.Errorf("%s is null with non-zero length", what)
	}
	if v.len > C.size_t(^uint(0)>>1) {
		return "", fmt.Errorf("%s is too large", what)
	}
	data := unsafe.Slice((*byte)(unsafe.Pointer(v.ptr)), int(v.len))
	return string(data), nil
}

func optStrviewToString(v C.velr_strview, what string) (string, bool, error) {
	if v.ptr == nil && v.len == 0 {
		return "", false, nil
	}
	s, err := strviewToString(v, what)
	return s, true, err
}

// Params is a map of named Cypher parameters.
//
// Query text references parameters as $name; map keys omit the leading $.
// Values accept nil, bool, integers fitting int64, finite floats, NaN, strings,
// json.RawMessage, nested lists/arrays, and maps with string keys. Structs must
// be converted to maps or json.RawMessage. Invalid values return an error.
type Params map[string]any

// QueryOptions configures query execution. Query methods accept at most one
// QueryOptions value. Use WithParams and WithMaxResultRows to combine settings.
type QueryOptions struct {
	// HasMaxResultRows reports whether MaxResultRows should be applied.
	HasMaxResultRows bool

	// MaxResultRows caps emitted rows per table when HasMaxResultRows is true.
	// It must be non-negative. Zero preserves columns without rows. A row cap
	// does not cap execution time or replace an existing Cypher LIMIT.
	MaxResultRows int

	// Params contains named Cypher parameters for this query.
	Params Params
}

// WithParams creates QueryOptions with named query parameters.
func WithParams(params Params) QueryOptions {
	return QueryOptions{Params: params}
}

// MaxResultRows creates options with a per-table row cap. n must be
// non-negative; invalid values fail when executing the query. Zero preserves
// column metadata without rows. The cap does not bound execution time.
func MaxResultRows(n int) QueryOptions {
	return QueryOptions{HasMaxResultRows: true, MaxResultRows: n}
}

// WithParams returns a copy of opts with named query parameters set.
func (opts QueryOptions) WithParams(params Params) QueryOptions {
	opts.Params = params
	return opts
}

// WithMaxResultRows returns a copy of opts with a row cap set.
func (opts QueryOptions) WithMaxResultRows(n int) QueryOptions {
	opts.HasMaxResultRows = true
	opts.MaxResultRows = n
	return opts
}

// WithParam returns opts with one parameter set. The Params map is shared
// with the original options when it was already non-nil; clone it before
// calling if other code must retain the previous parameter values.
func (opts QueryOptions) WithParam(name string, value any) QueryOptions {
	if opts.Params == nil {
		opts.Params = Params{}
	}
	opts.Params[name] = value
	return opts
}

type rawQueryOptions struct {
	raw    C.velr_query_options
	params *C.velr_query_params
	rt     *nativeRuntime
}

func (q *rawQueryOptions) close() {
	if q != nil && q.params != nil {
		C.velr_go_query_params_free(q.rt.api, q.params)
		q.params = nil
	}
}

func (rt *nativeRuntime) makeQueryOptions(opts QueryOptions, cypher string) (*rawQueryOptions, error) {
	if opts.HasMaxResultRows && opts.MaxResultRows < 0 {
		return nil, argumentErrorf("max result rows cannot be negative")
	}

	raw := &rawQueryOptions{rt: rt}
	raw.raw.has_max_result_rows = 0
	if opts.HasMaxResultRows {
		raw.raw.has_max_result_rows = 1
		raw.raw.max_result_rows = C.size_t(opts.MaxResultRows)
	}

	if len(opts.Params) == 0 {
		return raw, nil
	}

	rowMapHints, err := rt.rowMapColumnHintsForCypher(cypher, opts.Params)
	if err != nil {
		return nil, argumentError(err)
	}

	params := C.velr_go_query_params_new(rt.api)
	if params == nil {
		return nil, newError(errErr, "velr_query_params_new returned null")
	}
	raw.params = params
	raw.raw.params = params

	for name, value := range opts.Params {
		columns, hasColumns := rowMapHints[name]
		if err := rt.setParam(params, name, value, columns, hasColumns); err != nil {
			raw.close()
			return nil, argumentError(err)
		}
	}
	return raw, nil
}

func validateQueryParamName(name string) error {
	if name == "" {
		return argumentErrorf("query parameter name cannot be empty")
	}
	if strings.HasPrefix(name, "$") {
		return argumentErrorf("query parameter name should not include the leading '$'")
	}
	return nil
}

func (rt *nativeRuntime) setParam(params *C.velr_query_params, name string, value any, rowMapColumns []string, hasRowMapColumns bool) error {
	if err := validateQueryParamName(name); err != nil {
		return err
	}

	nameView, freeName, err := strviewFromString(name)
	if err != nil {
		return fmt.Errorf("query parameter name %q: %w", name, err)
	}
	defer freeName()

	var errPtr *C.char
	switch v := value.(type) {
	case nil:
		return rt.rcToErr(C.velr_go_query_params_set_null(rt.api, params, nameView, &errPtr), errPtr)
	case bool:
		b := 0
		if v {
			b = 1
		}
		return rt.rcToErr(C.velr_go_query_params_set_bool(rt.api, params, nameView, C.int(b), &errPtr), errPtr)
	case int:
		return rt.rcToErr(C.velr_go_query_params_set_i64(rt.api, params, nameView, C.int64_t(v), &errPtr), errPtr)
	case int8:
		return rt.rcToErr(C.velr_go_query_params_set_i64(rt.api, params, nameView, C.int64_t(v), &errPtr), errPtr)
	case int16:
		return rt.rcToErr(C.velr_go_query_params_set_i64(rt.api, params, nameView, C.int64_t(v), &errPtr), errPtr)
	case int32:
		return rt.rcToErr(C.velr_go_query_params_set_i64(rt.api, params, nameView, C.int64_t(v), &errPtr), errPtr)
	case int64:
		return rt.rcToErr(C.velr_go_query_params_set_i64(rt.api, params, nameView, C.int64_t(v), &errPtr), errPtr)
	case uint:
		if uint64(v) > math.MaxInt64 {
			return fmt.Errorf("query parameter %q overflows int64", name)
		}
		return rt.rcToErr(C.velr_go_query_params_set_i64(rt.api, params, nameView, C.int64_t(v), &errPtr), errPtr)
	case uint8:
		return rt.rcToErr(C.velr_go_query_params_set_i64(rt.api, params, nameView, C.int64_t(v), &errPtr), errPtr)
	case uint16:
		return rt.rcToErr(C.velr_go_query_params_set_i64(rt.api, params, nameView, C.int64_t(v), &errPtr), errPtr)
	case uint32:
		return rt.rcToErr(C.velr_go_query_params_set_i64(rt.api, params, nameView, C.int64_t(v), &errPtr), errPtr)
	case uint64:
		if v > math.MaxInt64 {
			return fmt.Errorf("query parameter %q overflows int64", name)
		}
		return rt.rcToErr(C.velr_go_query_params_set_i64(rt.api, params, nameView, C.int64_t(v), &errPtr), errPtr)
	case float32:
		f := float64(v)
		if math.IsInf(f, 0) {
			return fmt.Errorf("query parameter %q cannot be infinite", name)
		}
		return rt.rcToErr(C.velr_go_query_params_set_f64(rt.api, params, nameView, C.double(f), &errPtr), errPtr)
	case float64:
		if math.IsInf(v, 0) {
			return fmt.Errorf("query parameter %q cannot be infinite", name)
		}
		return rt.rcToErr(C.velr_go_query_params_set_f64(rt.api, params, nameView, C.double(v), &errPtr), errPtr)
	case string:
		valueView, freeValue, err := strviewFromString(v)
		if err != nil {
			return fmt.Errorf("query parameter %q: %w", name, err)
		}
		defer freeValue()
		return rt.rcToErr(C.velr_go_query_params_set_text(rt.api, params, nameView, valueView, &errPtr), errPtr)
	case json.RawMessage:
		if !json.Valid(v) {
			return fmt.Errorf("query parameter %q contains invalid JSON", name)
		}
		valueView, freeValue := strviewFromBytes([]byte(v))
		defer freeValue()
		return rt.rcToErr(C.velr_go_query_params_set_json(rt.api, params, nameView, valueView, &errPtr), errPtr)
	default:
		if rows, ok, err := rowMapsFromValue(value, hasRowMapColumns); err != nil {
			return err
		} else if ok && (hasRowMapColumns || len(rows) > 0) {
			return rt.setParamRowMaps(params, nameView, name, rows, rowMapColumns, hasRowMapColumns)
		}

		bytes, err := queryParamJSON(value, name)
		if err != nil {
			return err
		}
		valueView, freeValue := strviewFromBytes(bytes)
		defer freeValue()
		return rt.rcToErr(C.velr_go_query_params_set_json(rt.api, params, nameView, valueView, &errPtr), errPtr)
	}
}

const rowMapRequiredColumnsCacheMax = 256

var rowMapRequiredColumnsCache = struct {
	sync.Mutex
	values map[string][]string
}{
	values: map[string][]string{},
}

func (rt *nativeRuntime) rowMapColumnHintsForCypher(cypher string, params Params) (map[string][]string, error) {
	var hints map[string][]string
	for name, value := range params {
		if err := validateQueryParamName(name); err != nil {
			return nil, err
		}
		if _, ok, err := rowMapsFromValue(value, true); err != nil {
			return nil, err
		} else if !ok {
			continue
		}
		columns, err := rt.queryParamRowMapRequiredColumns(cypher, name)
		if err != nil {
			return nil, err
		}
		if columns == nil {
			continue
		}
		if hints == nil {
			hints = map[string][]string{}
		}
		hints[name] = columns
	}
	return hints, nil
}

func (rt *nativeRuntime) queryParamRowMapRequiredColumns(cypher, paramName string) ([]string, error) {
	cacheKey := paramName + "\x00" + cypher
	rowMapRequiredColumnsCache.Lock()
	if columns, ok := rowMapRequiredColumnsCache.values[cacheKey]; ok {
		rowMapRequiredColumnsCache.Unlock()
		return columns, nil
	}
	rowMapRequiredColumnsCache.Unlock()

	cypherView, freeCypher, err := strviewFromString(cypher)
	if err != nil {
		return nil, fmt.Errorf("openCypher: %w", err)
	}
	defer freeCypher()
	paramNameView, freeName, err := strviewFromString(paramName)
	if err != nil {
		return nil, fmt.Errorf("query parameter name %q: %w", paramName, err)
	}
	defer freeName()

	var outJSON *C.char
	var errPtr *C.char
	if err := rt.rcToErr(C.velr_go_query_param_row_map_required_columns(rt.api, cypherView, paramNameView, &outJSON, &errPtr), errPtr); err != nil {
		return nil, err
	}

	var columns []string
	if outJSON != nil {
		defer C.velr_go_string_free(rt.api, outJSON)
		if err := json.Unmarshal([]byte(C.GoString(outJSON)), &columns); err != nil {
			return nil, fmt.Errorf("row-map required columns did not decode: %w", err)
		}
	}

	rowMapRequiredColumnsCache.Lock()
	rowMapRequiredColumnsCache.values[cacheKey] = columns
	if len(rowMapRequiredColumnsCache.values) > rowMapRequiredColumnsCacheMax {
		for key := range rowMapRequiredColumnsCache.values {
			delete(rowMapRequiredColumnsCache.values, key)
			break
		}
	}
	rowMapRequiredColumnsCache.Unlock()
	return columns, nil
}

func rowMapsFromValue(value any, allowEmpty bool) ([]map[string]any, bool, error) {
	rv := reflect.ValueOf(value)
	for rv.IsValid() && (rv.Kind() == reflect.Interface || rv.Kind() == reflect.Pointer) {
		if rv.IsNil() {
			return nil, false, nil
		}
		rv = rv.Elem()
	}
	if !rv.IsValid() || (rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array) {
		return nil, false, nil
	}
	if rv.Kind() == reflect.Slice && rv.IsNil() {
		return nil, false, nil
	}
	if rv.Type().Elem().Kind() == reflect.Uint8 {
		return nil, false, nil
	}
	if rv.Len() == 0 {
		if allowEmpty && rowMapElementMayBeMap(rv.Type().Elem()) {
			return []map[string]any{}, true, nil
		}
		return nil, false, nil
	}

	rows := make([]map[string]any, 0, rv.Len())
	for i := 0; i < rv.Len(); i++ {
		row, ok, err := rowMapFromValue(rv.Index(i))
		if err != nil || !ok {
			return nil, ok, err
		}
		rows = append(rows, row)
	}
	return rows, true, nil
}

func rowMapElementMayBeMap(t reflect.Type) bool {
	for t.Kind() == reflect.Interface || t.Kind() == reflect.Pointer {
		if t.Kind() == reflect.Interface {
			return true
		}
		t = t.Elem()
	}
	return t.Kind() == reflect.Map
}

func rowMapFromValue(rv reflect.Value) (map[string]any, bool, error) {
	for rv.IsValid() && (rv.Kind() == reflect.Interface || rv.Kind() == reflect.Pointer) {
		if rv.IsNil() {
			return nil, false, nil
		}
		rv = rv.Elem()
	}
	if !rv.IsValid() || rv.Kind() != reflect.Map {
		return nil, false, nil
	}
	if rv.IsNil() {
		return nil, false, nil
	}
	if rv.Type().Key().Kind() != reflect.String {
		return nil, false, fmt.Errorf("query parameter row-map keys must be strings")
	}

	row := make(map[string]any, rv.Len())
	iter := rv.MapRange()
	for iter.Next() {
		row[iter.Key().String()] = iter.Value().Interface()
	}
	return row, true, nil
}

func (rt *nativeRuntime) setParamRowMaps(params *C.velr_query_params, nameView C.velr_strview, name string, rows []map[string]any, projectedColumns []string, hasProjectedColumns bool) error {
	if hasProjectedColumns {
		return rt.setParamRowMapColumnsPacked(params, nameView, name, rows, projectedColumns, true)
	}
	if columns, ok := denseRowMapColumns(rows); ok {
		return rt.setParamRowMapColumnsPacked(params, nameView, name, rows, columns, false)
	}
	columns := unionRowMapColumns(rows)
	return rt.setParamRowMapColumnsPacked(params, nameView, name, rows, columns, true)
}

func denseRowMapColumns(rows []map[string]any) ([]string, bool) {
	if len(rows) == 0 {
		return []string{}, true
	}
	columns := sortedRowKeys(rows[0])
	columnSet := stringSet(columns)
	for _, row := range rows {
		if len(row) != len(columns) {
			return nil, false
		}
		for key := range row {
			if _, ok := columnSet[key]; !ok {
				return nil, false
			}
		}
	}
	return columns, true
}

func unionRowMapColumns(rows []map[string]any) []string {
	var columns []string
	seen := map[string]struct{}{}
	for _, row := range rows {
		for _, key := range sortedRowKeys(row) {
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			columns = append(columns, key)
		}
	}
	return columns
}

func sortedRowKeys(row map[string]any) []string {
	keys := make([]string, 0, len(row))
	for key := range row {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func stringSet(values []string) map[string]struct{} {
	out := make(map[string]struct{}, len(values))
	for _, value := range values {
		out[value] = struct{}{}
	}
	return out
}

func (rt *nativeRuntime) setParamRowMapColumnsPacked(params *C.velr_query_params, nameView C.velr_strview, name string, rows []map[string]any, columns []string, preserveMissing bool) error {
	colViews, freeCols, err := strviewsFromStrings(columns)
	if err != nil {
		return err
	}
	defer freeAll(freeCols)

	totalCells := len(rows) * len(columns)
	cellTypes := make([]C.uint8_t, totalCells)
	i64Values := make([]C.int64_t, totalCells)
	f64Values := make([]C.double, totalCells)
	byteOffsets := make([]C.uint32_t, totalCells)
	byteLens := make([]C.uint32_t, totalCells)
	var present []C.uint8_t
	if preserveMissing && totalCells > 0 {
		present = make([]C.uint8_t, totalCells)
	}
	bytes := make([]byte, 0, min(max(totalCells*32, 1024), 1024*1024))
	columnSet := stringSet(columns)

	for rowIndex, row := range rows {
		if !preserveMissing && (len(row) != len(columns) || !rowHasColumns(row, columnSet)) {
			return fmt.Errorf("query parameter %q row %d does not match row-map columns", name, rowIndex)
		}
		for columnIndex, column := range columns {
			cellIndex := rowIndex*len(columns) + columnIndex
			value, ok := row[column]
			if !ok {
				if preserveMissing {
					cellTypes[cellIndex] = C.uint8_t(C.VELR_GO_NULL)
					continue
				}
				return fmt.Errorf("query parameter %q row %d is missing column %q", name, rowIndex, column)
			}
			if len(present) > 0 {
				present[cellIndex] = 1
			}
			if err := writePackedQueryParamCell(value, "$"+name+"."+column, cellIndex, cellTypes, i64Values, f64Values, byteOffsets, byteLens, &bytes); err != nil {
				return err
			}
		}
	}

	var errPtr *C.char
	err = rt.rcToErr(C.velr_go_query_params_set_row_map_packed_columns_u8_u32(
		rt.api,
		params,
		nameView,
		C.size_t(len(rows)),
		cStrViewPtr(colViews),
		C.size_t(len(columns)),
		cUint8Ptr(cellTypes),
		cInt64Ptr(i64Values),
		cDoublePtr(f64Values),
		cUint32Ptr(byteOffsets),
		cUint32Ptr(byteLens),
		cBytesPtr(bytes),
		C.size_t(len(bytes)),
		cUint8Ptr(present),
		&errPtr,
	), errPtr)
	runtime.KeepAlive(cellTypes)
	runtime.KeepAlive(i64Values)
	runtime.KeepAlive(f64Values)
	runtime.KeepAlive(byteOffsets)
	runtime.KeepAlive(byteLens)
	runtime.KeepAlive(bytes)
	runtime.KeepAlive(present)
	return err
}

func rowHasColumns(row map[string]any, columns map[string]struct{}) bool {
	for key := range row {
		if _, ok := columns[key]; !ok {
			return false
		}
	}
	return true
}

func writePackedQueryParamCell(
	value any,
	path string,
	cellIndex int,
	cellTypes []C.uint8_t,
	i64Values []C.int64_t,
	f64Values []C.double,
	byteOffsets []C.uint32_t,
	byteLens []C.uint32_t,
	bytes *[]byte,
) error {
	normalized, err := normalizeQueryParam(value, path)
	if err != nil {
		return err
	}
	switch v := normalized.(type) {
	case nil:
		cellTypes[cellIndex] = C.uint8_t(C.VELR_GO_NULL)
	case bool:
		cellTypes[cellIndex] = C.uint8_t(C.VELR_GO_BOOL)
		if v {
			i64Values[cellIndex] = 1
		}
	case int64:
		cellTypes[cellIndex] = C.uint8_t(C.VELR_GO_INT64)
		i64Values[cellIndex] = C.int64_t(v)
	case float64:
		cellTypes[cellIndex] = C.uint8_t(C.VELR_GO_DOUBLE)
		f64Values[cellIndex] = C.double(v)
	case string:
		return appendPackedQueryParamBytes(C.uint8_t(C.VELR_GO_TEXT), []byte(v), cellIndex, cellTypes, byteOffsets, byteLens, bytes)
	case json.RawMessage:
		return appendPackedQueryParamBytes(C.uint8_t(C.VELR_GO_JSON), []byte(v), cellIndex, cellTypes, byteOffsets, byteLens, bytes)
	case []any, map[string]any:
		data, err := marshalQueryParamJSON(v)
		if err != nil {
			return fmt.Errorf("query parameter %s cannot be encoded as JSON: %w", path, err)
		}
		return appendPackedQueryParamBytes(C.uint8_t(C.VELR_GO_JSON), data, cellIndex, cellTypes, byteOffsets, byteLens, bytes)
	default:
		return fmt.Errorf("unsupported query parameter %s type %T", path, normalized)
	}
	return nil
}

func appendPackedQueryParamBytes(
	kind C.uint8_t,
	data []byte,
	cellIndex int,
	cellTypes []C.uint8_t,
	byteOffsets []C.uint32_t,
	byteLens []C.uint32_t,
	bytes *[]byte,
) error {
	offset := len(*bytes)
	if offset > math.MaxUint32 || len(data) > math.MaxUint32 {
		return fmt.Errorf("query parameter row-map byte payload exceeds 32-bit packed ABI limit")
	}
	cellTypes[cellIndex] = kind
	byteOffsets[cellIndex] = C.uint32_t(offset)
	byteLens[cellIndex] = C.uint32_t(len(data))
	*bytes = append(*bytes, data...)
	return nil
}

func strviewsFromStrings(values []string) ([]C.velr_strview, []func(), error) {
	views := make([]C.velr_strview, len(values))
	frees := make([]func(), 0, len(values))
	for idx, value := range values {
		view, free, err := strviewFromString(value)
		if err != nil {
			freeAll(frees)
			return nil, nil, fmt.Errorf("query parameter row-map column %q: %w", value, err)
		}
		views[idx] = view
		frees = append(frees, free)
	}
	return views, frees, nil
}

func freeAll(frees []func()) {
	for _, free := range frees {
		free()
	}
}

func cStrViewPtr(values []C.velr_strview) *C.velr_strview {
	if len(values) == 0 {
		return nil
	}
	return &values[0]
}

func cUint8Ptr(values []C.uint8_t) *C.uint8_t {
	if len(values) == 0 {
		return nil
	}
	return &values[0]
}

func cInt64Ptr(values []C.int64_t) *C.int64_t {
	if len(values) == 0 {
		return nil
	}
	return &values[0]
}

func cDoublePtr(values []C.double) *C.double {
	if len(values) == 0 {
		return nil
	}
	return &values[0]
}

func cUint32Ptr(values []C.uint32_t) *C.uint32_t {
	if len(values) == 0 {
		return nil
	}
	return &values[0]
}

func cBytesPtr(values []byte) *C.uint8_t {
	if len(values) == 0 {
		return nil
	}
	return (*C.uint8_t)(unsafe.Pointer(&values[0]))
}

func queryParamJSON(value any, name string) ([]byte, error) {
	normalized, err := normalizeQueryParam(value, "$"+name)
	if err != nil {
		return nil, err
	}
	return marshalQueryParamJSON(normalized)
}

func marshalQueryParamJSON(value any) ([]byte, error) {
	encoded, err := json.Marshal(value)
	if err == nil {
		return encoded, nil
	}
	var unsupported *json.UnsupportedValueError
	if !errors.As(err, &unsupported) || unsupported.Value.Kind() != reflect.Float64 ||
		!math.IsNaN(unsupported.Value.Float()) {
		return nil, err
	}

	// Only the NaN path needs the extended format. Normalization already
	// copied lists and maps, so placeholders never change caller-owned values.
	var nonfinite [][2]any
	value = recordQueryParamNaN(value, nil, &nonfinite)
	payload, err := json.Marshal([2]any{value, nonfinite})
	if err != nil {
		return nil, err
	}
	return append([]byte("\x00velr-param-v1\n"), payload...), nil
}

func recordQueryParamNaN(value any, path []any, nonfinite *[][2]any) any {
	switch v := value.(type) {
	case float64:
		if math.IsNaN(v) {
			*nonfinite = append(*nonfinite, [2]any{append([]any{}, path...), "NaN"})
			return nil
		}
	case []any:
		for i, item := range v {
			v[i] = recordQueryParamNaN(item, append(path, i), nonfinite)
		}
	case map[string]any:
		for _, key := range sortedRowKeys(v) {
			v[key] = recordQueryParamNaN(v[key], append(path, key), nonfinite)
		}
	}
	return value
}

func normalizeQueryParam(value any, path string) (any, error) {
	switch v := value.(type) {
	case nil, bool, string:
		return v, nil
	case int:
		return int64(v), nil
	case int8:
		return int64(v), nil
	case int16:
		return int64(v), nil
	case int32:
		return int64(v), nil
	case int64:
		return v, nil
	case uint:
		if uint64(v) > math.MaxInt64 {
			return nil, fmt.Errorf("query parameter %s overflows int64", path)
		}
		return int64(v), nil
	case uint8:
		return int64(v), nil
	case uint16:
		return int64(v), nil
	case uint32:
		return int64(v), nil
	case uint64:
		if v > math.MaxInt64 {
			return nil, fmt.Errorf("query parameter %s overflows int64", path)
		}
		return int64(v), nil
	case float32:
		f := float64(v)
		if math.IsInf(f, 0) {
			return nil, fmt.Errorf("query parameter %s cannot be infinite", path)
		}
		return f, nil
	case float64:
		if math.IsInf(v, 0) {
			return nil, fmt.Errorf("query parameter %s cannot be infinite", path)
		}
		return v, nil
	case json.RawMessage:
		if !json.Valid(v) {
			return nil, fmt.Errorf("query parameter %s contains invalid JSON", path)
		}
		return v, nil
	case PropertyValue:
		return normalizeQueryParam(v.GoValue(), path)
	}

	rv := reflect.ValueOf(value)
	if !rv.IsValid() {
		return nil, nil
	}
	switch rv.Kind() {
	case reflect.Pointer, reflect.Interface:
		if rv.IsNil() {
			return nil, nil
		}
		return normalizeQueryParam(rv.Elem().Interface(), path)
	case reflect.Slice, reflect.Array:
		if rv.Kind() == reflect.Slice && rv.IsNil() {
			return nil, nil
		}
		if rv.Type().Elem().Kind() == reflect.Uint8 {
			return nil, fmt.Errorf("unsupported query parameter %s type %T; use json.RawMessage for JSON bytes", path, value)
		}
		out := make([]any, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			item, err := normalizeQueryParam(rv.Index(i).Interface(), fmt.Sprintf("%s[%d]", path, i))
			if err != nil {
				return nil, err
			}
			out[i] = item
		}
		return out, nil
	case reflect.Map:
		if rv.IsNil() {
			return nil, nil
		}
		if rv.Type().Key().Kind() != reflect.String {
			return nil, fmt.Errorf("unsupported query parameter %s map key type %s; keys must be strings", path, rv.Type().Key())
		}
		out := make(map[string]any, rv.Len())
		iter := rv.MapRange()
		for iter.Next() {
			key := iter.Key().String()
			item, err := normalizeQueryParam(iter.Value().Interface(), path+"."+key)
			if err != nil {
				return nil, err
			}
			out[key] = item
		}
		return out, nil
	default:
		return nil, fmt.Errorf("unsupported query parameter %s type %T; use bool, numbers, string, nil, json.RawMessage, lists, or maps with string keys", path, value)
	}
}

func pickOptions(options []QueryOptions) (QueryOptions, bool, error) {
	if len(options) == 0 {
		return QueryOptions{}, false, nil
	}
	if len(options) > 1 {
		return QueryOptions{}, false, argumentErrorf("expected at most one QueryOptions value")
	}
	return options[0], true, nil
}

// CellType identifies a value returned by Velr.
type CellType int

const (
	// Null is a null result cell.
	Null CellType = iota

	// Bool is a boolean result cell.
	Bool

	// Int64 is a signed 64-bit integer result cell.
	Int64

	// Double is a floating-point result cell.
	Double

	// Text is a UTF-8 text result cell.
	Text

	// JSON is a UTF-8 JSON result cell.
	JSON
)

// String returns the stable text form of t.
func (t CellType) String() string {
	switch t {
	case Null:
		return "null"
	case Bool:
		return "bool"
	case Int64:
		return "int64"
	case Double:
		return "double"
	case Text:
		return "text"
	case JSON:
		return "json"
	default:
		return fmt.Sprintf("CellType(%d)", int(t))
	}
}

// Cell is one value in a result row.
type Cell struct {
	// Type identifies which value field is populated.
	Type CellType

	// Int64 contains integer values and boolean values encoded as 0 or 1.
	Int64 int64

	// Float64 contains floating-point values.
	Float64 float64

	// Bytes contains text or JSON bytes owned by the Go cell.
	Bytes []byte
}

// Value converts the cell to a Go value.
//
// Null, bool, integer, double, and text cells become nil, bool, int64, float64,
// and string. JSON cells become maps, lists, and scalar Go values. JSON integer
// tokens fitting int64 become int64, including nested values; decimal and
// exponent tokens become float64. Numbers outside those ranges remain
// json.Number. Invalid JSON is returned as its string representation.
// Use AsProperty for typed graph values.
func (c Cell) Value() any {
	switch c.Type {
	case Null:
		return nil
	case Bool:
		return c.Int64 != 0
	case Int64:
		return c.Int64
	case Double:
		return c.Float64
	case Text:
		return string(c.Bytes)
	case JSON:
		out, err := decodeCellJSON(c.Bytes)
		if err != nil {
			return string(c.Bytes)
		}
		return out
	default:
		return nil
	}
}

// AsBool converts a boolean cell to bool.
// Other cell kinds return a conversion error.
func (c Cell) AsBool() (bool, error) {
	if c.Type != Bool {
		return false, argumentErrorf("cannot convert %s cell to bool", c.Type)
	}
	return c.Int64 != 0, nil
}

// AsInt64 converts an integer cell to int64.
// Other cell kinds return a conversion error.
func (c Cell) AsInt64() (int64, error) {
	if c.Type != Int64 {
		return 0, argumentErrorf("cannot convert %s cell to int64", c.Type)
	}
	return c.Int64, nil
}

// AsFloat64 converts a double cell to float64.
// Other cell kinds return a conversion error.
func (c Cell) AsFloat64() (float64, error) {
	if c.Type != Double {
		return 0, argumentErrorf("cannot convert %s cell to float64", c.Type)
	}
	return c.Float64, nil
}

// AsString decodes text and JSON cells as UTF-8.
// Other cell kinds return a conversion error.
func (c Cell) AsString() (string, error) {
	if c.Type != Text && c.Type != JSON {
		return "", argumentErrorf("cannot convert %s cell to string", c.Type)
	}
	return string(c.Bytes), nil
}

// String returns a display rendering of the cell.
func (c Cell) String() string {
	switch c.Type {
	case Text, JSON:
		return string(c.Bytes)
	default:
		return fmt.Sprint(c.Value())
	}
}

// DecodeJSON decodes a JSON cell into a destination accepted by json.Unmarshal.
// Non-JSON cells, invalid JSON, or incompatible destinations return an error.
func (c Cell) DecodeJSON(out any) error {
	if c.Type != JSON {
		return argumentErrorf("cannot decode %s cell as JSON", c.Type)
	}
	return argumentError(json.Unmarshal(c.Bytes, out))
}

// AssignTo assigns this cell to a non-nil destination pointer. Supported
// targets are *any, *PropertyValue, *Node, *Relationship, *Path, *GeoJSON,
// *bool, *int, *int64, *float64, *string, *[]byte, and *json.RawMessage. Scalar
// conversions require matching cell kinds; *int uses Go integer conversion.
// Invalid targets or incompatible kinds return an error.
func (c Cell) AssignTo(dest any) error {
	if dest == nil {
		return argumentErrorf("scan destination must be a non-nil pointer")
	}
	rv := reflect.ValueOf(dest)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return argumentErrorf("scan destination must be a non-nil pointer")
	}

	switch ptr := dest.(type) {
	case *any:
		*ptr = c.Value()
		return nil
	case *PropertyValue:
		value, err := c.AsPropertyValue()
		if err != nil {
			return argumentError(err)
		}
		*ptr = value
		return nil
	case *Node:
		value, err := c.AsProperty()
		if err != nil {
			return argumentError(err)
		}
		node, ok := value.(Node)
		if !ok {
			return argumentErrorf("cannot convert %s cell to Node", c.Type)
		}
		*ptr = node
		return nil
	case *Relationship:
		value, err := c.AsProperty()
		if err != nil {
			return argumentError(err)
		}
		relationship, ok := value.(Relationship)
		if !ok {
			return argumentErrorf("cannot convert %s cell to Relationship", c.Type)
		}
		*ptr = relationship
		return nil
	case *Path:
		value, err := c.AsProperty()
		if err != nil {
			return argumentError(err)
		}
		path, ok := value.(Path)
		if !ok {
			return argumentErrorf("cannot convert %s cell to Path", c.Type)
		}
		*ptr = path
		return nil
	case *GeoJSON:
		value, err := c.AsProperty()
		if err != nil {
			return argumentError(err)
		}
		switch spatial := value.(type) {
		case GeoJSON:
			*ptr = spatial
			return nil
		case PropertyValue:
			if spatial.GeoJSON != nil {
				*ptr = *spatial.GeoJSON
				return nil
			}
		}
		return argumentErrorf("cannot convert %s cell to GeoJSON", c.Type)
	case *bool:
		value, err := c.AsBool()
		if err != nil {
			return err
		}
		*ptr = value
		return nil
	case *int:
		value, err := c.AsInt64()
		if err != nil {
			return err
		}
		*ptr = int(value)
		return nil
	case *int64:
		value, err := c.AsInt64()
		if err != nil {
			return err
		}
		*ptr = value
		return nil
	case *float64:
		value, err := c.AsFloat64()
		if err != nil {
			return err
		}
		*ptr = value
		return nil
	case *string:
		value, err := c.AsString()
		if err != nil {
			return err
		}
		*ptr = value
		return nil
	case *[]byte:
		if c.Type != Text && c.Type != JSON {
			return argumentErrorf("cannot convert %s cell to []byte", c.Type)
		}
		*ptr = append((*ptr)[:0], c.Bytes...)
		return nil
	case *json.RawMessage:
		if c.Type != JSON {
			return argumentErrorf("cannot convert %s cell to json.RawMessage", c.Type)
		}
		*ptr = append((*ptr)[:0], c.Bytes...)
		return nil
	default:
		return argumentErrorf("unsupported scan destination %T", dest)
	}
}

// Scan assigns a row into destination pointers using Cell.AssignTo. The
// destination count must match the column count. Invalid destinations, counts,
// or incompatible value types return an error; earlier assignments may remain.
func Scan(row []Cell, dest ...any) error {
	if len(row) != len(dest) {
		return argumentErrorf("scan expected %d destinations, got %d", len(row), len(dest))
	}
	for i, cell := range row {
		if err := cell.AssignTo(dest[i]); err != nil {
			return argumentErrorf("scan column %d: %w", i, err)
		}
	}
	return nil
}

func cellFromRaw(raw C.velr_cell) (Cell, error) {
	switch int(raw.ty) {
	case int(C.VELR_GO_NULL):
		return Cell{Type: Null}, nil
	case int(C.VELR_GO_BOOL):
		return Cell{Type: Bool, Int64: int64(raw.i64_)}, nil
	case int(C.VELR_GO_INT64):
		return Cell{Type: Int64, Int64: int64(raw.i64_)}, nil
	case int(C.VELR_GO_DOUBLE):
		return Cell{Type: Double, Float64: float64(raw.f64_)}, nil
	case int(C.VELR_GO_TEXT), int(C.VELR_GO_JSON):
		if raw.len > C.size_t(^uint(0)>>1) {
			return Cell{}, fmt.Errorf("cell payload is too large")
		}
		if raw.len != 0 && raw.ptr == nil {
			return Cell{}, fmt.Errorf("cell payload is null with non-zero length")
		}
		n := int(raw.len)
		bytes := make([]byte, n)
		if n > 0 {
			copy(bytes, unsafe.Slice((*byte)(unsafe.Pointer(raw.ptr)), n))
		}
		typ := Text
		if int(raw.ty) == int(C.VELR_GO_JSON) {
			typ = JSON
		}
		return Cell{Type: typ, Bytes: bytes}, nil
	default:
		return Cell{}, fmt.Errorf("unknown Velr cell type %d", int(raw.ty))
	}
}

// DB is a Velr database connection. Operations on it and its result handles
// are serialized and may be called from multiple goroutines. Close an active
// stream or transaction before starting another operation on the connection;
// conflicting operations return ErrConnBusy. Close invalidates descendants
// and waits for any native call already in progress. Native resources remain
// alive until dependent result handles close.
type DB struct {
	rt  *nativeRuntime
	h   *nativeHandle
	ptr *C.velr_db
}

// CreateOptions configures a new Velr database.
type CreateOptions struct {
	// InlineEdgeProperties selects zero or one exact edge property name.
	// The default is an empty selection. A selected name applies across all
	// relationship types and is fixed at creation.
	//
	// Read and write all values through ordinary Cypher queries.
	InlineEdgeProperties []string
}

// Create creates a database with the supplied options and opens a writable
// connection. Use ":memory:" for an in-memory database. Close the connection
// when it is no longer needed.
//
// Create returns an error if the destination file already exists, the options
// are invalid, or the native runtime does not support creation.
func Create(path string, options CreateOptions) (*DB, error) {
	return create(&path, options)
}

// CreateInMemory creates an in-memory database with the supplied options.
// It returns an error if the options are invalid or the native runtime does
// not support creation. Close the connection when it is no longer needed.
func CreateInMemory(options CreateOptions) (*DB, error) {
	return create(nil, options)
}

func create(path *string, options CreateOptions) (*DB, error) {
	rt, err := runtimeAPI()
	if err != nil {
		return nil, err
	}
	if C.velr_go_has_create(rt.api) == 0 {
		return nil, errors.New("loaded Velr runtime does not expose velr_create")
	}
	var cpath *C.char
	if path != nil {
		var free func()
		cpath, free, err = cString(*path, "database path")
		if err != nil {
			return nil, err
		}
		defer free()
	}

	var names []*C.char
	for _, name := range options.InlineEdgeProperties {
		native, free, err := cString(name, "inline edge property")
		if err != nil {
			return nil, err
		}
		defer free()
		names = append(names, native)
	}
	var out *C.velr_db
	var errPtr *C.char
	rc := C.velr_go_create(rt.api, cpath, unsafe.SliceData(names), C.size_t(len(names)), &out, &errPtr)
	if err := rt.rcToErr(rc, errPtr); err != nil {
		return nil, err
	}
	if out == nil {
		return nil, newError(errErr, "velr_create returned null database")
	}
	return newDB(rt, out), nil
}

// OpenInMemory opens an ephemeral database. Fulltext and vector indexes
// require a file-backed database and cannot be created here. Close the returned
// connection after closing its results. Initialization failures return *Error.
func OpenInMemory() (*DB, error) {
	return open(nil)
}

// Open opens or creates a file-backed database for reading and writing.
// path must not contain NUL. Opening never migrates older supported databases
// automatically; use NeedsMigration and Migrate before graph queries or
// transactions. Close the connection after its results. Open failures return an error.
func Open(path string) (*DB, error) {
	return open(&path)
}

func open(path *string) (*DB, error) {
	rt, err := runtimeAPI()
	if err != nil {
		return nil, err
	}

	var cpath *C.char
	var free func()
	if path != nil {
		cpath, free, err = cString(*path, "database path")
		if err != nil {
			return nil, err
		}
		defer free()
	}

	var out *C.velr_db
	var errPtr *C.char
	if err := rt.rcToErr(C.velr_go_open(rt.api, cpath, &out, &errPtr), errPtr); err != nil {
		return nil, err
	}
	if out == nil {
		return nil, newError(errErr, "velr_open returned null database")
	}
	return newDB(rt, out), nil
}

// OpenReadonly opens an existing supported database for reads, without
// creating, initializing, migrating, or repairing it. path must not contain
// NUL. Missing files and unsupported schemas return an error. Close the
// returned connection after its results.
// Migrate supported older databases on a writable connection, then reopen
// read-only connections before querying.
func OpenReadonly(path string) (*DB, error) {
	rt, err := runtimeAPI()
	if err != nil {
		return nil, err
	}
	cpath, free, err := cString(path, "database path")
	if err != nil {
		return nil, err
	}
	defer free()

	var out *C.velr_db
	var errPtr *C.char
	if err := rt.rcToErr(C.velr_go_open_existing_readonly(rt.api, cpath, &out, &errPtr), errPtr); err != nil {
		return nil, err
	}
	if out == nil {
		return nil, newError(errErr, "velr_open_existing_readonly returned null database")
	}
	return newDB(rt, out), nil
}

// Extension configures a trusted native library to load into a database connection.
type Extension struct {
	// Path is the absolute path to the extension library.
	Path string
	// MemoryLimitBytes is the positive budget passed to the extension.
	MemoryLimitBytes uint
}

// OpenWithExtensions is like Open with native extensions registered on the new connection.
func OpenWithExtensions(path string, extensions ...Extension) (*DB, error) {
	if len(extensions) == 0 {
		return Open(path)
	}
	return openWithExtensions(&path, false, extensions)
}

// OpenInMemoryWithExtensions is like OpenInMemory with native extensions registered on the new connection.
func OpenInMemoryWithExtensions(extensions ...Extension) (*DB, error) {
	if len(extensions) == 0 {
		return OpenInMemory()
	}
	return openWithExtensions(nil, false, extensions)
}

// OpenReadonlyWithExtensions is like OpenReadonly with native extensions registered on the new connection.
func OpenReadonlyWithExtensions(path string, extensions ...Extension) (*DB, error) {
	if len(extensions) == 0 {
		return OpenReadonly(path)
	}
	return openWithExtensions(&path, true, extensions)
}

func openWithExtensions(path *string, readonly bool, extensions []Extension) (*DB, error) {
	var cpath *C.char
	if path != nil {
		native, free, err := cString(*path, "database path")
		if err != nil {
			return nil, err
		}
		defer free()
		cpath = native
	}
	configs := make([]C.velr_extension_config, len(extensions))
	for i, extension := range extensions {
		if !filepath.IsAbs(extension.Path) {
			return nil, argumentErrorf("extension %d requires an absolute path", i)
		}
		if extension.MemoryLimitBytes == 0 {
			return nil, argumentErrorf("extension %d requires a positive memory limit", i)
		}
		native, free, err := cString(extension.Path, "extension path")
		if err != nil {
			return nil, err
		}
		defer free()
		configs[i] = C.velr_extension_config{path: native, memory_limit_bytes: C.size_t(extension.MemoryLimitBytes)}
	}

	rt, err := runtimeAPI()
	if err != nil {
		return nil, err
	}
	mode := C.int(0)
	symbol := "velr_open_with_extensions"
	if readonly {
		mode = 1
		symbol = "velr_open_existing_readonly_with_extensions"
	}
	opener := C.velr_go_extension_opener(rt.api, mode)
	if opener == nil {
		return nil, newError(errErr, "runtime does not support "+symbol)
	}
	var out *C.velr_db
	var errPtr *C.char
	rc := C.velr_go_open_with_extensions(opener, cpath, unsafe.SliceData(configs), C.size_t(len(configs)), &out, &errPtr)
	if err := rt.rcToErr(rc, errPtr); err != nil {
		return nil, err
	}
	if out == nil {
		return nil, newError(errErr, symbol+" returned null database")
	}
	return newDB(rt, out), nil
}

func newDB(rt *nativeRuntime, ptr *C.velr_db) *DB {
	conn := &nativeConnection{}
	h := newNativeHandle(conn, nil, func() { C.velr_go_close(rt.api, ptr) })
	db := &DB{rt: rt, ptr: ptr, h: h}
	runtime.SetFinalizer(db, (*DB).finalize)
	return db
}

func (db *DB) finalize() {
	_ = db.Close()
}

func (db *DB) dbPtr() (*C.velr_db, error) {
	return db.dbPtrContext(context.Background())
}

func (db *DB) dbPtrContext(ctx context.Context) (*C.velr_db, error) {
	if err := db.h.acquireContext(ctx, "connection"); err != nil {
		return nil, err
	}
	if db.h.conn.streams != 0 || db.h.conn.txs != 0 {
		db.h.unlock(db)
		return nil, busyError("close the active stream or transaction before using the connection")
	}
	return db.ptr, nil
}

// Close invalidates the connection and all dependent handles. It waits for
// native work already in progress. Close dependent handles to release their
// native resources; the connection stays allocated until they close. Repeated
// calls are safe. Owned ExplainTrace values remain usable independently.
func (db *DB) Close() error {
	if db.h == nil {
		return nil
	}
	db.h.conn.mu.Lock()
	defer db.h.unlock(db)
	runtime.SetFinalizer(db, nil)
	db.h.closeLocked()
	return nil
}

// SchemaVersion returns the schema version of the opened database.
func (db *DB) SchemaVersion() (int, error) {
	ptr, err := db.dbPtr()
	if err != nil {
		return 0, err
	}
	defer db.h.unlock(db)
	var out C.int32_t
	var errPtr *C.char
	if err := db.rt.rcToErr(C.velr_go_schema_version(db.rt.api, ptr, &out, &errPtr), errPtr); err != nil {
		return 0, err
	}
	return int(out), nil
}

// CurrentSchemaVersion returns the schema version supported by the runtime.
func (db *DB) CurrentSchemaVersion() (int, error) {
	ptr, err := db.dbPtr()
	if err != nil {
		return 0, err
	}
	defer db.h.unlock(db)
	var out C.int32_t
	var errPtr *C.char
	if err := db.rt.rcToErr(C.velr_go_current_schema_version(db.rt.api, ptr, &out, &errPtr), errPtr); err != nil {
		return 0, err
	}
	return int(out), nil
}

// NeedsMigration reports whether the opened database is older than the runtime schema.
func (db *DB) NeedsMigration() (bool, error) {
	ptr, err := db.dbPtr()
	if err != nil {
		return false, err
	}
	defer db.h.unlock(db)
	var out C.int
	var errPtr *C.char
	if err := db.rt.rcToErr(C.velr_go_needs_migration(db.rt.api, ptr, &out, &errPtr), errPtr); err != nil {
		return false, err
	}
	return out != 0, nil
}

// InlineEdgeProperties returns the configured names in order, or an empty
// slice if none are configured. File-backed databases retain the selection
// across reopen. It returns an error for a closed connection or a runtime
// without this API.
func (db *DB) InlineEdgeProperties() ([]string, error) {
	ptr, err := db.dbPtr()
	if err != nil {
		return nil, err
	}
	defer db.h.unlock(db)
	if C.velr_go_has_inline_edge_properties(db.rt.api) == 0 {
		return nil, errors.New("loaded Velr runtime does not expose velr_inline_edge_properties_json")
	}
	var out, errPtr *C.char
	rc := C.velr_go_inline_edge_properties_json(db.rt.api, ptr, &out, &errPtr)
	if err := db.rt.rcToErr(rc, errPtr); err != nil {
		return nil, err
	}
	if out == nil {
		return nil, newError(errErr, "velr_inline_edge_properties_json returned null")
	}
	defer C.velr_go_string_free(db.rt.api, out)
	var names []string
	if err := json.Unmarshal([]byte(C.GoString(out)), &names); err != nil {
		return nil, fmt.Errorf("decode inline edge properties: %w", err)
	}
	return names, nil
}

// MigrationStatus is returned by Migrate.
type MigrationStatus string

const (
	// MigrationAlreadyCurrent means no schema migration was needed.
	MigrationAlreadyCurrent MigrationStatus = "already_current"

	// MigrationMigrated means the database was migrated to the current schema.
	MigrationMigrated MigrationStatus = "migrated"
)

// MigrationReport describes a schema migration operation.
type MigrationReport struct {
	// FromVersion is the schema version before migration.
	FromVersion int

	// ToVersion is the schema version after migration.
	ToVersion int

	// Status reports whether migration work was performed.
	Status MigrationStatus

	// Steps lists migration steps reported by the runtime.
	Steps []string
}

// Migrate explicitly migrates a writable database to the current schema.
// Call from maintenance code outside an active transaction. It returns the
// before/after versions, status, and steps, or an error if migration fails.
// Migrate supported older databases before graph queries or transactions;
// reopen read-only connections after another connection migrates the file.
func (db *DB) Migrate() (MigrationReport, error) {
	ptr, err := db.dbPtr()
	if err != nil {
		return MigrationReport{}, err
	}
	defer db.h.unlock(db)
	var raw C.velr_migration_report
	var errPtr *C.char
	if err := db.rt.rcToErr(C.velr_go_migrate(db.rt.api, ptr, &raw, &errPtr), errPtr); err != nil {
		return MigrationReport{}, err
	}
	defer C.velr_go_migration_report_clear(db.rt.api, &raw)

	stepsText := ""
	if raw.steps != nil {
		stepsText = C.GoString(raw.steps)
	}
	status := MigrationAlreadyCurrent
	if int(raw.status) == 1 {
		status = MigrationMigrated
	}
	var steps []string
	if stepsText != "" {
		for _, step := range strings.Split(stepsText, ",") {
			if step != "" {
				steps = append(steps, step)
			}
		}
	}
	return MigrationReport{
		FromVersion: int(raw.from_version),
		ToVersion:   int(raw.to_version),
		Status:      status,
		Steps:       steps,
	}, nil
}

// Vacuum compacts a writable current-schema database file. Call outside an
// active transaction; unmet prerequisites or maintenance failures return an error.
func (db *DB) Vacuum() error {
	ptr, err := db.dbPtr()
	if err != nil {
		return err
	}
	defer db.h.unlock(db)
	var errPtr *C.char
	return db.rt.rcToErr(C.velr_go_vacuum(db.rt.api, ptr, &errPtr), errPtr)
}

// RegisterVectorEmbedder registers or replaces a named vector embedding callback.
//
// Embedder-backed vector indexes refer to this name with
// OPTIONS { indexConfig: { embedder: 'name' } }. Velr calls the callback when
// indexed source values change and when text query payloads need embeddings.
//
// Stored-vector indexes, such as CREATE VECTOR INDEX ... ON (n.embedding), do
// not use a registered embedder. They index the vector/list property directly
// and vector queries pass a numeric vector/list.
//
// The callback is retained until replacement or connection close. It must not
// call the same connection. Return one finite vector per input in input order
// and with the requested dimensions; callback errors fail the requesting query.
func (db *DB) RegisterVectorEmbedder(name string, embedder VectorEmbedder) error {
	ptr, err := db.dbPtr()
	if err != nil {
		return err
	}
	defer db.h.unlock(db)
	if strings.TrimSpace(name) == "" {
		return newError(errArg, "vector embedder name cannot be empty")
	}
	if embedder == nil {
		return newError(errArg, "vector embedder cannot be nil")
	}

	nameView, freeName, err := strviewFromString(name)
	if err != nil {
		return fmt.Errorf("vector embedder name: %w", err)
	}
	defer freeName()

	handle := cgo.NewHandle(embedder)
	var errPtr *C.char
	err = db.rt.rcToErr(C.velr_go_register_vector_embedder(db.rt.api, ptr, nameView, C.uintptr_t(handle), &errPtr), errPtr)
	// The native runtime owns the handle after this call. On validation failure
	// it calls velrGoVectorEmbedderFree before returning.
	return err
}

// Exec executes Cypher and returns a stream of result tables.
//
// Query failures return an *Error. Further query failures can be returned by
// Stream.NextTable or Rows.Next while consuming the results. Close the stream
// when finished.
func (db *DB) Exec(cypher string, options ...QueryOptions) (*Stream, error) {
	return db.ExecContext(context.Background(), cypher, options...)
}

// ExecContext executes Cypher and returns a result stream.
// The context covers execution and table and row reads. Close the stream and
// its results when finished. Check interruptions with errors.Is and
// context.Canceled or context.DeadlineExceeded.
func (db *DB) ExecContext(ctx context.Context, cypher string, options ...QueryOptions) (*Stream, error) {
	ptr, err := db.dbPtrContext(ctx)
	if err != nil {
		return nil, err
	}
	defer db.h.unlock(db)
	control, err := db.rt.newQueryControl(ctx)
	if err != nil {
		return nil, err
	}
	defer control.release()

	ccypher, free, err := cString(cypher, "openCypher")
	if err != nil {
		return nil, err
	}
	defer free()

	opts, hasOpts, err := pickOptions(options)
	if err != nil {
		return nil, err
	}

	var rawOpts *rawQueryOptions
	if hasOpts || control != nil {
		rawOpts, err = db.rt.makeQueryOptions(opts, cypher)
		if err != nil {
			return nil, err
		}
		defer rawOpts.close()
	}

	var out *C.velr_stream
	var errPtr *C.char
	if control != nil {
		control.signal()
		err = db.rt.rcToErr(C.velr_go_exec_start_with_control(db.rt.api, ptr, ccypher, &rawOpts.raw, control.ptr, &out, &errPtr), errPtr)
	} else if hasOpts {
		err = db.rt.rcToErr(C.velr_go_exec_start_with_options(db.rt.api, ptr, ccypher, &rawOpts.raw, &out, &errPtr), errPtr)
	} else {
		err = db.rt.rcToErr(C.velr_go_exec_start(db.rt.api, ptr, ccypher, &out, &errPtr), errPtr)
	}
	if err != nil {
		return nil, err
	}
	if out == nil {
		return nil, newError(errErr, "velr_exec_start returned null stream")
	}
	return newStream(db.rt, out, control.retain(), db.h, db), nil
}

// ExecOne executes Cypher and requires exactly one result table. Zero or
// multiple result tables return an error. Close the table after reading it and
// before closing its connection. Query errors can occur during row reads.
func (db *DB) ExecOne(cypher string, options ...QueryOptions) (*Table, error) {
	return db.ExecOneContext(context.Background(), cypher, options...)
}

// ExecOneContext executes Cypher and returns exactly one result table.
// The context covers execution and row reads. Close the table when finished.
// Check interruptions with errors.Is and context.Canceled or context.DeadlineExceeded.
func (db *DB) ExecOneContext(ctx context.Context, cypher string, options ...QueryOptions) (*Table, error) {
	ptr, err := db.dbPtrContext(ctx)
	if err != nil {
		return nil, err
	}
	defer db.h.unlock(db)
	control, err := db.rt.newQueryControl(ctx)
	if err != nil {
		return nil, err
	}
	defer control.release()

	ccypher, free, err := cString(cypher, "openCypher")
	if err != nil {
		return nil, err
	}
	defer free()

	opts, hasOpts, err := pickOptions(options)
	if err != nil {
		return nil, err
	}

	var rawOpts *rawQueryOptions
	if hasOpts || control != nil {
		rawOpts, err = db.rt.makeQueryOptions(opts, cypher)
		if err != nil {
			return nil, err
		}
		defer rawOpts.close()
	}

	var out *C.velr_table
	var errPtr *C.char
	if control != nil {
		control.signal()
		err = db.rt.rcToErr(C.velr_go_exec_one_with_control(db.rt.api, ptr, ccypher, &rawOpts.raw, control.ptr, &out, &errPtr), errPtr)
	} else if hasOpts {
		err = db.rt.rcToErr(C.velr_go_exec_one_with_options(db.rt.api, ptr, ccypher, &rawOpts.raw, &out, &errPtr), errPtr)
	} else {
		err = db.rt.rcToErr(C.velr_go_exec_one(db.rt.api, ptr, ccypher, &out, &errPtr), errPtr)
	}
	if err != nil {
		return nil, err
	}
	if out == nil {
		return nil, newError(errErr, "velr_exec_one returned null table")
	}
	return newTable(db.rt, out, control.retain(), db.h, db), nil
}

// Run executes Cypher and discards all result tables.
func (db *DB) Run(cypher string, options ...QueryOptions) error {
	return db.RunContext(context.Background(), cypher, options...)
}

// RunContext executes Cypher and discards the results.
// An interrupted query reports context.Canceled or context.DeadlineExceeded via errors.Is.
func (db *DB) RunContext(ctx context.Context, cypher string, options ...QueryOptions) error {
	ptr, err := db.dbPtrContext(ctx)
	if err != nil {
		return err
	}
	defer db.h.unlock(db)
	control, err := db.rt.newQueryControl(ctx)
	if err != nil {
		return err
	}
	defer control.release()

	ccypher, free, err := cString(cypher, "openCypher")
	if err != nil {
		return err
	}
	defer free()

	opts, hasOpts, err := pickOptions(options)
	if err != nil {
		return err
	}

	var rawOpts *rawQueryOptions
	if hasOpts || control != nil {
		rawOpts, err = db.rt.makeQueryOptions(opts, cypher)
		if err != nil {
			return err
		}
		defer rawOpts.close()
	}

	var errPtr *C.char
	if control != nil {
		control.signal()
		err = db.rt.rcToErr(C.velr_go_run_with_control(db.rt.api, ptr, ccypher, &rawOpts.raw, control.ptr, &errPtr), errPtr)
	} else if hasOpts {
		err = db.rt.rcToErr(C.velr_go_run_with_options(db.rt.api, ptr, ccypher, &rawOpts.raw, &errPtr), errPtr)
	} else {
		err = db.rt.rcToErr(C.velr_go_run(db.rt.api, ptr, ccypher, &errPtr), errPtr)
	}
	return err
}

// Query executes Cypher and converts the single result table to row objects.
// Use unique result aliases; Cypher rejects duplicate result column names.
func (db *DB) Query(cypher string, options ...QueryOptions) ([]map[string]any, error) {
	return db.QueryContext(context.Background(), cypher, options...)
}

// QueryContext executes Cypher and converts a single table to row objects.
// The context covers execution and all row reads.
// Check interruptions with errors.Is and context.Canceled or context.DeadlineExceeded.
func (db *DB) QueryContext(ctx context.Context, cypher string, options ...QueryOptions) ([]map[string]any, error) {
	table, err := db.ExecOneContext(ctx, cypher, options...)
	if err != nil {
		return nil, err
	}
	defer table.Close()
	return table.ToObjects()
}

// ExecWithParams executes Cypher with named parameters.
func (db *DB) ExecWithParams(cypher string, params Params) (*Stream, error) {
	return db.Exec(cypher, QueryOptions{Params: params})
}

// ExecOneWithParams executes Cypher with named parameters and requires exactly one result table.
func (db *DB) ExecOneWithParams(cypher string, params Params) (*Table, error) {
	return db.ExecOne(cypher, QueryOptions{Params: params})
}

// RunWithParams executes Cypher with named parameters and discards result tables.
func (db *DB) RunWithParams(cypher string, params Params) error {
	return db.Run(cypher, QueryOptions{Params: params})
}

// QueryWithParams executes Cypher with named parameters and returns row objects.
func (db *DB) QueryWithParams(cypher string, params Params) ([]map[string]any, error) {
	return db.Query(cypher, QueryOptions{Params: params})
}

// BindArrowIPC binds Arrow IPC file bytes under a logical table name.
func (db *DB) BindArrowIPC(logical string, ipc []byte) error {
	ptr, err := db.dbPtr()
	if err != nil {
		return err
	}
	defer db.h.unlock(db)
	if len(ipc) == 0 {
		return argumentErrorf("Arrow IPC bytes cannot be empty")
	}
	clogical, free, err := cString(logical, "logical table name")
	if err != nil {
		return err
	}
	defer free()
	var errPtr *C.char
	return db.rt.rcToErr(C.velr_go_bind_arrow_ipc(db.rt.api, ptr, clogical, (*C.uint8_t)(unsafe.Pointer(&ipc[0])), C.size_t(len(ipc)), &errPtr), errPtr)
}

// BindArrow binds Arrow C Data Interface columns under a logical table name.
//
// The ArrowArray pointers are transferred to Velr on success or failure of the
// ABI call. Do not use or release those ArrowArray values after calling.
// ArrowSchema pointers and column names are borrowed only during the call.
func (db *DB) BindArrow(logical string, columns []ArrowColumn) error {
	ptr, err := db.dbPtr()
	if err != nil {
		return err
	}
	defer db.h.unlock(db)
	return db.rt.bindArrow(ptr, nil, logical, columns)
}

// BindArrowChunks binds chunked C Data Interface columns as a logical table.
// ArrowArray release ownership transfers to Velr on success or failure of the
// native call; do not reuse or release those arrays afterwards. Schemas and
// names are borrowed only during the call. Invalid arguments return an error.
func (db *DB) BindArrowChunks(logical string, columns []ArrowColumnChunks) error {
	ptr, err := db.dbPtr()
	if err != nil {
		return err
	}
	defer db.h.unlock(db)
	return db.rt.bindArrowChunks(ptr, nil, logical, columns)
}

// ArrowColumn is one Arrow C Data Interface column.
//
// Schema must point to a struct ArrowSchema and Array must point to a struct
// ArrowArray. The ArrowArray is transferred to Velr by BindArrow; the schema is
// borrowed only during the call.
type ArrowColumn struct {
	// Name is the logical column name exposed to Cypher.
	Name string

	// Schema points to a struct ArrowSchema borrowed for the duration of BindArrow.
	Schema unsafe.Pointer

	// Array points to a struct ArrowArray whose release ownership is transferred to Velr.
	Array unsafe.Pointer
}

// ArrowChunk is one Arrow C Data Interface chunk for a logical column.
type ArrowChunk struct {
	// Schema points to a struct ArrowSchema borrowed for the duration of BindArrowChunks.
	Schema unsafe.Pointer

	// Array points to a struct ArrowArray whose release ownership is transferred to Velr.
	Array unsafe.Pointer
}

// ArrowColumnChunks is a chunked Arrow C Data Interface column.
type ArrowColumnChunks struct {
	// Name is the logical column name exposed to Cypher.
	Name string

	// Chunks contains Arrow arrays for this logical column in row order.
	Chunks []ArrowChunk
}

func (rt *nativeRuntime) bindArrow(db *C.velr_db, tx *C.velr_tx, logical string, columns []ArrowColumn) error {
	if len(columns) == 0 {
		return argumentErrorf("at least one Arrow column is required")
	}
	clogical, freeLogical, err := cString(logical, "logical table name")
	if err != nil {
		return err
	}
	defer freeLogical()

	names, freeNames, err := arrowNameViewsFromColumns(columns)
	if err != nil {
		return err
	}
	defer freeNames()

	n := len(columns)
	schemasMem := C.malloc(C.size_t(n) * C.size_t(unsafe.Sizeof(uintptr(0))))
	arraysMem := C.malloc(C.size_t(n) * C.size_t(unsafe.Sizeof(uintptr(0))))
	if schemasMem == nil || arraysMem == nil {
		if schemasMem != nil {
			C.free(schemasMem)
		}
		if arraysMem != nil {
			C.free(arraysMem)
		}
		return newError(errErr, "failed to allocate Arrow pointer arrays")
	}
	defer C.free(schemasMem)
	defer C.free(arraysMem)

	schemasPtr := (**C.struct_ArrowSchema)(schemasMem)
	arraysPtr := (**C.struct_ArrowArray)(arraysMem)
	schemas := unsafe.Slice(schemasPtr, n)
	arrays := unsafe.Slice(arraysPtr, n)
	for i, column := range columns {
		if column.Schema == nil {
			return argumentErrorf("Arrow column %q schema pointer is nil", column.Name)
		}
		if column.Array == nil {
			return argumentErrorf("Arrow column %q array pointer is nil", column.Name)
		}
		schemas[i] = (*C.struct_ArrowSchema)(column.Schema)
		arrays[i] = (*C.struct_ArrowArray)(column.Array)
	}

	var errPtr *C.char
	if db != nil {
		err = rt.rcToErr(C.velr_go_bind_arrow(rt.api, db, clogical, schemasPtr, arraysPtr, names, C.size_t(n), &errPtr), errPtr)
	} else {
		err = rt.rcToErr(C.velr_go_tx_bind_arrow(rt.api, tx, clogical, schemasPtr, arraysPtr, names, C.size_t(n), &errPtr), errPtr)
	}
	runtime.KeepAlive(columns)
	return err
}

func (rt *nativeRuntime) bindArrowChunks(db *C.velr_db, tx *C.velr_tx, logical string, columns []ArrowColumnChunks) error {
	if len(columns) == 0 {
		return argumentErrorf("at least one Arrow column is required")
	}
	clogical, freeLogical, err := cString(logical, "logical table name")
	if err != nil {
		return err
	}
	defer freeLogical()

	names, freeNames, err := arrowNameViewsFromChunkColumns(columns)
	if err != nil {
		return err
	}
	defer freeNames()

	n := len(columns)
	colsMem := C.malloc(C.size_t(n) * C.size_t(unsafe.Sizeof(C.velr_arrow_chunks{})))
	if colsMem == nil {
		return newError(errErr, "failed to allocate Arrow chunk descriptors")
	}
	defer C.free(colsMem)
	rawColsPtr := (*C.velr_arrow_chunks)(colsMem)
	rawCols := unsafe.Slice(rawColsPtr, n)

	var frees []func()
	defer func() {
		for _, free := range frees {
			free()
		}
	}()

	for i, column := range columns {
		if len(column.Chunks) == 0 {
			return argumentErrorf("Arrow column %q has no chunks", column.Name)
		}
		chunkCount := len(column.Chunks)
		schemasMem := C.malloc(C.size_t(chunkCount) * C.size_t(unsafe.Sizeof(uintptr(0))))
		arraysMem := C.malloc(C.size_t(chunkCount) * C.size_t(unsafe.Sizeof(uintptr(0))))
		if schemasMem == nil || arraysMem == nil {
			if schemasMem != nil {
				C.free(schemasMem)
			}
			if arraysMem != nil {
				C.free(arraysMem)
			}
			return newError(errErr, "failed to allocate Arrow chunk pointer arrays")
		}
		frees = append(frees, func() {
			C.free(schemasMem)
			C.free(arraysMem)
		})
		schemasPtr := (**C.struct_ArrowSchema)(schemasMem)
		arraysPtr := (**C.struct_ArrowArray)(arraysMem)
		schemas := unsafe.Slice(schemasPtr, chunkCount)
		arrays := unsafe.Slice(arraysPtr, chunkCount)
		for j, chunk := range column.Chunks {
			if chunk.Schema == nil {
				return argumentErrorf("Arrow column %q chunk %d schema pointer is nil", column.Name, j)
			}
			if chunk.Array == nil {
				return argumentErrorf("Arrow column %q chunk %d array pointer is nil", column.Name, j)
			}
			schemas[j] = (*C.struct_ArrowSchema)(chunk.Schema)
			arrays[j] = (*C.struct_ArrowArray)(chunk.Array)
		}
		rawCols[i].schemas = schemasPtr
		rawCols[i].arrays = arraysPtr
		rawCols[i].chunk_count = C.size_t(chunkCount)
	}

	var errPtr *C.char
	if db != nil {
		err = rt.rcToErr(C.velr_go_bind_arrow_chunks(rt.api, db, clogical, rawColsPtr, names, C.size_t(n), &errPtr), errPtr)
	} else {
		err = rt.rcToErr(C.velr_go_tx_bind_arrow_chunks(rt.api, tx, clogical, rawColsPtr, names, C.size_t(n), &errPtr), errPtr)
	}
	runtime.KeepAlive(columns)
	return err
}

func arrowNameViewsFromColumns(columns []ArrowColumn) (*C.velr_strview, func(), error) {
	names := make([]string, len(columns))
	for i, column := range columns {
		names[i] = column.Name
	}
	return arrowNameViews(names)
}

func arrowNameViewsFromChunkColumns(columns []ArrowColumnChunks) (*C.velr_strview, func(), error) {
	names := make([]string, len(columns))
	for i, column := range columns {
		names[i] = column.Name
	}
	return arrowNameViews(names)
}

func arrowNameViews(names []string) (*C.velr_strview, func(), error) {
	mem := C.malloc(C.size_t(len(names)) * C.size_t(unsafe.Sizeof(C.velr_strview{})))
	if mem == nil {
		return nil, nil, newError(errErr, "failed to allocate Arrow column names")
	}
	viewsPtr := (*C.velr_strview)(mem)
	views := unsafe.Slice(viewsPtr, len(names))
	var frees []func()
	freeAll := func() {
		for _, free := range frees {
			free()
		}
		C.free(mem)
	}
	for i, name := range names {
		if name == "" {
			freeAll()
			return nil, nil, argumentErrorf("Arrow column name at index %d is empty", i)
		}
		view, free, err := strviewFromString(name)
		if err != nil {
			freeAll()
			return nil, nil, fmt.Errorf("Arrow column name %q: %w", name, err)
		}
		views[i] = view
		frees = append(frees, free)
	}
	return viewsPtr, freeAll, nil
}

// BeginTx starts an explicit transaction.
func (db *DB) BeginTx() (*Tx, error) {
	ptr, err := db.dbPtr()
	if err != nil {
		return nil, err
	}
	defer db.h.unlock(db)
	var out *C.velr_tx
	var errPtr *C.char
	if err := db.rt.rcToErr(C.velr_go_tx_begin(db.rt.api, ptr, &out, &errPtr), errPtr); err != nil {
		return nil, err
	}
	if out == nil {
		return nil, newError(errErr, "velr_tx_begin returned null transaction")
	}
	return newTx(db.rt, out, db.h, db), nil
}

// Transaction runs fn, committing on nil and rolling back on an error or
// panic. The callback must not commit, roll back, or close the transaction itself. Its
// result handles must be consumed and closed before it returns. Callback and
// commit errors are returned, joined with any rollback failure. A panic
// propagates after cleanup. The transaction always closes; an escaped result
// becomes unusable and must still be closed to release its resources.
func (db *DB) Transaction(fn func(*Tx) error) (err error) {
	tx, err := db.BeginTx()
	if err != nil {
		return err
	}
	defer tx.Close()
	committed := false
	defer func() {
		if !committed {
			if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, ErrTxDone) {
				err = errors.Join(err, fmt.Errorf("rollback transaction: %w", rollbackErr))
			}
		}
	}()
	if err = fn(tx); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	committed = true
	return nil
}

// Explain builds an explain trace without executing the query.
func (db *DB) Explain(cypher string) (*ExplainTrace, error) {
	ptr, err := db.dbPtr()
	if err != nil {
		return nil, err
	}
	defer db.h.unlock(db)
	return db.explain(ptr, cypher, false)
}

// ExplainWithParams builds an explain trace for cypher using the named values
// in params. Parameter names omit the leading $. Values use the same supported
// types as ExecOneWithParams. Close the returned owned trace when finished.
// Invalid parameters, query planning failures, and runtimes without
// parameterized explain support return an error. Explain does not execute the
// query or accept cancellation controls.
func (db *DB) ExplainWithParams(cypher string, params Params) (*ExplainTrace, error) {
	ptr, err := db.dbPtr()
	if err != nil {
		return nil, err
	}
	defer db.h.unlock(db)
	if C.velr_go_has_explain_with_params(db.rt.api) == 0 {
		return nil, newError(errState, "loaded Velr runtime does not support parameterized explain")
	}
	ccypher, free, err := cString(cypher, "openCypher")
	if err != nil {
		return nil, err
	}
	defer free()
	raw, err := db.rt.makeQueryOptions(QueryOptions{Params: params}, cypher)
	if err != nil {
		return nil, err
	}
	defer raw.close()
	if raw.params == nil {
		// The parameterized explain ABI requires a parameter handle even for
		// an empty map. Keep its planning path and feature prerequisites intact.
		raw.params = C.velr_go_query_params_new(db.rt.api)
		if raw.params == nil {
			return nil, newError(errErr, "velr_query_params_new returned null")
		}
		raw.raw.params = raw.params
	}
	var out *C.velr_explain_trace
	var errPtr *C.char
	if err := db.rt.rcToErr(C.velr_go_explain_with_params(db.rt.api, ptr, ccypher, raw.raw.params, &out, &errPtr), errPtr); err != nil {
		return nil, err
	}
	if out == nil {
		return nil, newError(errErr, "parameterized explain returned null trace")
	}
	return newExplainTrace(db.rt, out), nil
}

// ExplainAnalyze returns plan diagnostics. Planning may evaluate intermediate
// steps in a rollback scope. Graph changes do not persist. The trace has no
// actual execution timings or row counts. Close the returned trace when done.
func (db *DB) ExplainAnalyze(cypher string) (*ExplainTrace, error) {
	ptr, err := db.dbPtr()
	if err != nil {
		return nil, err
	}
	defer db.h.unlock(db)
	return db.explain(ptr, cypher, true)
}

func (db *DB) explain(ptr *C.velr_db, cypher string, analyze bool) (*ExplainTrace, error) {
	ccypher, free, err := cString(cypher, "openCypher")
	if err != nil {
		return nil, err
	}
	defer free()

	var out *C.velr_explain_trace
	var errPtr *C.char
	if analyze {
		err = db.rt.rcToErr(C.velr_go_explain_analyze(db.rt.api, ptr, ccypher, &out, &errPtr), errPtr)
	} else {
		err = db.rt.rcToErr(C.velr_go_explain(db.rt.api, ptr, ccypher, &out, &errPtr), errPtr)
	}
	if err != nil {
		return nil, err
	}
	if out == nil {
		return nil, newError(errErr, "explain returned null trace")
	}
	return newExplainTrace(db.rt, out), nil
}

// Stream is a streaming query result. Keep its connection open, close each
// produced table and its cursors, then close the stream. Execution can fail
// while advancing tables or fetching rows.
type Stream struct {
	rt      *nativeRuntime
	h       *nativeHandle
	ptr     *C.velr_stream
	control *nativeQueryControl
	owner   any
}

func newStream(rt *nativeRuntime, ptr *C.velr_stream, control *nativeQueryControl, parent *nativeHandle, owner any) *Stream {
	conn := parent.conn
	h := newNativeHandle(conn, parent, func() { C.velr_go_exec_close(rt.api, ptr); control.release() })
	conn.streams++
	h.onRelease = func() { conn.streams-- }
	stream := &Stream{control: control, rt: rt, ptr: ptr, h: h, owner: owner}
	runtime.SetFinalizer(stream, (*Stream).finalize)
	return stream
}

func (s *Stream) finalize() {
	_ = s.Close()
}

func (s *Stream) streamPtr() (*C.velr_stream, error) {
	if err := s.h.acquireContext(s.control.context(), "stream"); err != nil {
		return nil, err
	}
	return s.ptr, nil
}

// NextTable returns the next table, or nil when the stream is exhausted.
// It returns an *Error if query execution fails while advancing the stream.
func (s *Stream) NextTable() (*Table, error) {
	ptr, err := s.streamPtr()
	if err != nil {
		return nil, err
	}
	defer s.h.unlock(s)
	var out *C.velr_table
	var has C.int
	var errPtr *C.char
	s.control.signal()
	if err := s.rt.rcToErr(C.velr_go_stream_next_table(s.rt.api, ptr, &out, &has, &errPtr), errPtr); err != nil {
		return nil, err
	}
	if has == 0 {
		return nil, nil
	}
	if out == nil {
		return nil, newError(errErr, "stream returned null table")
	}
	return newTable(s.rt, out, s.control.retain(), s.h, s), nil
}

// Close invalidates the stream and its tables and cursors. Close those handles
// to release their native resources and finish native stream cleanup. Repeated
// calls are safe.
func (s *Stream) Close() error {
	if s.h == nil {
		return nil
	}
	s.h.conn.mu.Lock()
	defer s.h.unlock(s)
	runtime.SetFinalizer(s, nil)
	s.h.closeLocked()
	s.owner = nil
	return nil
}

// Table is one result table. Keep its producing connection, transaction,
// and stream alive while using it. Close row cursors before the table, then
// close the table explicitly. Collected cells and Go values own their data.
type Table struct {
	rt          *nativeRuntime
	h           *nativeHandle
	ptr         *C.velr_table
	control     *nativeQueryControl
	owner       any
	columnNames []string
}

func newTable(rt *nativeRuntime, ptr *C.velr_table, control *nativeQueryControl, parent *nativeHandle, owner any) *Table {
	h := newNativeHandle(parent.conn, parent, func() { C.velr_go_table_close(rt.api, ptr); control.release() })
	table := &Table{control: control, rt: rt, ptr: ptr, h: h, owner: owner}
	runtime.SetFinalizer(table, (*Table).finalize)
	return table
}

func (t *Table) finalize() {
	_ = t.Close()
}

func (t *Table) tablePtr() (*C.velr_table, error) {
	return t.tablePtrContext(context.Background())
}

func (t *Table) tablePtrContext(ctx context.Context) (*C.velr_table, error) {
	if err := t.h.acquireContext(ctx, "table"); err != nil {
		return nil, err
	}
	return t.ptr, nil
}

// Close invalidates the table and its cursor. Close the cursor to finish
// releasing native table resources. Repeated calls are safe; collected cells
// and Go values remain usable.
func (t *Table) Close() error {
	if t.h == nil {
		return nil
	}
	t.h.conn.mu.Lock()
	defer t.h.unlock(t)
	runtime.SetFinalizer(t, nil)
	t.h.closeLocked()
	t.owner = nil
	return nil
}

// ColumnCount returns the number of result columns.
func (t *Table) ColumnCount() (int, error) {
	ptr, err := t.tablePtr()
	if err != nil {
		return 0, err
	}
	defer t.h.unlock(t)
	return int(C.velr_go_table_column_count(t.rt.api, ptr)), nil
}

// ColumnNames returns result column names.
func (t *Table) ColumnNames() ([]string, error) {
	ptr, err := t.tablePtr()
	if err != nil {
		return nil, err
	}
	defer t.h.unlock(t)
	if t.columnNames != nil {
		return append([]string(nil), t.columnNames...), nil
	}
	count := int(C.velr_go_table_column_count(t.rt.api, ptr))
	names := make([]string, 0, count)
	for i := 0; i < count; i++ {
		var data *C.uint8_t
		var length C.size_t
		rc := C.velr_go_table_column_name(t.rt.api, ptr, C.size_t(i), &data, &length)
		if int(rc) != int(C.VELR_GO_OK) {
			return nil, newError(int(rc), "failed to fetch column name")
		}
		name, err := strviewToString(C.velr_strview{ptr: data, len: length}, "column name")
		if err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	t.columnNames = append([]string(nil), names...)
	return names, nil
}

// Rows opens a cursor. Keep the table and its producing handles open until
// the cursor closes. Fetch errors can occur after this call succeeds; close
// the cursor on success, error, and early exit.
func (t *Table) Rows() (*Rows, error) {
	ptr, err := t.tablePtrContext(t.control.context())
	if err != nil {
		return nil, err
	}
	defer t.h.unlock(t)
	if t.h.children != 0 {
		return nil, busyError("close the active row cursor before opening another cursor or exporting Arrow")
	}
	count := int(C.velr_go_table_column_count(t.rt.api, ptr))
	var out *C.velr_rows
	var errPtr *C.char
	t.control.signal()
	if err := t.rt.rcToErr(C.velr_go_table_rows_open(t.rt.api, ptr, &out, &errPtr), errPtr); err != nil {
		return nil, err
	}
	if out == nil {
		return nil, newError(errErr, "velr_table_rows_open returned null rows")
	}
	return newRows(t.rt, out, count, t.control.retain(), t.h, t)
}

// ForEachRow visits every row and closes the row cursor afterwards.
func (t *Table) ForEachRow(fn func([]Cell) error) error {
	rows, err := t.Rows()
	if err != nil {
		return err
	}
	defer rows.Close()
	for {
		row, err := rows.Next()
		if err != nil {
			return err
		}
		if row == nil {
			return nil
		}
		if err := fn(row); err != nil {
			return err
		}
	}
}

// Collect returns every row as cells.
func (t *Table) Collect() ([][]Cell, error) {
	var out [][]Cell
	err := t.ForEachRow(func(row []Cell) error {
		copied := append([]Cell(nil), row...)
		out = append(out, copied)
		return nil
	})
	return out, err
}

// ToObjects collects all rows in memory as maps keyed by column name.
// Use unique result aliases; Cypher rejects duplicate result column names.
// Values follow Cell.Value, including exact int64 JSON integers. The temporary row
// cursor closes on success and failure; the caller still owns the table.
func (t *Table) ToObjects() ([]map[string]any, error) {
	names, err := t.ColumnNames()
	if err != nil {
		return nil, err
	}
	var out []map[string]any
	err = t.ForEachRow(func(row []Cell) error {
		object := make(map[string]any, len(row))
		for i, cell := range row {
			name := fmt.Sprint(i)
			if i < len(names) {
				name = names[i]
			}
			object[name] = cell.Value()
		}
		out = append(out, object)
		return nil
	})
	return out, err
}

// ToArrowIPC exports the table as owned Arrow IPC file/Feather v2 bytes.
// The returned slice remains usable after the table and its parent handles
// close. Export can materialize the entire result and use memory proportional
// to its size.
//
// Column types are inferred per result. Numeric columns may be integers or
// floating-point; incompatible mixed value kinds are rendered as strings.
// Cypher lists, maps, nodes, relationships, and paths become JSON strings in
// Arrow UTF-8 columns rather than nested Arrow arrays. Null values remain
// null; empty/all-null columns use UTF-8 strings. Inspect the exported schema
// before choosing application data types.
//
// Returns an error for a closed table, row-reading, conversion, or IPC export
// failure. The loaded runtime must support Arrow IPC export.
func (t *Table) ToArrowIPC() ([]byte, error) {
	defer runtime.KeepAlive(t)
	ptr, err := t.tablePtrContext(t.control.context())
	if err != nil {
		return nil, err
	}
	defer t.h.unlock(t)
	if t.h.children != 0 {
		return nil, busyError("close the active row cursor before opening another cursor or exporting Arrow")
	}
	var out *C.uint8_t
	var length C.size_t
	var errPtr *C.char
	t.control.signal()
	if err := t.rt.rcToErr(C.velr_go_table_ipc_file_malloc(t.rt.api, ptr, &out, &length, &errPtr), errPtr); err != nil {
		return nil, err
	}
	return t.rt.copyOwnedBytes(out, length, "Arrow IPC buffer")
}

// Rows is a streaming row cursor.
type Rows struct {
	rt          *nativeRuntime
	h           *nativeHandle
	ptr         *C.velr_rows
	buffer      *C.velr_cell
	control     *nativeQueryControl
	owner       any
	columnCount int
}

func newRows(rt *nativeRuntime, ptr *C.velr_rows, columnCount int, control *nativeQueryControl, parent *nativeHandle, owner any) (*Rows, error) {
	var buffer *C.velr_cell
	if columnCount > 0 {
		buffer = (*C.velr_cell)(C.calloc(C.size_t(columnCount), C.size_t(unsafe.Sizeof(C.velr_cell{}))))
		if buffer == nil {
			C.velr_go_rows_close(rt.api, ptr)
			control.release()
			return nil, newError(errErr, "could not allocate native row buffer")
		}
	}
	h := newNativeHandle(parent.conn, parent, func() {
		C.velr_go_rows_close(rt.api, ptr)
		C.free(unsafe.Pointer(buffer))
		control.release()
	})
	rows := &Rows{control: control, rt: rt, ptr: ptr, buffer: buffer, columnCount: columnCount, h: h, owner: owner}
	runtime.SetFinalizer(rows, (*Rows).finalize)
	return rows, nil
}

func (r *Rows) finalize() {
	_ = r.Close()
}

func (r *Rows) rowsPtr() (*C.velr_rows, error) {
	if err := r.h.acquireContext(r.control.context(), "row cursor"); err != nil {
		return nil, err
	}
	return r.ptr, nil
}

// Next returns the next row, or nil at EOF.
// It returns an *Error if query execution fails while fetching the row.
func (r *Rows) Next() ([]Cell, error) {
	defer runtime.KeepAlive(r)
	ptr, err := r.rowsPtr()
	if err != nil {
		return nil, err
	}
	defer r.h.unlock(r)
	var written C.size_t
	var errPtr *C.char
	r.control.signal()
	rc := C.velr_go_rows_next(r.rt.api, ptr, r.buffer, C.size_t(r.columnCount), &written, &errPtr)
	if rc == 0 {
		return nil, nil
	}
	if rc < 0 {
		return nil, r.rt.rcToErr(C.velr_code(rc), errPtr)
	}
	if written > C.size_t(r.columnCount) {
		return nil, newError(errErr, "Velr row wrote more cells than the result column count")
	}
	row := make([]Cell, 0, int(written))
	buf := unsafe.Slice(r.buffer, int(written))
	for i := 0; i < int(written); i++ {
		cell, err := cellFromRaw(buf[i])
		if err != nil {
			return nil, err
		}
		row = append(row, cell)
	}
	return row, nil
}

// NextInto scans the next row into destination pointers.
//
// It returns false at EOF. The number of destinations must match the row width.
func (r *Rows) NextInto(dest ...any) (bool, error) {
	row, err := r.Next()
	if err != nil {
		return false, err
	}
	if row == nil {
		return false, nil
	}
	if err := Scan(row, dest...); err != nil {
		return false, err
	}
	return true, nil
}

// Close releases the row cursor. It is safe to call more than once.
func (r *Rows) Close() error {
	if r.h == nil {
		return nil
	}
	r.h.conn.mu.Lock()
	defer r.h.unlock(r)
	runtime.SetFinalizer(r, nil)
	r.h.closeLocked()
	r.owner = nil
	return nil
}

// Tx is an explicit Velr transaction.
type Tx struct {
	rt         *nativeRuntime
	h          *nativeHandle
	ptr        *C.velr_tx
	owner      any
	savepoints *savepointStates
}

type savepointState struct {
	name string
	ptr  *C.velr_sp
	h    *nativeHandle
}

type savepointStates struct{ records []savepointState }

func newTx(rt *nativeRuntime, ptr *C.velr_tx, parent *nativeHandle, owner any) *Tx {
	conn := parent.conn
	named := &savepointStates{}
	h := newNativeHandle(conn, parent, func() {
		for i := len(named.records) - 1; i >= 0; i-- {
			named.records[i].h.closeLocked()
		}
		named.records = nil
		C.velr_go_tx_close(rt.api, ptr)
	})
	conn.txs++
	h.onRelease = func() { conn.txs-- }
	tx := &Tx{rt: rt, ptr: ptr, h: h, owner: owner, savepoints: named}
	runtime.SetFinalizer(tx, (*Tx).finalize)
	return tx
}

func (tx *Tx) finalize() {
	_ = tx.Close()
}

func (tx *Tx) txPtr() (*C.velr_tx, error) {
	return tx.txPtrContext(context.Background())
}

func (tx *Tx) txPtrContext(ctx context.Context) (*C.velr_tx, error) {
	if err := tx.h.acquireContext(ctx, "transaction"); err != nil {
		return nil, err
	}
	if tx.h.streams != 0 {
		tx.h.unlock(tx)
		return nil, busyError("close the active transaction stream before using the transaction")
	}
	return tx.ptr, nil
}

// Exec executes Cypher inside the transaction.
//
// Query failures return an *Error. Further query failures can be returned by
// TxStream.NextTable or Rows.Next while consuming the results. Close the stream
// when finished.
func (tx *Tx) Exec(cypher string, options ...QueryOptions) (*TxStream, error) {
	return tx.ExecContext(context.Background(), cypher, options...)
}

// ExecContext executes Cypher inside the transaction and returns a result stream.
// The context covers execution and table and row reads. Close the stream and
// its results when finished. Check interruptions with errors.Is and
// context.Canceled or context.DeadlineExceeded.
// If cancellation ends the transaction, start a new one before running more queries.
func (tx *Tx) ExecContext(ctx context.Context, cypher string, options ...QueryOptions) (*TxStream, error) {
	ptr, err := tx.txPtrContext(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.h.unlock(tx)
	control, err := tx.rt.newQueryControl(ctx)
	if err != nil {
		return nil, err
	}
	defer control.release()

	ccypher, free, err := cString(cypher, "openCypher")
	if err != nil {
		return nil, err
	}
	defer free()

	opts, hasOpts, err := pickOptions(options)
	if err != nil {
		return nil, err
	}
	var rawOpts *rawQueryOptions
	if hasOpts || control != nil {
		rawOpts, err = tx.rt.makeQueryOptions(opts, cypher)
		if err != nil {
			return nil, err
		}
		defer rawOpts.close()
	}

	var out *C.velr_stream_tx
	var errPtr *C.char
	if control != nil {
		control.signal()
		err = tx.rt.rcToErr(C.velr_go_tx_exec_start_with_control(tx.rt.api, ptr, ccypher, &rawOpts.raw, control.ptr, &out, &errPtr), errPtr)
	} else if hasOpts {
		err = tx.rt.rcToErr(C.velr_go_tx_exec_start_with_options(tx.rt.api, ptr, ccypher, &rawOpts.raw, &out, &errPtr), errPtr)
	} else {
		err = tx.rt.rcToErr(C.velr_go_tx_exec_start(tx.rt.api, ptr, ccypher, &out, &errPtr), errPtr)
	}
	if err != nil {
		return nil, err
	}
	if out == nil {
		return nil, newError(errErr, "velr_tx_exec_start returned null stream")
	}
	return newTxStream(tx.rt, out, control.retain(), tx.h, tx), nil
}

// ExecOne executes Cypher inside the transaction and requires exactly one
// table. Zero or multiple tables return an error. Read and close the returned
// table before ending the transaction; row reads can also return query errors.
func (tx *Tx) ExecOne(cypher string, options ...QueryOptions) (*Table, error) {
	return tx.ExecOneContext(context.Background(), cypher, options...)
}

// ExecOneContext executes Cypher inside the transaction and returns exactly one result table.
// The context covers execution and row reads. Close the table when finished.
// Check interruptions with errors.Is and context.Canceled or context.DeadlineExceeded.
func (tx *Tx) ExecOneContext(ctx context.Context, cypher string, options ...QueryOptions) (*Table, error) {
	stream, err := tx.ExecContext(ctx, cypher, options...)
	if err != nil {
		return nil, err
	}
	defer stream.Close()
	first, err := stream.NextTable()
	if err != nil {
		return nil, err
	}
	if first == nil {
		return nil, resultTableError("NoResultTables")
	}
	second, err := stream.NextTable()
	if err != nil {
		_ = first.Close()
		return nil, err
	}
	if second != nil {
		_ = first.Close()
		_ = second.Close()
		return nil, resultTableError("MultipleResultTables")
	}
	if err := tx.h.acquireContext(ctx, "transaction"); err != nil {
		first.Close()
		return nil, err
	}
	first.h.reparentLocked(tx.h)
	first.owner = tx
	tx.h.unlock(tx)
	return first, nil
}

// Run executes Cypher inside the transaction and discards result tables.
func (tx *Tx) Run(cypher string, options ...QueryOptions) error {
	return tx.RunContext(context.Background(), cypher, options...)
}

// RunContext executes Cypher inside the transaction and discards the results.
// An interrupted query reports context.Canceled or context.DeadlineExceeded via errors.Is.
// If cancellation ends the transaction, start a new one before running more queries.
func (tx *Tx) RunContext(ctx context.Context, cypher string, options ...QueryOptions) error {
	ptr, err := tx.txPtrContext(ctx)
	if err != nil {
		return err
	}
	defer tx.h.unlock(tx)
	control, err := tx.rt.newQueryControl(ctx)
	if err != nil {
		return err
	}
	defer control.release()

	ccypher, free, err := cString(cypher, "openCypher")
	if err != nil {
		return err
	}
	defer free()

	opts, hasOpts, err := pickOptions(options)
	if err != nil {
		return err
	}

	var rawOpts *rawQueryOptions
	if hasOpts || control != nil {
		rawOpts, err = tx.rt.makeQueryOptions(opts, cypher)
		if err != nil {
			return err
		}
		defer rawOpts.close()
	}

	var errPtr *C.char
	if control != nil {
		control.signal()
		err = tx.rt.rcToErr(C.velr_go_tx_run_with_control(tx.rt.api, ptr, ccypher, &rawOpts.raw, control.ptr, &errPtr), errPtr)
	} else if hasOpts {
		err = tx.rt.rcToErr(C.velr_go_tx_run_with_options(tx.rt.api, ptr, ccypher, &rawOpts.raw, &errPtr), errPtr)
	} else {
		err = tx.rt.rcToErr(C.velr_go_tx_run(tx.rt.api, ptr, ccypher, &errPtr), errPtr)
	}
	return err
}

// Query executes Cypher inside the transaction and converts the single table to objects.
// Use unique result aliases; Cypher rejects duplicate result column names.
func (tx *Tx) Query(cypher string, options ...QueryOptions) ([]map[string]any, error) {
	return tx.QueryContext(context.Background(), cypher, options...)
}

// QueryContext executes Cypher and converts a single table to row objects.
// The context covers execution and all row reads.
// Check interruptions with errors.Is and context.Canceled or context.DeadlineExceeded.
func (tx *Tx) QueryContext(ctx context.Context, cypher string, options ...QueryOptions) ([]map[string]any, error) {
	table, err := tx.ExecOneContext(ctx, cypher, options...)
	if err != nil {
		return nil, err
	}
	defer table.Close()
	return table.ToObjects()
}

// ExecWithParams executes Cypher inside the transaction with named parameters.
func (tx *Tx) ExecWithParams(cypher string, params Params) (*TxStream, error) {
	return tx.Exec(cypher, QueryOptions{Params: params})
}

// ExecOneWithParams executes Cypher with named parameters and requires exactly one table.
func (tx *Tx) ExecOneWithParams(cypher string, params Params) (*Table, error) {
	return tx.ExecOne(cypher, QueryOptions{Params: params})
}

// RunWithParams executes Cypher inside the transaction with named parameters.
func (tx *Tx) RunWithParams(cypher string, params Params) error {
	return tx.Run(cypher, QueryOptions{Params: params})
}

// QueryWithParams executes Cypher with named parameters and returns row objects.
func (tx *Tx) QueryWithParams(cypher string, params Params) ([]map[string]any, error) {
	return tx.Query(cypher, QueryOptions{Params: params})
}

// BindArrowIPC binds Arrow IPC file bytes under a logical table name inside the transaction.
func (tx *Tx) BindArrowIPC(logical string, ipc []byte) error {
	ptr, err := tx.txPtr()
	if err != nil {
		return err
	}
	defer tx.h.unlock(tx)
	if len(ipc) == 0 {
		return argumentErrorf("Arrow IPC bytes cannot be empty")
	}
	clogical, free, err := cString(logical, "logical table name")
	if err != nil {
		return err
	}
	defer free()
	var errPtr *C.char
	return tx.rt.rcToErr(C.velr_go_tx_bind_arrow_ipc(tx.rt.api, ptr, clogical, (*C.uint8_t)(unsafe.Pointer(&ipc[0])), C.size_t(len(ipc)), &errPtr), errPtr)
}

// BindArrow binds C Data Interface columns inside the transaction. Ownership
// of every ArrowArray transfers on success or failure of the native call; do
// not release or reuse arrays afterwards. Schemas and names are borrowed only
// during the call. Query with UNWIND BIND('name') AS row.
func (tx *Tx) BindArrow(logical string, columns []ArrowColumn) error {
	ptr, err := tx.txPtr()
	if err != nil {
		return err
	}
	defer tx.h.unlock(tx)
	return tx.rt.bindArrow(nil, ptr, logical, columns)
}

// BindArrowChunks binds chunked C Data Interface columns in the transaction.
// Array release ownership transfers on success or failure of the native call;
// schemas and names are borrowed during the call. Do not reuse released arrays.
func (tx *Tx) BindArrowChunks(logical string, columns []ArrowColumnChunks) error {
	ptr, err := tx.txPtr()
	if err != nil {
		return err
	}
	defer tx.h.unlock(tx)
	return tx.rt.bindArrowChunks(nil, ptr, logical, columns)
}

// Explain builds an explain trace inside the transaction.
func (tx *Tx) Explain(cypher string) (*ExplainTrace, error) {
	ptr, err := tx.txPtr()
	if err != nil {
		return nil, err
	}
	defer tx.h.unlock(tx)
	return tx.explain(ptr, cypher, false)
}

// ExplainAnalyze returns plan diagnostics inside the transaction. Graph
// changes do not persist, even if the transaction commits. The trace has no
// actual execution timings or row counts. Close the returned trace when done.
func (tx *Tx) ExplainAnalyze(cypher string) (*ExplainTrace, error) {
	ptr, err := tx.txPtr()
	if err != nil {
		return nil, err
	}
	defer tx.h.unlock(tx)
	return tx.explain(ptr, cypher, true)
}

func (tx *Tx) explain(ptr *C.velr_tx, cypher string, analyze bool) (*ExplainTrace, error) {
	ccypher, free, err := cString(cypher, "openCypher")
	if err != nil {
		return nil, err
	}
	defer free()
	var out *C.velr_explain_trace
	var errPtr *C.char
	if analyze {
		err = tx.rt.rcToErr(C.velr_go_tx_explain_analyze(tx.rt.api, ptr, ccypher, &out, &errPtr), errPtr)
	} else {
		err = tx.rt.rcToErr(C.velr_go_tx_explain(tx.rt.api, ptr, ccypher, &out, &errPtr), errPtr)
	}
	if err != nil {
		return nil, err
	}
	if out == nil {
		return nil, newError(errErr, "transaction explain returned null trace")
	}
	return newExplainTrace(tx.rt, out), nil
}

// Savepoint creates an anonymous scoped savepoint. Release preserves changes;
// Rollback and Close discard changes after it and release the scope. Complete
// scopes newest first and close result handles before completing a scope.
// Conflicts return ErrConnBusy. Savepoints require explicit completion;
// garbage collection does not roll them back. Tx.Close cleans up any remaining
// scopes. Commit and Rollback return ErrConnBusy while anonymous scopes remain.
func (tx *Tx) Savepoint() (*Savepoint, error) {
	ptr, err := tx.txPtr()
	if err != nil {
		return nil, err
	}
	defer tx.h.unlock(tx)
	var out *C.velr_sp
	var errPtr *C.char
	if err := tx.rt.rcToErr(C.velr_go_tx_savepoint(tx.rt.api, ptr, &out, &errPtr), errPtr); err != nil {
		return nil, err
	}
	if out == nil {
		return nil, newError(errErr, "velr_tx_savepoint returned null savepoint")
	}
	return newSavepoint(tx.rt, out, "", tx), nil
}

// SavepointNamed creates a transaction-owned named savepoint. Complete scopes
// newest first after closing result handles; conflicts return ErrConnBusy.
// RollbackTo retains its named target and discards newer named scopes. Close
// rolls back and releases its scope. Garbage collection does not complete a
// savepoint. Commit and Rollback release surviving named scopes; Tx.Close rolls
// them back. Close the transaction when finished.
func (tx *Tx) SavepointNamed(name string) (*Savepoint, error) {
	_, err := tx.txPtr()
	if err != nil {
		return nil, err
	}
	defer tx.h.unlock(tx)
	return tx.savepointNamedLocked(name)
}

func (tx *Tx) savepointNamedLocked(name string) (*Savepoint, error) {
	cname, free, err := cString(name, "savepoint name")
	if err != nil {
		return nil, err
	}
	defer free()
	var out *C.velr_sp
	var errPtr *C.char
	if err := tx.rt.rcToErr(C.velr_go_tx_savepoint_named(tx.rt.api, tx.ptr, cname, &out, &errPtr), errPtr); err != nil {
		return nil, err
	}
	if out == nil {
		return nil, newError(errErr, "velr_tx_savepoint_named returned null savepoint")
	}
	sp := newSavepoint(tx.rt, out, name, tx)
	return sp, nil
}

// RollbackTo rolls back to a named savepoint and keeps that savepoint active.
func (tx *Tx) RollbackTo(name string) error {
	ptr, err := tx.txPtr()
	if err != nil {
		return err
	}
	defer tx.h.unlock(tx)
	if tx.h.children != 0 {
		return busyError("close transaction results and anonymous savepoints before RollbackTo")
	}
	for _, record := range tx.savepoints.records {
		if record.name == "" {
			return busyError("close anonymous savepoints before RollbackTo")
		}
	}
	cname, free, err := cString(name, "savepoint name")
	if err != nil {
		return err
	}
	defer free()
	var errPtr *C.char
	if err := tx.rt.rcToErr(C.velr_go_tx_rollback_to(tx.rt.api, ptr, cname, &errPtr), errPtr); err != nil {
		return err
	}
	// The native operation removed these SQL savepoints. Release each stale
	// wrapper before recreating the target: release marks it consumed even
	// when SQLite reports that its old name no longer exists.
	records := tx.savepoints.records
	for i := len(records) - 1; i >= 0; i-- {
		record := records[i]
		var ignored *C.char
		_ = tx.rt.rcToErr(C.velr_go_sp_release(tx.rt.api, record.ptr, &ignored), ignored)
		record.h.drop = nil
		record.h.closeLocked()
		if record.name == name {
			tx.savepoints.records = records[:i]
			break
		}
	}
	_, err = tx.savepointNamedLocked(name)
	return err
}

// ReleaseSavepoint releases the most recently created active named savepoint.
func (tx *Tx) ReleaseSavepoint(name string) error {
	_, err := tx.txPtr()
	if err != nil {
		return err
	}
	defer tx.h.unlock(tx)
	if tx.h.children != 0 {
		return busyError("close transaction results before releasing a savepoint")
	}
	records := tx.savepoints.records
	if len(records) == 0 {
		return newError(errState, "no active named savepoints")
	}
	record := records[len(records)-1]
	if record.name != name || name == "" {
		return busyError("ReleaseSavepoint requires the most recent active named savepoint")
	}
	return tx.releaseNamedLocked(len(records) - 1)
}

func (tx *Tx) releaseNamedLocked(index int) error {
	record := tx.savepoints.records[index]
	tx.savepoints.records = append(tx.savepoints.records[:index], tx.savepoints.records[index+1:]...)
	var errPtr *C.char
	err := tx.rt.rcToErr(C.velr_go_sp_release(tx.rt.api, record.ptr, &errPtr), errPtr)
	record.h.drop = nil
	record.h.closeLocked()
	return err
}

func (tx *Tx) finish(commit bool) error {
	if err := tx.h.acquire("transaction"); err != nil {
		return err
	}
	defer tx.h.unlock(tx)
	if tx.h.children != 0 {
		return busyError("close transaction results and anonymous savepoints before committing or rolling back")
	}
	for _, record := range tx.savepoints.records {
		if record.name == "" {
			return busyError("close anonymous savepoints before committing or rolling back")
		}
	}
	for len(tx.savepoints.records) != 0 {
		if err := tx.releaseNamedLocked(len(tx.savepoints.records) - 1); err != nil {
			return err
		}
	}
	var errPtr *C.char
	var rc C.velr_code
	if commit {
		rc = C.velr_go_tx_commit(tx.rt.api, tx.ptr, &errPtr)
	} else {
		rc = C.velr_go_tx_rollback(tx.rt.api, tx.ptr, &errPtr)
	}
	tx.h.drop = nil // Native commit/rollback consumes the transaction on error too.
	tx.h.cause = ErrTxDone
	tx.h.closeLocked()
	tx.owner = nil
	runtime.SetFinalizer(tx, nil)
	return tx.rt.rcToErr(rc, errPtr)
}

// Commit commits and consumes the transaction, including on a native commit
// error. Close result handles and anonymous savepoints first; otherwise Commit
// returns ErrConnBusy without consuming the transaction. Named savepoints are
// released automatically. Later operations return ErrTxDone.
func (tx *Tx) Commit() error {
	return tx.finish(true)
}

// Rollback rolls back and consumes the transaction, including on a native
// rollback error. Close result handles and anonymous savepoints first;
// otherwise Rollback returns ErrConnBusy without consuming the transaction.
// Named savepoints are released automatically. Later operations return ErrTxDone.
func (tx *Tx) Rollback() error {
	return tx.finish(false)
}

// Close invalidates the transaction and its result handles and savepoints.
// Close dependent result handles to finish native rollback and cleanup.
// Remaining savepoints are cleaned up in nesting order. Repeated calls are safe.
func (tx *Tx) Close() error {
	if tx.h == nil {
		return nil
	}
	tx.h.conn.mu.Lock()
	defer tx.h.unlock(tx)
	runtime.SetFinalizer(tx, nil)
	tx.h.closeLocked()
	tx.owner = nil
	return nil
}

// TxStream is a streaming query result inside a transaction.
type TxStream struct {
	rt      *nativeRuntime
	h       *nativeHandle
	ptr     *C.velr_stream_tx
	control *nativeQueryControl
	owner   any
}

func newTxStream(rt *nativeRuntime, ptr *C.velr_stream_tx, control *nativeQueryControl, parent *nativeHandle, owner any) *TxStream {
	h := newNativeHandle(parent.conn, parent, func() { C.velr_go_exec_tx_close(rt.api, ptr); control.release() })
	parent.streams++
	h.onRelease = func() { parent.streams-- }
	stream := &TxStream{control: control, rt: rt, ptr: ptr, h: h, owner: owner}
	runtime.SetFinalizer(stream, (*TxStream).finalize)
	return stream
}

func (s *TxStream) finalize() {
	_ = s.Close()
}

func (s *TxStream) streamPtr() (*C.velr_stream_tx, error) {
	if err := s.h.acquireContext(s.control.context(), "stream"); err != nil {
		return nil, err
	}
	return s.ptr, nil
}

// NextTable returns the next table, or nil when the stream is exhausted.
// It returns an *Error if query execution fails while advancing the stream.
func (s *TxStream) NextTable() (*Table, error) {
	ptr, err := s.streamPtr()
	if err != nil {
		return nil, err
	}
	defer s.h.unlock(s)
	var out *C.velr_table
	var has C.int
	var errPtr *C.char
	s.control.signal()
	if err := s.rt.rcToErr(C.velr_go_stream_tx_next_table(s.rt.api, ptr, &out, &has, &errPtr), errPtr); err != nil {
		return nil, err
	}
	if has == 0 {
		return nil, nil
	}
	if out == nil {
		return nil, newError(errErr, "transaction stream returned null table")
	}
	return newTable(s.rt, out, s.control.retain(), s.h, s), nil
}

// Close invalidates the transaction stream and its tables and cursors. Close
// those handles to finish native stream cleanup. Repeated calls are safe.
func (s *TxStream) Close() error {
	if s.h == nil {
		return nil
	}
	s.h.conn.mu.Lock()
	defer s.h.unlock(s)
	runtime.SetFinalizer(s, nil)
	s.h.closeLocked()
	s.owner = nil
	return nil
}

// Savepoint is a transaction-owned savepoint handle. Complete scopes explicitly
// in reverse creation order after closing transaction results. Garbage
// collection does not complete savepoints; Tx.Close cleans up remaining scopes.
type Savepoint struct {
	rt   *nativeRuntime
	h    *nativeHandle
	ptr  *C.velr_sp
	name string
	tx   *Tx
}

func newSavepoint(rt *nativeRuntime, ptr *C.velr_sp, name string, tx *Tx) *Savepoint {
	h := newNativeHandle(tx.h.conn, tx.h, func() { C.velr_go_sp_close(rt.api, ptr) })
	// The transaction owns native savepoint states in SQL nesting order.
	// A wrapper never finalizes an active SQL savepoint out of order.
	h.counted = false
	tx.h.children--
	sp := &Savepoint{rt: rt, ptr: ptr, name: name, tx: tx, h: h}
	tx.savepoints.records = append(tx.savepoints.records, savepointState{name: name, ptr: ptr, h: h})
	return sp
}

func (sp *Savepoint) forgetLocked() {
	records := sp.tx.savepoints.records
	for i, record := range records {
		if record.h == sp.h {
			sp.tx.savepoints.records = append(records[:i], records[i+1:]...)
			return
		}
	}
}

func (sp *Savepoint) finish(rollback bool) error {
	if err := sp.h.acquire("savepoint"); err != nil {
		return err
	}
	defer sp.h.unlock(sp)
	if sp.tx.h.children != 0 {
		return busyError("close transaction results before releasing a savepoint")
	}
	records := sp.tx.savepoints.records
	if len(records) == 0 || records[len(records)-1].h != sp.h {
		return busyError("release savepoints newest first")
	}
	var errPtr *C.char
	var rc C.velr_code
	if rollback {
		rc = C.velr_go_sp_rollback(sp.rt.api, sp.ptr, &errPtr)
	} else {
		rc = C.velr_go_sp_release(sp.rt.api, sp.ptr, &errPtr)
	}
	sp.forgetLocked()
	sp.h.drop = nil
	sp.h.closeLocked()
	sp.tx = nil
	return sp.rt.rcToErr(rc, errPtr)
}

// Release releases the savepoint. The savepoint is consumed.
func (sp *Savepoint) Release() error {
	return sp.finish(false)
}

// Rollback rolls back to the savepoint and releases it. The savepoint is consumed.
func (sp *Savepoint) Rollback() error {
	return sp.finish(true)
}

// Close rolls back and releases the savepoint. Close result handles and newer
// savepoints first; conflicts return ErrConnBusy. After Tx.Close, cleanup is
// owned by the transaction and Close is harmless. Repeated calls are safe.
// Call Release to preserve changes.
func (sp *Savepoint) Close() error {
	if sp.h == nil {
		return nil
	}
	sp.h.conn.mu.Lock()
	defer sp.h.unlock(sp)
	if sp.h.closed {
		sp.tx = nil
		return nil
	}
	for parent := sp.h.parent; parent != nil; parent = parent.parent {
		if parent.closed {
			// Its transaction owns cleanup. A live result can still borrow the
			// transaction, so the savepoint cannot be destroyed yet.
			sp.h.closed = true
			sp.tx = nil
			return nil
		}
	}
	if sp.tx.h.children != 0 {
		return busyError("close transaction results before closing a savepoint")
	}
	records := sp.tx.savepoints.records
	if len(records) == 0 || records[len(records)-1].h != sp.h {
		return busyError("close savepoints newest first")
	}
	sp.forgetLocked()
	sp.h.closeLocked()
	sp.tx = nil
	return nil
}

// ExplainTrace is an EXPLAIN or EXPLAIN ANALYZE result.
type ExplainTrace struct {
	rt  *nativeRuntime
	h   *nativeHandle
	ptr *C.velr_explain_trace
}

func newExplainTrace(rt *nativeRuntime, ptr *C.velr_explain_trace) *ExplainTrace {
	h := newNativeHandle(&nativeConnection{}, nil, func() { C.velr_go_explain_trace_close(rt.api, ptr) })
	trace := &ExplainTrace{rt: rt, ptr: ptr, h: h}
	runtime.SetFinalizer(trace, (*ExplainTrace).finalize)
	return trace
}

func (x *ExplainTrace) finalize() {
	_ = x.Close()
}

func (x *ExplainTrace) tracePtr() (*C.velr_explain_trace, error) {
	if err := x.h.acquire("explain trace"); err != nil {
		return nil, err
	}
	return x.ptr, nil
}

// Close releases the trace. It is safe to call more than once.
func (x *ExplainTrace) Close() error {
	if x.h == nil {
		return nil
	}
	x.h.conn.mu.Lock()
	defer x.h.unlock(x)
	runtime.SetFinalizer(x, nil)
	x.h.closeLocked()
	return nil
}

// PlanCount returns the number of plans in the trace.
func (x *ExplainTrace) PlanCount() (int, error) {
	ptr, err := x.tracePtr()
	if err != nil {
		return 0, err
	}
	defer x.h.unlock(x)
	return int(C.velr_go_explain_trace_plan_count(x.rt.api, ptr)), nil
}

// ExplainPlanMeta describes one explain plan.
type ExplainPlanMeta struct {
	// PlanID is the runtime identifier for the plan.
	PlanID string

	// Cypher is the Cypher statement represented by the plan.
	Cypher string

	// StepCount is the number of explain steps in the plan.
	StepCount int
}

// ExplainStepMeta describes one explain step.
type ExplainStepMeta struct {
	// StepNo is the step number within the plan.
	StepNo int

	// GroupID identifies the logical operation group when one is available.
	GroupID string

	// OpIndex identifies the operation index inside the plan.
	OpIndex string

	// Phase describes the planning or execution phase for this step.
	Phase string

	// Title is the human-readable step title.
	Title string

	// Source identifies the Velr planner or runtime source for this step.
	Source string

	// Note contains optional extra detail for this step.
	Note *string

	// StatementCount is the number of SQL statements attached to this step.
	StatementCount int
}

// ExplainStatementMeta describes one explain statement.
type ExplainStatementMeta struct {
	// StatementID is the runtime identifier for the SQL statement.
	StatementID string

	// Kind describes the statement category.
	Kind string

	// SQL is the SQL text emitted for this explain statement.
	SQL string

	// Note contains optional extra detail for this statement.
	Note *string

	// SQLitePlanCount is the number of SQLite plan details for this statement.
	SQLitePlanCount int
}

// ExplainStatement is an owned explain statement snapshot.
type ExplainStatement struct {
	// Meta contains statement metadata copied from the trace.
	Meta ExplainStatementMeta

	// SQLitePlanDetails contains SQLite EXPLAIN QUERY PLAN detail strings.
	SQLitePlanDetails []string
}

// ExplainStep is an owned explain step snapshot.
type ExplainStep struct {
	// Meta contains step metadata copied from the trace.
	Meta ExplainStepMeta

	// Statements contains SQL statements attached to the step.
	Statements []ExplainStatement
}

// ExplainPlan is an owned explain plan snapshot.
type ExplainPlan struct {
	// Meta contains plan metadata copied from the trace.
	Meta ExplainPlanMeta

	// Steps contains the ordered explain steps in the plan.
	Steps []ExplainStep
}

// PlanMeta returns metadata for one plan.
func (x *ExplainTrace) PlanMeta(planIdx int) (ExplainPlanMeta, error) {
	ptr, err := x.tracePtr()
	if err != nil {
		return ExplainPlanMeta{}, err
	}
	defer x.h.unlock(x)
	if planIdx < 0 {
		return ExplainPlanMeta{}, argumentErrorf("plan index cannot be negative")
	}
	var raw C.velr_explain_plan_meta
	rc := C.velr_go_explain_trace_plan_meta(x.rt.api, ptr, C.size_t(planIdx), &raw)
	if int(rc) != int(C.VELR_GO_OK) {
		return ExplainPlanMeta{}, newError(int(rc), "failed to fetch explain plan metadata")
	}
	planID, err := strviewToString(raw.plan_id, "explain plan id")
	if err != nil {
		return ExplainPlanMeta{}, err
	}
	cypher, err := strviewToString(raw.cypher, "explain plan cypher")
	if err != nil {
		return ExplainPlanMeta{}, err
	}
	return ExplainPlanMeta{PlanID: planID, Cypher: cypher, StepCount: int(raw.step_count)}, nil
}

// StepCount returns the number of steps in one plan.
func (x *ExplainTrace) StepCount(planIdx int) (int, error) {
	ptr, err := x.tracePtr()
	if err != nil {
		return 0, err
	}
	defer x.h.unlock(x)
	if planIdx < 0 {
		return 0, argumentErrorf("plan index cannot be negative")
	}
	return int(C.velr_go_explain_trace_step_count(x.rt.api, ptr, C.size_t(planIdx))), nil
}

// StepMeta returns metadata for one explain step.
func (x *ExplainTrace) StepMeta(planIdx, stepIdx int) (ExplainStepMeta, error) {
	ptr, err := x.tracePtr()
	if err != nil {
		return ExplainStepMeta{}, err
	}
	defer x.h.unlock(x)
	if planIdx < 0 || stepIdx < 0 {
		return ExplainStepMeta{}, argumentErrorf("explain indices cannot be negative")
	}
	var raw C.velr_explain_step_meta
	rc := C.velr_go_explain_trace_step_meta(x.rt.api, ptr, C.size_t(planIdx), C.size_t(stepIdx), &raw)
	if int(rc) != int(C.VELR_GO_OK) {
		return ExplainStepMeta{}, newError(int(rc), "failed to fetch explain step metadata")
	}
	groupID, err := strviewToString(raw.group_id, "explain group id")
	if err != nil {
		return ExplainStepMeta{}, err
	}
	opIndex, err := strviewToString(raw.op_index, "explain op index")
	if err != nil {
		return ExplainStepMeta{}, err
	}
	phase, err := strviewToString(raw.phase, "explain phase")
	if err != nil {
		return ExplainStepMeta{}, err
	}
	title, err := strviewToString(raw.title, "explain title")
	if err != nil {
		return ExplainStepMeta{}, err
	}
	source, err := strviewToString(raw.source, "explain source")
	if err != nil {
		return ExplainStepMeta{}, err
	}
	noteText, hasNote, err := optStrviewToString(raw.note, "explain note")
	if err != nil {
		return ExplainStepMeta{}, err
	}
	var note *string
	if hasNote {
		note = &noteText
	}
	return ExplainStepMeta{
		StepNo:         int(raw.step_no),
		GroupID:        groupID,
		OpIndex:        opIndex,
		Phase:          phase,
		Title:          title,
		Source:         source,
		Note:           note,
		StatementCount: int(raw.statement_count),
	}, nil
}

// StatementCount returns the number of statements in one step.
func (x *ExplainTrace) StatementCount(planIdx, stepIdx int) (int, error) {
	ptr, err := x.tracePtr()
	if err != nil {
		return 0, err
	}
	defer x.h.unlock(x)
	if planIdx < 0 || stepIdx < 0 {
		return 0, argumentErrorf("explain indices cannot be negative")
	}
	return int(C.velr_go_explain_trace_statement_count(x.rt.api, ptr, C.size_t(planIdx), C.size_t(stepIdx))), nil
}

// StatementMeta returns metadata for one explain statement.
func (x *ExplainTrace) StatementMeta(planIdx, stepIdx, stmtIdx int) (ExplainStatementMeta, error) {
	ptr, err := x.tracePtr()
	if err != nil {
		return ExplainStatementMeta{}, err
	}
	defer x.h.unlock(x)
	if planIdx < 0 || stepIdx < 0 || stmtIdx < 0 {
		return ExplainStatementMeta{}, argumentErrorf("explain indices cannot be negative")
	}
	var raw C.velr_explain_stmt_meta
	rc := C.velr_go_explain_trace_statement_meta(x.rt.api, ptr, C.size_t(planIdx), C.size_t(stepIdx), C.size_t(stmtIdx), &raw)
	if int(rc) != int(C.VELR_GO_OK) {
		return ExplainStatementMeta{}, newError(int(rc), "failed to fetch explain statement metadata")
	}
	statementID, err := strviewToString(raw.stmt_id, "explain statement id")
	if err != nil {
		return ExplainStatementMeta{}, err
	}
	kind, err := strviewToString(raw.kind, "explain statement kind")
	if err != nil {
		return ExplainStatementMeta{}, err
	}
	sql, err := strviewToString(raw.sql, "explain statement sql")
	if err != nil {
		return ExplainStatementMeta{}, err
	}
	noteText, hasNote, err := optStrviewToString(raw.note, "explain statement note")
	if err != nil {
		return ExplainStatementMeta{}, err
	}
	var note *string
	if hasNote {
		note = &noteText
	}
	return ExplainStatementMeta{
		StatementID:     statementID,
		Kind:            kind,
		SQL:             sql,
		Note:            note,
		SQLitePlanCount: int(raw.sqlite_plan_count),
	}, nil
}

// SQLitePlanCount returns the number of SQLite plan details for a statement.
func (x *ExplainTrace) SQLitePlanCount(planIdx, stepIdx, stmtIdx int) (int, error) {
	ptr, err := x.tracePtr()
	if err != nil {
		return 0, err
	}
	defer x.h.unlock(x)
	if planIdx < 0 || stepIdx < 0 || stmtIdx < 0 {
		return 0, argumentErrorf("explain indices cannot be negative")
	}
	return int(C.velr_go_explain_trace_sqlite_plan_count(x.rt.api, ptr, C.size_t(planIdx), C.size_t(stepIdx), C.size_t(stmtIdx))), nil
}

// SQLitePlanDetail returns one SQLite plan detail string.
func (x *ExplainTrace) SQLitePlanDetail(planIdx, stepIdx, stmtIdx, detailIdx int) (string, error) {
	ptr, err := x.tracePtr()
	if err != nil {
		return "", err
	}
	defer x.h.unlock(x)
	if planIdx < 0 || stepIdx < 0 || stmtIdx < 0 || detailIdx < 0 {
		return "", argumentErrorf("explain indices cannot be negative")
	}
	var raw C.velr_strview
	rc := C.velr_go_explain_trace_sqlite_plan_detail(x.rt.api, ptr, C.size_t(planIdx), C.size_t(stepIdx), C.size_t(stmtIdx), C.size_t(detailIdx), &raw)
	if int(rc) != int(C.VELR_GO_OK) {
		return "", newError(int(rc), "failed to fetch SQLite plan detail")
	}
	return strviewToString(raw, "SQLite plan detail")
}

// SQLitePlanDetails returns all SQLite plan detail strings for a statement.
func (x *ExplainTrace) SQLitePlanDetails(planIdx, stepIdx, stmtIdx int) ([]string, error) {
	count, err := x.SQLitePlanCount(planIdx, stepIdx, stmtIdx)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, count)
	for i := 0; i < count; i++ {
		detail, err := x.SQLitePlanDetail(planIdx, stepIdx, stmtIdx, i)
		if err != nil {
			return nil, err
		}
		out = append(out, detail)
	}
	return out, nil
}

// Snapshot materializes the trace into owned Go structs.
func (x *ExplainTrace) Snapshot() ([]ExplainPlan, error) {
	planCount, err := x.PlanCount()
	if err != nil {
		return nil, err
	}
	plans := make([]ExplainPlan, 0, planCount)
	for p := 0; p < planCount; p++ {
		meta, err := x.PlanMeta(p)
		if err != nil {
			return nil, err
		}
		stepCount, err := x.StepCount(p)
		if err != nil {
			return nil, err
		}
		plan := ExplainPlan{Meta: meta, Steps: make([]ExplainStep, 0, stepCount)}
		for s := 0; s < stepCount; s++ {
			stepMeta, err := x.StepMeta(p, s)
			if err != nil {
				return nil, err
			}
			stmtCount, err := x.StatementCount(p, s)
			if err != nil {
				return nil, err
			}
			step := ExplainStep{Meta: stepMeta, Statements: make([]ExplainStatement, 0, stmtCount)}
			for st := 0; st < stmtCount; st++ {
				stmtMeta, err := x.StatementMeta(p, s, st)
				if err != nil {
					return nil, err
				}
				detailCount, err := x.SQLitePlanCount(p, s, st)
				if err != nil {
					return nil, err
				}
				details, err := x.SQLitePlanDetails(p, s, st)
				if err != nil {
					return nil, err
				}
				if len(details) != detailCount {
					return nil, fmt.Errorf("SQLite plan detail count changed while snapshotting")
				}
				stmt := ExplainStatement{Meta: stmtMeta, SQLitePlanDetails: details}
				step.Statements = append(step.Statements, stmt)
			}
			plan.Steps = append(plan.Steps, step)
		}
		plans = append(plans, plan)
	}
	return plans, nil
}

// CompactLen returns the byte length of the compact text rendering.
func (x *ExplainTrace) CompactLen() (int, error) {
	ptr, err := x.tracePtr()
	if err != nil {
		return 0, err
	}
	defer x.h.unlock(x)
	var length C.size_t
	var errPtr *C.char
	if err := x.rt.rcToErr(C.velr_go_explain_trace_compact_len(x.rt.api, ptr, &length, &errPtr), errPtr); err != nil {
		return 0, err
	}
	if length > C.size_t(^uint(0)>>1) {
		return 0, fmt.Errorf("explain compact rendering is too large")
	}
	return int(length), nil
}

// CompactString renders the trace in Velr's compact text form.
func (x *ExplainTrace) CompactString() (string, error) {
	bytes, err := x.CompactBytes()
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// CompactBytes renders the trace in Velr's compact text form.
func (x *ExplainTrace) CompactBytes() ([]byte, error) {
	ptr, err := x.tracePtr()
	if err != nil {
		return nil, err
	}
	defer x.h.unlock(x)
	var rawLength C.size_t
	var sizeErr *C.char
	if err := x.rt.rcToErr(C.velr_go_explain_trace_compact_len(x.rt.api, ptr, &rawLength, &sizeErr), sizeErr); err != nil {
		return nil, err
	}
	if rawLength > C.size_t(^uint(0)>>1) {
		return nil, fmt.Errorf("explain compact rendering is too large")
	}
	length := int(rawLength)
	if length == 0 {
		return nil, nil
	}
	out := make([]byte, length)
	var written C.size_t
	var errPtr *C.char
	if err := x.rt.rcToErr(C.velr_go_explain_trace_compact_write(x.rt.api, ptr, (*C.uint8_t)(unsafe.Pointer(&out[0])), C.size_t(len(out)), &written, &errPtr), errPtr); err != nil {
		return nil, err
	}
	if written > C.size_t(len(out)) {
		return nil, fmt.Errorf("explain compact writer reported too many bytes")
	}
	return out[:int(written)], nil
}

// WriteCompact writes the compact text rendering to w.
func (x *ExplainTrace) WriteCompact(w io.Writer) (int64, error) {
	if w == nil {
		return 0, argumentErrorf("nil compact trace writer")
	}
	bytes, err := x.CompactBytes()
	if err != nil {
		return 0, err
	}
	n, err := w.Write(bytes)
	if err == nil && n != len(bytes) {
		err = io.ErrShortWrite
	}
	return int64(n), err
}
