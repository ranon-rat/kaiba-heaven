package router

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/jmoiron/sqlx"
	dbFile "github.com/ranon-rat/kaiba-heaven/db"
	"github.com/ranon-rat/kaiba-heaven/src/cache"
	catkeyDB "github.com/ranon-rat/kaiba-heaven/src/db/catkey"
	musicDB "github.com/ranon-rat/kaiba-heaven/src/db/music"
	postsDB "github.com/ranon-rat/kaiba-heaven/src/db/posts"
	usersDB "github.com/ranon-rat/kaiba-heaven/src/db/users"
	"github.com/ranon-rat/kaiba-heaven/src/domain"
	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
	"github.com/ranon-rat/kaiba-heaven/src/domain/music"
	"github.com/ranon-rat/kaiba-heaven/src/domain/posts"
	"github.com/ranon-rat/kaiba-heaven/src/domain/proof"
	"github.com/ranon-rat/kaiba-heaven/src/domain/roles"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
)

func TestContentUpdateAndDeletePermissions(t *testing.T) {
	previousRoot := consts.DirRoot
	consts.DirRoot = t.TempDir()
	t.Cleanup(func() { consts.DirRoot = previousRoot })
	db, err := sqlx.Connect("sqlite3", "file:"+filepath.Join(t.TempDir(), "test.db")+"?_foreign_keys=on")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(dbFile.InitSQL); err != nil {
		t.Fatal(err)
	}
	repos := &domain.Repositories{
		UsersDB: usersDB.NewUserDB(db), CatKeyDB: catkeyDB.NewCatKeyDB(db),
		MusicDB: musicDB.NewMusicDB(db), PostsDB: postsDB.NewPostDB(db),
	}
	repos.UsersCache = cache.NewUserCache(repos)
	repos.BannedSessions = cache.NewBannedSession(repos)
	repos.UsedProofOfWork = cache.NewUsedProofOfWork()
	repos.CatKeyCache, err = cache.NewCatKeyCache(repos)
	if err != nil {
		t.Fatal(err)
	}
	for _, info := range []struct {
		name string
		role roles.Role
	}{
		{"superadmin", roles.RoleSuperAdmin}, {"admin-one", roles.RoleAdmin},
		{"admin-two", roles.RoleAdmin}, {"normal-one", roles.RoleNormal},
		{"normal-two", roles.RoleNormal},
	} {
		_, err := repos.UsersDB.InsertUser(&users.NewUser{
			NewUserBasicInfo: users.NewUserBasicInfo{
				BasicImportantInfo: users.BasicImportantInfo{Username: info.name, RoleID: info.role}, Name: info.name,
			}, Password: "test-password",
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	app := newApp(repos)
	request := func(method, target, body, token string) (int, []byte) {
		t.Helper()
		req := httptest.NewRequest(method, target, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if method == "POST" && target == "/public/login" {
			req.Header.Set(consts.HeaderPoW, "Bearer "+testProofToken(t, proof.Login))
		}
		res, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		return res.StatusCode, data
	}
	tokens := make(map[int]string)
	for id, username := range map[int]string{1: "superadmin", 2: "admin-one", 4: "normal-one"} {
		status, body := request("POST", "/public/login", fmt.Sprintf(`{"username":%q,"password":"test-password"}`, username), "")
		var response struct{ Token string }
		if err := json.Unmarshal(body, &response); err != nil || status != 200 || response.Token == "" {
			t.Fatalf("login: %d %s %v", status, body, err)
		}
		tokens[id] = response.Token
	}
	for _, scenario := range []struct {
		name         string
		actor, owner int
		allowed      bool
	}{
		{"normal-own", 4, 4, true}, {"normal-other", 4, 5, false}, {"normal-orphan", 4, 0, false},
		{"admin-own", 2, 2, true}, {"admin-normal", 2, 4, true}, {"admin-peer", 2, 3, false},
		{"admin-superadmin", 2, 1, false}, {"admin-orphan", 2, 0, true},
		{"superadmin-other", 1, 2, true}, {"superadmin-orphan", 1, 0, true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			var owner *int
			if scenario.owner != 0 {
				owner = &scenario.owner
			}
			postID, err := repos.PostsDB.NewPost(&posts.NewPost{Title: "Original", Content: "Body", CreatedBy: owner})
			if err != nil {
				t.Fatal(err)
			}
			trackID, err := repos.MusicDB.NewMusic(&music.NewMusic{
				NewMusicBasic: music.NewMusicBasic{Title: "Original", CreatedBy: owner},
				OriginalURL:   "https://example.com/" + scenario.name,
				MusicURL:      "/music/" + scenario.name + ".m4a", ThumbnailURL: "/music/" + scenario.name + ".jpg",
			})
			if err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Join(consts.DirRoot, "music"), 0o750); err != nil {
				t.Fatal(err)
			}
			for _, ext := range []string{".m4a", ".jpg"} {
				if err := os.WriteFile(filepath.Join(consts.DirRoot, "music", scenario.name+ext), []byte("media"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			for _, operation := range []struct{ method, target, body string }{
				{"PUT", "/posts/update", fmt.Sprintf(`{"id":%d,"title":"Updated","content":"Updated body"}`, postID)},
				{"PUT", "/music/update", fmt.Sprintf(`{"id":%d,"original_url":"https://example.com/source","title":"Updated"}`, trackID)},
				{"DELETE", fmt.Sprintf("/posts/individual?id=%d", postID), ""},
				{"DELETE", fmt.Sprintf("/music/individual?id=%d", trackID), ""},
			} {
				status, body := request(operation.method, operation.target, operation.body, tokens[scenario.actor])
				if scenario.allowed && status != 200 {
					t.Fatalf("%s %s: %d %s", operation.method, operation.target, status, body)
				}
				if !scenario.allowed && status != 401 && status != 403 {
					t.Fatalf("forbidden action accepted or failed unexpectedly: %d %s", status, body)
				}
			}
			for _, table := range []string{"posts", "music"} {
				id := postID
				if table == "music" {
					id = trackID
				}
				var count int
				if err := db.Get(&count, "SELECT count(*) FROM "+table+" WHERE id=?", id); err != nil {
					t.Fatal(err)
				}
				if (count == 0) != scenario.allowed {
					t.Fatalf("wrong row state for %s: %d", table, count)
				}
				if !scenario.allowed {
					var title string
					if err := db.Get(&title, "SELECT title FROM "+table+" WHERE id=?", id); err != nil || title != "Original" {
						t.Fatalf("denied update changed data: %s %v", title, err)
					}
				}
			}
			for _, ext := range []string{".m4a", ".jpg"} {
				_, err := os.Stat(filepath.Join(consts.DirRoot, "music", scenario.name+ext))
				if scenario.allowed != os.IsNotExist(err) {
					t.Fatalf("wrong media deletion state: %v", err)
				}
			}
		})
	}
}
