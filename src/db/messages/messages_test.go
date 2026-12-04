package messagesDB

import (
	"path/filepath"
	"testing"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
	dbFile "github.com/ranon-rat/kaiba-heaven/db"
	"github.com/ranon-rat/kaiba-heaven/src/domain/filetypes"
	"github.com/ranon-rat/kaiba-heaven/src/domain/messages"
)

func newTestDB(t *testing.T) *sqlx.DB {
	t.Helper()
	db, err := sqlx.Connect("sqlite3", "file:"+filepath.Join(t.TempDir(), "test.db")+"?_foreign_keys=on")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(dbFile.InitSQL); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		INSERT INTO users (id, role_id, username, name, hashed_password) VALUES
			(1, 3, 'alice', 'Alice', 'unused'),
			(2, 3, 'bob', 'Bob', 'unused');
		INSERT INTO channels (id, created_by, name, description) VALUES (1, 1, 'general', 'General');
	`); err != nil {
		t.Fatal(err)
	}
	return db
}

func strPtr(value string) *string { return &value }

func TestMessagesQueriesAndCipherKeys(t *testing.T) {
	db := newTestDB(t)
	repo := NewMessagesDB(db)

	channelID := 1
	channelMessageID, err := repo.NewMessage(&messages.NewMessage{
		FromID:    1,
		ToChannel: &channelID,
		Content:   strPtr("hello channel"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.NewMessageFiles(channelMessageID, []messages.NewMessageFile{
		{FileType: filetypes.Image, FileURL: "/uploads/a.png"},
		{FileType: filetypes.Doc, FileURL: "/uploads/b.pdf"},
	}); err != nil {
		t.Fatal(err)
	}

	towardsID := 2
	dmID, err := repo.NewMessage(&messages.NewMessage{
		FromID:    1,
		TowardsID: &towardsID,
		Content:   strPtr("hello bob"),
	})
	if err != nil {
		t.Fatal(err)
	}

	individual, err := repo.GetIndividualMessage(channelMessageID)
	if err != nil {
		t.Fatal(err)
	}
	if individual.FilesURLs != "/uploads/a.png, /uploads/b.pdf" {
		t.Fatalf("unexpected file urls: %q", individual.FilesURLs)
	}
	if individual.FilesTypes != "2, 1" {
		t.Fatalf("unexpected file types: %q", individual.FilesTypes)
	}
	if individual.FromUsername == nil || *individual.FromUsername != "alice" {
		t.Fatalf("unexpected from username: %v", individual.FromUsername)
	}

	channelMessages, err := repo.GetMessagesFromChannel(&messages.GetChannelMessages{ChannelID: 1, Page: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(channelMessages) != 1 || channelMessages[0].ID != channelMessageID {
		t.Fatalf("unexpected channel messages: %+v", channelMessages)
	}

	directMessages, err := repo.GetMessagesFromDirectMessage(&messages.GetDirectMessages{FromID: 2, TowardsID: 1, Page: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(directMessages) != 1 || directMessages[0].ID != dmID {
		t.Fatalf("unexpected direct messages: %+v", directMessages)
	}

	talkedTo, err := repo.GetTalkedTo(1)
	if err != nil {
		t.Fatal(err)
	}
	if len(talkedTo) != 1 || talkedTo[0].UserID != 2 || talkedTo[0].LastMessage != "hello bob" || talkedTo[0].LastMessageID != dmID {
		t.Fatalf("unexpected conversations: %+v", talkedTo)
	}

	keyID, err := repo.NewCipherKey(&messages.NewCipherKey{
		FromID:                1,
		TowardsID:             2,
		CipherKey:             "encrypted-key",
		EncryptedSharedSecret: "encrypted-secret",
	})
	if err != nil {
		t.Fatal(err)
	}
	keys, err := repo.GetAllCipherKeysByID(1)
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 1 || keys[0].ID != keyID {
		t.Fatalf("unexpected cipher keys: %+v", keys)
	}
	if err := repo.UpdateVariousCipherKeys(1, []messages.UpdateCipherKey{{
		ID:                    keyID,
		EncryptedSharedSecret: "updated-secret",
	}}); err != nil {
		t.Fatal(err)
	}
	keys, err = repo.GetAllCipherKeysByID(1)
	if err != nil {
		t.Fatal(err)
	}
	if keys[0].EncryptedSharedSecret != "updated-secret" {
		t.Fatalf("cipher key was not updated: %+v", keys[0])
	}

	file, err := repo.GetMessageFile(1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if file.FileURL != "/uploads/b.pdf" || file.MessageID != channelMessageID {
		t.Fatalf("unexpected message file: %+v", file)
	}
	if _, err := repo.GetMessageFile(2, 2); err == nil {
		t.Fatal("another user was able to read the message file")
	}

	if err := repo.DeleteMessageFile(1, 1); err != nil {
		t.Fatal(err)
	}
	individual, err = repo.GetIndividualMessage(channelMessageID)
	if err != nil {
		t.Fatal(err)
	}
	if individual.FilesURLs != "/uploads/b.pdf" || individual.FilesTypes != "1" {
		t.Fatalf("file was not deleted: %q %q", individual.FilesURLs, individual.FilesTypes)
	}

	if err := repo.DeleteCipherKeys(1); err != nil {
		t.Fatal(err)
	}
	keys, err = repo.GetAllCipherKeysByID(1)
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 0 {
		t.Fatalf("cipher keys were not deleted: %+v", keys)
	}

	if err := repo.DeleteDirectMessages(1); err != nil {
		t.Fatal(err)
	}
	directMessages, err = repo.GetMessagesFromDirectMessage(&messages.GetDirectMessages{FromID: 1, TowardsID: 2, Page: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(directMessages) != 0 {
		t.Fatalf("direct messages were not deleted: %+v", directMessages)
	}
	channelMessages, err = repo.GetMessagesFromChannel(&messages.GetChannelMessages{ChannelID: 1, Page: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(channelMessages) != 1 {
		t.Fatalf("channel messages were deleted: %+v", channelMessages)
	}
}
