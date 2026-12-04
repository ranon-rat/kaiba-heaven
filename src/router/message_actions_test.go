package router

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
	"uuid"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
	dbFile "github.com/ranon-rat/kaiba-heaven/db"
	"github.com/ranon-rat/kaiba-heaven/src/cache"
	channelsDB "github.com/ranon-rat/kaiba-heaven/src/db/channels"
	messagesDB "github.com/ranon-rat/kaiba-heaven/src/db/messages"
	notificationsDB "github.com/ranon-rat/kaiba-heaven/src/db/notifications"
	usersDB "github.com/ranon-rat/kaiba-heaven/src/db/users"
	"github.com/ranon-rat/kaiba-heaven/src/domain"
	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
	"github.com/ranon-rat/kaiba-heaven/src/domain/messages"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
)

func TestMessageActionsAndChannelDeletion(t *testing.T) {
	oldRoot := consts.DirRoot
	consts.DirRoot = t.TempDir()
	defer func() { consts.DirRoot = oldRoot }()
	db, err := sqlx.Connect("sqlite3", "file:"+filepath.Join(t.TempDir(), "actions.db")+"?_foreign_keys=on")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.MustExec(dbFile.InitSQL)
	db.MustExec(`INSERT INTO users(id,role_id,username,name,hashed_password) VALUES
 (1,3,'alice','Alice','unused'),(2,3,'bob','Bob','unused'),(3,2,'admin','Admin','unused'),(4,1,'super','Super','unused');
 INSERT INTO channels(id,created_by,name,description) VALUES (1,4,'general','General'),(2,4,'keep','Keep');
 INSERT INTO messages(id,from_id,towards_id,to_channel,content) VALUES
 (1,1,NULL,1,'original'),(2,1,2,NULL,'ciphertext'),(3,2,NULL,1,'other author'),(4,2,1,NULL,'private'),(5,1,NULL,1,NULL),(6,2,NULL,1,'keep caption'),(7,2,NULL,2,'keep channel');`)
	files := map[string]string{}
	for _, name := range []string{"caption.png", "only.png", "remaining.png", "channel.png", "unrelated.png", "whole.png"} {
		url := "/uploads/0195506c-1dc0-7000-8000-000000000001/" + name
		path := filepath.Join(consts.DirRoot, url)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("fixture"), 0o600); err != nil {
			t.Fatal(err)
		}
		files[name] = url
	}
	db.MustExec(`UPDATE channels SET channel_image_url=? WHERE id=1`, files["channel.png"])
	db.MustExec(`INSERT INTO messages_files(id,message_id,file_type,file_url) VALUES (1,1,2,?),(2,5,2,?),(3,6,2,?)`, files["caption.png"], files["only.png"], files["remaining.png"])
	repos := &domain.Repositories{UsersDB: usersDB.NewUserDB(db), MessagesDB: messagesDB.NewMessagesDB(db), ChannelsDB: channelsDB.NewChannelDB(db), Notifications: notificationsDB.NewNotificationsDB(db)}
	repos.UsersCache = cache.NewUserCache(repos)
	repos.BannedSessions = cache.NewBannedSession(repos)
	app := newApp(repos)
	request := func(actor int, method, target, body string, status int) []byte {
		t.Helper()
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, users.AccountJWT{RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}, BasicUserInfo: users.BasicUserInfo{ID: actor}, SessionID: uuid.NewV7()}).SignedString([]byte(consts.Signature))
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(method, target, bytes.NewBufferString(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		res, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != status {
			t.Fatalf("actor=%d %s %s status=%d body=%s err=%v", actor, method, target, res.StatusCode, data, err)
		}
		return data
	}
	assertFile := func(name string, exists bool) {
		t.Helper()
		_, err := os.Stat(filepath.Join(consts.DirRoot, files[name]))
		if exists && err != nil || !exists && !os.IsNotExist(err) {
			t.Fatalf("file %s exists=%v err=%v", name, exists, err)
		}
	}
	var saved struct {
		Message messages.Message `json:"message_data"`
	}
	if err := json.Unmarshal(request(1, "PUT", "/messages/modify-message", `{"id":1,"content":"**edited**"}`, 200), &saved); err != nil {
		t.Fatal(err)
	}
	if saved.Message.Event != "updated" || saved.Message.Content == nil || *saved.Message.Content != "**edited**" || saved.Message.FilesIDs != "1" {
		t.Fatalf("edit lost content or attachments: %+v", saved.Message)
	}
	for _, actor := range []int{2, 3, 4} {
		request(actor, "PUT", "/messages/modify-message", `{"id":1,"from_id":1,"content":"forged"}`, 403)
	}
	request(1, "PUT", "/messages/modify-message", `{"id":2,"content":"new ciphertext"}`, 200)
	request(1, "PUT", "/messages/modify-message", `{"id":2,"content":""}`, 400)
	request(2, "DELETE", "/messages/delete-file-upload?id=1", "", 404)
	assertFile("caption.png", true)
	request(2, "DELETE", "/messages/delete-message?id=1", "", 403)
	request(4, "DELETE", "/messages/delete-message?id=2", "", 403)
	request(2, "DELETE", "/messages/delete-message?id=2", "", 403)
	request(1, "DELETE", "/messages/delete-file-upload?id=1", "", 200)
	assertFile("caption.png", false)
	if _, err := repos.MessagesDB.GetIndividualMessage(1); err != nil {
		t.Fatal("removing a file deleted the text", err)
	}
	request(1, "DELETE", "/messages/delete-file-upload?id=2", "", 200)
	assertFile("only.png", false)
	var count int
	if err := db.Get(&count, `SELECT COUNT(*) FROM messages WHERE id=5`); err != nil || count != 0 {
		t.Fatal("empty attachment-only message survived", err, count)
	}
	// Whole-message deletion also cleans up physical attachments.
	db.MustExec(`INSERT INTO messages_files(message_id,file_type,file_url) VALUES(1,2,?)`, files["whole.png"])
	request(1, "DELETE", "/messages/delete-message?id=1", "", 200)
	assertFile("whole.png", false)
	request(3, "DELETE", "/messages/delete-message?id=3", "", 200)
	db.MustExec(`INSERT INTO messages(id,from_id,to_channel,content) VALUES (8,3,1,'admin message'),(9,4,1,'superadmin message')`)
	request(4, "DELETE", "/messages/delete-message?id=8", "", 200)
	request(4, "DELETE", "/messages/delete-message?id=9", "", 200)
	request(1, "DELETE", "/messages/delete-message?id=2", "", 200)
	for _, actor := range []int{1, 2, 3} {
		request(actor, "DELETE", "/channels/delete?id=1", "", 403)
	}
	request(4, "DELETE", "/channels/delete?id=1", "", 200)
	assertFile("channel.png", false)
	assertFile("remaining.png", false)
	assertFile("unrelated.png", true)
	if err := db.Get(&count, `SELECT COUNT(*) FROM messages WHERE to_channel=1`); err != nil || count != 0 {
		t.Fatal("channel messages survived deletion", err, count)
	}
	if _, err := repos.ChannelsDB.GetChannelByID(2); err != nil {
		t.Fatal("another channel was deleted", err)
	}
	if _, err := repos.MessagesDB.GetIndividualMessage(4); err != nil {
		t.Fatal("an unrelated DM was deleted", err)
	}
	request(4, "DELETE", "/channels/delete?id=1", "", 404)
	request(4, "DELETE", "/channels/delete?id=0", "", 400)
}
