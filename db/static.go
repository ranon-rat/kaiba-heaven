package dbFile

import _ "embed"

// InitSQL contains the base database schema.
//
//go:embed init.sql
var InitSQL string

// MigrationSQL contains the migrations applied to existing databases.
//
//go:embed migration.sql
var MigrationSQL string
