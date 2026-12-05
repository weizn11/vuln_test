package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestVersionedMigrationMatchesCurrentSchema(t *testing.T) {
	legacy, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	legacy.SetMaxOpenConns(1)
	defer legacy.Close()
	for _, name := range []string{"001_init.sql", "002_business_foundation.sql", "003_workflow_collaboration.sql"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "migrations", name))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := legacy.Exec(string(data)); err != nil {
			t.Fatalf("apply %s: %v", name, err)
		}
	}

	current, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	current.SetMaxOpenConns(1)
	defer current.Close()
	if err := Migrate(current); err != nil {
		t.Fatal(err)
	}

	legacyColumns := databaseColumnDefinitions(t, legacy)
	currentColumns := databaseColumnDefinitions(t, current)
	if !reflect.DeepEqual(legacyColumns, currentColumns) {
		t.Fatalf("column mismatch\nversioned: %+v\ncurrent: %+v", legacyColumns, currentColumns)
	}
}

func databaseColumnDefinitions(t *testing.T, db *sql.DB) map[string]map[string]string {
	t.Helper()
	rows, err := db.Query(`select name from sqlite_master where type = 'table' and name not like 'sqlite_%' order by name`)
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			t.Fatal(err)
		}
		tables = append(tables, name)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		t.Fatal(err)
	}
	rows.Close()

	result := map[string]map[string]string{}
	for _, table := range tables {
		columns := map[string]string{}
		rows, err := db.Query(`select name, type, "notnull", dflt_value, pk from pragma_table_info(?) order by name`, table)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var name, columnType string
			var notNull, primaryKey int
			var defaultValue sql.NullString
			if err := rows.Scan(&name, &columnType, &notNull, &defaultValue, &primaryKey); err != nil {
				rows.Close()
				t.Fatal(err)
			}
			columns[name] = fmt.Sprintf("%s/%t/%v/%t", columnType, notNull != 0, defaultValue, primaryKey != 0)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			t.Fatal(err)
		}
		rows.Close()
		result[table] = columns
	}
	return result
}
