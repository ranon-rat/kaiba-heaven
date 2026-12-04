package db

import (
	"database/sql"
	"fmt"
)

// ApplyMigrations adds columns that were introduced after the first schema.
// SQLite does not support "ALTER TABLE ... ADD COLUMN IF NOT EXISTS", so the
// current columns are inspected before issuing each ALTER TABLE.
func ApplyMigrations(db *sql.DB) error {
	columns := []struct {
		name string
		typ  string
	}{
		{name: "public_key", typ: "TEXT"},
		{name: "encrypted_private_key", typ: "TEXT"},
	}
	for _, column := range columns {
		exists, err := columnExists(db, "users", column.name)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		query := fmt.Sprintf("ALTER TABLE users ADD COLUMN %s %s", column.name, column.typ)
		if _, err := db.Exec(query); err != nil {
			return fmt.Errorf("adding users.%s: %w", column.name, err)
		}
	}
	return nil
}

func columnExists(db *sql.DB, table, column string) (bool, error) {
	rows, err := db.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return false, err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			cid        int
			name       string
			typ        string
			notNull    int
			defaultV   sql.NullString
			primaryKey int
		)
		if err := rows.Scan(&cid, &name, &typ, &notNull, &defaultV, &primaryKey); err != nil {
			return false, err
		}
		if name == column {
			return true, nil
		}
	}
	return false, rows.Err()
}
