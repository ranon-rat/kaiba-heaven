package router

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
	dbFile "github.com/ranon-rat/kaiba-heaven/db"
	"github.com/ranon-rat/kaiba-heaven/src/cache"
	messagesDB "github.com/ranon-rat/kaiba-heaven/src/db/messages"
	notificationsDB "github.com/ranon-rat/kaiba-heaven/src/db/notifications"
	usersDB "github.com/ranon-rat/kaiba-heaven/src/db/users"
	"github.com/ranon-rat/kaiba-heaven/src/domain"
	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
	"github.com/ranon-rat/kaiba-heaven/src/domain/messages"
	"github.com/ranon-rat/kaiba-heaven/src/domain/notifications"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
)

func TestMessagingAcknowledgementAndViewedNotifications(t *testing.T) {
	db, err := sqlx.Connect("sqlite3", "file:"+filepath.Join(t.TempDir(), "messaging.db")+"?_foreign_keys=on")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.MustExec(dbFile.InitSQL)
	db.MustExec(`INSERT INTO users (id, role_id, username, name, hashed_password) VALUES
		(1,3,'alice','Alice','unused'), (2,3,'bob','Bob','unused');
		INSERT INTO channels (id, created_by, name, description) VALUES (1,1,'general','General');
		INSERT INTO notifications (id,user_id,content,redirect_to) VALUES
		(1,1,'First','/index.html'),(2,1,'Second','/index.html'),(3,1,'Third','/index.html'),(100,2,'Private','/index.html');`)
	repos := &domain.Repositories{
		UsersDB: usersDB.NewUserDB(db), MessagesDB: messagesDB.NewMessagesDB(db), Notifications: notificationsDB.NewNotificationsDB(db),
	}
	repos.UsersCache = cache.NewUserCache(repos)
	repos.BannedSessions = cache.NewBannedSession(repos)
	app := newApp(repos)
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, users.AccountJWT{
		RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))},
		BasicUserInfo:    users.BasicUserInfo{ID: 1}, SessionID: uuid.NewV7(),
	}).SignedString([]byte(consts.Signature))
	if err != nil {
		t.Fatal(err)
	}
	request := func(method, target, body string, status int) []byte {
		t.Helper()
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
			t.Fatalf("%s %s: status=%d body=%s err=%v", method, target, res.StatusCode, data, err)
		}
		return data
	}

	var sent struct {
		ID      int              `json:"id"`
		Message messages.Message `json:"message_data"`
	}
	if err := json.Unmarshal(request("POST", "/messages/new-message", `{"to_channel":1,"content":"**Hello**"}`, 200), &sent); err != nil {
		t.Fatal(err)
	}
	stored, err := repos.MessagesDB.GetIndividualMessage(sent.ID)
	if err != nil || sent.ID < 1 || sent.Message.ID != sent.ID || sent.Message.Content == nil || *sent.Message.Content != "**Hello**" || !sent.Message.CreatedAt.Equal(stored.CreatedAt) {
		t.Fatalf("HTTP acknowledgement must include the persisted message: %+v, err=%v", sent, err)
	}

	request("PUT", "/notifications/seen", `{"ids":[1,2,100,999]}`, 200)
	var own, other, remaining int
	if err := db.Get(&own, `SELECT COUNT(*) FROM notifications WHERE user_id=1 AND seen=true`); err != nil {
		t.Fatal(err)
	}
	if err := db.Get(&other, `SELECT COUNT(*) FROM notifications WHERE user_id=2 AND seen=true`); err != nil {
		t.Fatal(err)
	}
	if err := db.Get(&remaining, `SELECT COUNT(*) FROM notifications WHERE user_id=1 AND seen=false`); err != nil {
		t.Fatal(err)
	}
	if own != 2 || other != 0 || remaining != 1 {
		t.Fatalf("seen updates crossed account or selection boundaries: own=%d other=%d remaining=%d", own, other, remaining)
	}
	var next []notifications.Notification
	if err := json.Unmarshal(request("GET", "/notifications/search?seen=false&page=1&after-id=2", "", 200), &next); err != nil {
		t.Fatal(err)
	}
	if len(next) != 1 || next[0].ID != 3 {
		t.Fatalf("unread cursor skipped rows: %+v", next)
	}
	for _, body := range []string{`{}`, `{"ids":[]}`, `{"ids":[0]}`, `{"ids":[-1]}`, `{"ids":[` + strings.Repeat("1,", 100) + `1]}`} {
		request("PUT", "/notifications/seen", body, 400)
	}
	request("PUT", "/notifications/make-seen", "", 200)
	if err := db.Get(&remaining, `SELECT COUNT(*) FROM notifications WHERE user_id=1 AND seen=false`); err != nil {
		t.Fatal(err)
	}
	if remaining != 0 {
		t.Fatalf("mark all seen no longer marks all: %d", remaining)
	}
}
