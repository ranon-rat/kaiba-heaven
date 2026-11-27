package router

import (
	"bytes"
	"encoding/json"
	"fmt"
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
	musicDB "github.com/ranon-rat/kaiba-heaven/src/db/music"
	notificationsDB "github.com/ranon-rat/kaiba-heaven/src/db/notifications"
	postsDB "github.com/ranon-rat/kaiba-heaven/src/db/posts"
	usersDB "github.com/ranon-rat/kaiba-heaven/src/db/users"
	"github.com/ranon-rat/kaiba-heaven/src/domain"
	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
	"github.com/ranon-rat/kaiba-heaven/src/domain/notifications"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
)

func TestCommentNotifications(t *testing.T) {
	for _, kind := range []struct{ table, field, redirect string }{
		{"posts", "post_id", "/posts/individual.html?id=1#discussion"},
		{"music", "music_id", "/music/comments.html?id=1#discussion"},
	} {
		t.Run(kind.table, func(t *testing.T) {
			db, err := sqlx.Connect("sqlite3", "file:"+filepath.Join(t.TempDir(), "test.db")+"?_foreign_keys=on")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			db.MustExec(dbFile.InitSQL)
			db.MustExec(`INSERT INTO users (id, role_id, username, name, hashed_password) VALUES
				(1, 3, 'author-one', 'Author One', 'unused'), (2, 3, 'commenter-two', 'Commenter Two', 'unused')`)
			db.MustExec(`INSERT INTO posts (id, title, content, created_by) VALUES (1, 'Post title', 'Body', 1)`)
			db.MustExec(`INSERT INTO music (id, title, subtitle, description, original_url, music_url, thumbnail_url, created_by)
				VALUES (1, 'Track title', '', '', 'https://example.com/track', '/music/audio', '/music/cover', 1)`)
			repos := &domain.Repositories{
				UsersDB: usersDB.NewUserDB(db), PostsDB: postsDB.NewPostDB(db),
				MusicDB: musicDB.NewMusicDB(db), Notifications: notificationsDB.NewNotificationsDB(db),
			}
			repos.UsersCache = cache.NewUserCache(repos)
			repos.BannedSessions = cache.NewBannedSession(repos)
			app := newApp(repos)
			request := func(method, target, body string, actor int) []byte {
				t.Helper()
				token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, users.AccountJWT{
					RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))},
					BasicUserInfo:    users.BasicUserInfo{ID: actor}, SessionID: uuid.NewV7(),
				}).SignedString([]byte(consts.Signature))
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
				if err != nil || res.StatusCode != 200 {
					t.Fatalf("%s %s: status=%d body=%s err=%v", method, target, res.StatusCode, data, err)
				}
				return data
			}
			list := func(actor int) []notifications.Notification {
				t.Helper()
				var items []notifications.Notification
				if err := json.Unmarshal(request("GET", "/notifications/search?page=1", "", actor), &items); err != nil {
					t.Fatal(err)
				}
				return items
			}
			commentURL := "/" + kind.table + "/comments/new"
			body := fmt.Sprintf(`{%q:1,"user_id":1,"content":"A reply"}`, kind.field)
			request("POST", commentURL, body, 2)
			items := list(1)
			if len(items) != 1 || items[0].UserID != 1 || items[0].ID < 1 || items[0].Seen || items[0].RedirectTo != kind.redirect || !strings.Contains(items[0].Content, "@commenter-two commented on your") {
				t.Fatalf("wrong author notification: %+v", items)
			}
			if len(list(2)) != 0 || string(request("GET", "/notifications/not-seen", "", 1)) != `{"count":1}` {
				t.Fatal("notification visibility or unread count is incorrect")
			}
			// Commenting on one's own content and on content without an author sends no notification.
			request("POST", commentURL, body, 1)
			db.MustExec("UPDATE " + kind.table + " SET created_by=NULL WHERE id=1")
			request("POST", commentURL, body, 2)
			if len(list(1)) != 1 {
				t.Fatal("self-comment or content without an author generated a notification")
			}
			request("PUT", "/notifications/make-seen", "", 2)
			if list(1)[0].Seen {
				t.Fatal("another user marked the author's notification as seen")
			}
			request("PUT", "/notifications/make-seen", "", 1)
			if !list(1)[0].Seen || string(request("GET", "/notifications/not-seen", "", 1)) != `{"count":0}` {
				t.Fatal("marking notifications as seen did not update their count")
			}
			request("DELETE", "/notifications/delete-all", "", 2)
			if len(list(1)) != 1 {
				t.Fatal("another user deleted the author's notification")
			}
			request("DELETE", "/notifications/delete-all", "", 1)
			if len(list(1)) != 0 {
				t.Fatal("notification deletion failed")
			}
			// Notification errors must not turn a saved comment into a failed submission.
			db.MustExec("UPDATE " + kind.table + " SET created_by=1 WHERE id=1")
			db.MustExec(`CREATE TRIGGER fail_notification BEFORE INSERT ON notifications BEGIN SELECT RAISE(ABORT, 'test failure'); END`)
			request("POST", commentURL, body, 2)
			var count int
			if err := db.Get(&count, "SELECT COUNT(*) FROM "+kind.table+"_comments"); err != nil || count != 4 {
				t.Fatalf("saved comment was lost: count=%d err=%v", count, err)
			}
		})
	}
}
