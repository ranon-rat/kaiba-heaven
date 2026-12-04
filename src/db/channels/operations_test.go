package channelsDB

import (
	"path/filepath"
	"testing"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
	dbFile "github.com/ranon-rat/kaiba-heaven/db"
	"github.com/ranon-rat/kaiba-heaven/src/domain/channels"
)

func TestChannelQueries(t *testing.T) {
	db, err := sqlx.Connect("sqlite3", "file:"+filepath.Join(t.TempDir(), "test.db")+"?_foreign_keys=on")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(dbFile.InitSQL); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		INSERT INTO users (id, role_id, username, name, hashed_password)
		VALUES (1, 3, 'alice', 'Alice', 'unused');
		INSERT INTO channels (id, created_by, name, description)
		VALUES (1, 1, 'general', 'General');
	`); err != nil {
		t.Fatal(err)
	}

	repo := NewChannelDB(db)
	channel, err := repo.GetChannelByID(1)
	if err != nil {
		t.Fatal(err)
	}
	if channel.ID != 1 || channel.Name != "general" || channel.CreatedBy != 1 ||
		channel.CreatedByUsername != "alice" || channel.UpdatedBy != 0 {
		t.Fatalf("unexpected channel: %+v", channel)
	}

	all, err := repo.GetAllChannels()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 || all[0].ID != 1 || all[0].Name != "general" {
		t.Fatalf("unexpected channel list: %+v", all)
	}

	id, err := repo.NewChannel(&channels.NewChannel{
		CreatedBy:   1,
		Name:        "other",
		Description: "Other channel",
	})
	if err != nil {
		t.Fatal(err)
	}
	if id != 2 {
		t.Fatalf("unexpected channel id: %d", id)
	}
}
