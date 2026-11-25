package db

import (
	"context"
	"testing"

	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
)

func TestSetupInitializesSchemaAndForeignKeys(t *testing.T) {
	previousDir := consts.DirDB
	consts.DirDB = t.TempDir() + "/nested"
	defer func() { consts.DirDB = previousDir }()
	Setup()
	defer DB.Close()
	var count int
	if err := DB.Get(&count, "SELECT count(*) FROM users WHERE username='admin'"); err != nil || count != 1 {
		t.Fatalf("admin initialization: %d %v", count, err)
	}
	// Hold one connection so the pool must open a second one.
	first, err := DB.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := DB.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	var enabled int
	if err := second.QueryRowContext(context.Background(), "PRAGMA foreign_keys").Scan(&enabled); err != nil || enabled != 1 {
		t.Fatalf("foreign keys on a new connection: %d %v", enabled, err)
	}
	if _, err := second.ExecContext(context.Background(), "INSERT INTO playlist_music(music_id, playlist_id) VALUES(999,999)"); err == nil {
		t.Fatal("orphan playlist membership was accepted")
	}
}
