package store

import (
	"database/sql"
	_ "embed"
	"fmt"
)

//go:embed schema.sql
var schema string

func Migrate(db *sql.DB) error {
	if err := addMissingColumns(db); err != nil {
		return err
	}
	_, err := db.Exec(schema)
	return err
}

type columnMigration struct {
	table      string
	name       string
	definition string
}

var additiveColumns = []columnMigration{
	{table: "memberships", name: "role_version", definition: "role_version integer not null default 1"},
	{table: "documents", name: "version", definition: "version integer not null default 1"},
	{table: "documents", name: "created_at", definition: "created_at text not null default ''"},
	{table: "documents", name: "updated_at", definition: "updated_at text not null default ''"},
	{table: "attachments", name: "created_at", definition: "created_at text not null default ''"},
	{table: "templates", name: "kind", definition: "kind text not null default 'document'"},
	{table: "templates", name: "parent_id", definition: "parent_id text not null default ''"},
	{table: "templates", name: "content", definition: "content text not null default ''"},
	{table: "templates", name: "status", definition: "status text not null default 'active'"},
	{table: "templates", name: "version", definition: "version integer not null default 1"},
	{table: "templates", name: "created_at", definition: "created_at text not null default ''"},
	{table: "templates", name: "updated_at", definition: "updated_at text not null default ''"},
	{table: "import_batches", name: "manifest_json", definition: "manifest_json text not null default '{}'"},
	{table: "import_batches", name: "error_message", definition: "error_message text not null default ''"},
	{table: "export_jobs", name: "profile_id", definition: "profile_id text not null default ''"},
	{table: "export_jobs", name: "output_name", definition: "output_name text not null default ''"},
	{table: "export_jobs", name: "source_job_id", definition: "source_job_id text not null default ''"},
	{table: "export_jobs", name: "share_grant_id", definition: "share_grant_id text not null default ''"},
	{table: "export_jobs", name: "updated_at", definition: "updated_at text not null default ''"},
	{table: "integrations", name: "allow_origin", definition: "allow_origin text not null default ''"},
	{table: "integrations", name: "secret_ref", definition: "secret_ref text not null default ''"},
	{table: "integrations", name: "probe_mode", definition: "probe_mode text not null default 'summary'"},
	{table: "integrations", name: "schedule_json", definition: "schedule_json text not null default '{}'"},
	{table: "integrations", name: "created_at", definition: "created_at text not null default ''"},
	{table: "integrations", name: "updated_at", definition: "updated_at text not null default ''"},
	{table: "probe_runs", name: "job_id", definition: "job_id text not null default ''"},
	{table: "probe_runs", name: "response_status", definition: "response_status integer not null default 0"},
	{table: "probe_runs", name: "created_at", definition: "created_at text not null default ''"},
	{table: "probe_runs", name: "started_at", definition: "started_at text not null default ''"},
	{table: "probe_runs", name: "finished_at", definition: "finished_at text not null default ''"},
}

func addMissingColumns(db *sql.DB) error {
	for _, column := range additiveColumns {
		var tableCount int
		if err := db.QueryRow(`select count(*) from sqlite_master where type = 'table' and name = ?`, column.table).Scan(&tableCount); err != nil {
			return fmt.Errorf("inspect table %s: %w", column.table, err)
		}
		if tableCount == 0 {
			continue
		}
		var columnCount int
		if err := db.QueryRow(`select count(*) from pragma_table_info(?) where name = ?`, column.table, column.name).Scan(&columnCount); err != nil {
			return fmt.Errorf("inspect column %s.%s: %w", column.table, column.name, err)
		}
		if columnCount != 0 {
			continue
		}
		if _, err := db.Exec(`alter table ` + column.table + ` add column ` + column.definition); err != nil {
			return fmt.Errorf("add column %s.%s: %w", column.table, column.name, err)
		}
	}
	return nil
}
