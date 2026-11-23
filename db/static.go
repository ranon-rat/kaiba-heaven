package dbFile

import _ "embed"

// Files contains the compiled web interface served by management.
//
//go:embed init.sql
var InitSQL string
