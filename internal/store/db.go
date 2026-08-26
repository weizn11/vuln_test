package store

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

func Open(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(`pragma journal_mode = wal; pragma foreign_keys = off; pragma busy_timeout = 5000;`); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}
