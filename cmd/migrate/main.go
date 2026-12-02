package main

import (
	"database/sql"
	"log"
	"net/url"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
	dbFile "github.com/ranon-rat/kaiba-heaven/db"
	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
)

func main() {
	dbPath, err := filepath.Abs(filepath.Join(consts.DirDB, "database.db"))
	if err != nil {
		log.Fatal("Error resolving database path: ", err)
	}

	dsn := (&url.URL{
		Scheme:   "file",
		Path:     dbPath,
		RawQuery: "_foreign_keys=on",
	}).String()

	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		log.Fatal("Error opening database: ", err)
	}
	defer db.Close()

	if _, err := db.Exec(dbFile.MigrationSQL); err != nil {
		log.Fatal("Error running migrations: ", err)
	}

	log.Println("Migrations applied successfully")
}
