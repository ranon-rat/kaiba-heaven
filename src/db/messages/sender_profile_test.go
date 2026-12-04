package messagesDB

import (
	"testing"

	usersDB "github.com/ranon-rat/kaiba-heaven/src/db/users"
	"github.com/ranon-rat/kaiba-heaven/src/domain/messages"
)

func TestSenderProfileMetadata(t *testing.T) {
	db := newTestDB(t)
	repo := NewMessagesDB(db)
	users := usersDB.NewUserDB(db)
	channel, recipient := 1, 2
	channelID, err := repo.NewMessage(&messages.NewMessage{FromID: 1, ToChannel: &channel, Content: strPtr("channel")})
	if err != nil {
		t.Fatal(err)
	}
	dmID, err := repo.NewMessage(&messages.NewMessage{FromID: 1, TowardsID: &recipient, Content: strPtr("encrypted")})
	if err != nil {
		t.Fatal(err)
	}
	check := func(picture *string, name string) {
		t.Helper()
		individual, err := repo.GetIndividualMessage(channelID)
		if err != nil {
			t.Fatal(err)
		}
		channelMessages, err := repo.GetMessagesFromChannel(&messages.GetChannelMessages{ChannelID: 1, Page: 1})
		if err != nil {
			t.Fatal(err)
		}
		dmMessages, err := repo.GetMessagesFromDirectMessage(&messages.GetDirectMessages{FromID: 2, TowardsID: 1, Page: 1})
		if err != nil {
			t.Fatal(err)
		}
		if len(channelMessages) != 1 || len(dmMessages) != 1 || dmMessages[0].ID != dmID {
			t.Fatal("profile join duplicated or lost messages")
		}
		for _, message := range []*messages.Message{individual, &channelMessages[0], &dmMessages[0]} {
			if message.FromName == nil || *message.FromName != name || message.FromUsername == nil || *message.FromUsername != "alice" {
				t.Fatalf("wrong sender metadata: %+v", message)
			}
			if picture == nil && message.FromProfilePicture != nil || picture != nil && (message.FromProfilePicture == nil || *message.FromProfilePicture != *picture) {
				t.Fatalf("wrong sender photo: got=%v want=%v", message.FromProfilePicture, picture)
			}
		}
		byID, err := users.GetUserBasicInfo(1)
		if err != nil {
			t.Fatal(err)
		}
		byUsername, err := users.GetUserBasicInfoByUsername("alice")
		if err != nil {
			t.Fatal(err)
		}
		for _, actual := range []*string{byID.ProfilePictureURL, byUsername.ProfilePictureURL} {
			if picture == nil && actual != nil || picture != nil && (actual == nil || *actual != *picture) {
				t.Fatalf("basic user photo mismatch: got=%v want=%v", actual, picture)
			}
		}
		conversations, err := repo.GetTalkedTo(2)
		if err != nil {
			t.Fatal(err)
		}
		expected := ""
		if picture != nil {
			expected = *picture
		}
		if len(conversations) != 1 || conversations[0].Name != name || conversations[0].ProfilePicture != expected {
			t.Fatalf("conversation metadata differs: %+v", conversations)
		}
	}
	check(nil, "Alice")
	picture := "/uploads/0195506c-1dc0-7000-8000-000000000001/avatar.png"
	db.MustExec(`UPDATE users SET name=?,profile_picture_url=? WHERE id=1`, "Alice Updated", picture)
	check(&picture, "Alice Updated")
	// Historical messages should use the current profile, without copying the
	// photo into every message or requiring a schema migration.
	db.MustExec(`UPDATE users SET profile_picture_url=NULL WHERE id=1`)
	check(nil, "Alice Updated")
}
