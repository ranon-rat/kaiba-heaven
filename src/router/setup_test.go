package router

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
	dbFile "github.com/ranon-rat/kaiba-heaven/db"
	"github.com/ranon-rat/kaiba-heaven/src/cache"
	catkeyDB "github.com/ranon-rat/kaiba-heaven/src/db/catkey"
	musicDB "github.com/ranon-rat/kaiba-heaven/src/db/music"
	passwordResetDB "github.com/ranon-rat/kaiba-heaven/src/db/passwordReset"
	playlistDB "github.com/ranon-rat/kaiba-heaven/src/db/playlist"
	postsDB "github.com/ranon-rat/kaiba-heaven/src/db/posts"
	usersDB "github.com/ranon-rat/kaiba-heaven/src/db/users"
	"github.com/ranon-rat/kaiba-heaven/src/domain"
	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
	"github.com/ranon-rat/kaiba-heaven/src/domain/music"
	"github.com/ranon-rat/kaiba-heaven/src/domain/proof"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
)

func TestRoutesAndSQLite(t *testing.T) {
	previousRoot := consts.DirRoot
	consts.DirRoot = t.TempDir()
	defer func() {
		consts.DirRoot = previousRoot
	}()
	db, err := sqlx.Connect("sqlite3", "file:"+filepath.Join(t.TempDir(), "test.db")+"?_foreign_keys=on")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec(dbFile.InitSQL); err != nil {
		t.Fatal(err)
	}
	r := &domain.Repositories{UsersDB: usersDB.NewUserDB(db), PasswordResetDB: passwordResetDB.NewPasswordResetRepo(db), CatKeyDB: catkeyDB.NewCatKeyDB(db), MusicDB: musicDB.NewMusicDB(db), PlaylistDB: playlistDB.NewPlaylistDB(db), PostsDB: postsDB.NewPostDB(db)}
	r.UsersCache = cache.NewUserCache(r)
	r.BannedSessions = cache.NewBannedSession(r)
	r.UsedProofOfWork = cache.NewUsedProofOfWork()
	r.CatKeyCache, err = cache.NewCatKeyCache(r)
	if err != nil {
		t.Fatal(err)
	}
	uid, err := r.UsersDB.InsertUser(&users.NewUser{NewUserBasicInfo: users.NewUserBasicInfo{BasicImportantInfo: users.BasicImportantInfo{RoleID: 1, Username: "superadmin"}, Name: "Super Admin"}, Password: "old-password"})
	if err != nil || uid == 0 {
		t.Fatalf("insert user: %d %v", uid, err)
	}
	app := newApp(r)
	request := func(method, target, body, token string, status int) []byte {
		t.Helper()
		req := httptest.NewRequest(method, target, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		switch {
		case method == "POST" && target == "/public/login":
			req.Header.Set(consts.HeaderPoW, "Bearer "+testProofToken(t, proof.Login))
		case method == "POST" && target == "/public/password-reset":
			req.Header.Set(consts.HeaderPoW, "Bearer "+testProofToken(t, proof.PasswordChangeRequest))
		case method == "PUT" && target == "/users/password-change":
			req.Header.Set(consts.HeaderPoW, "Bearer "+testProofToken(t, proof.ChangePassword))
		}
		res, err := app.Test(req, fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != status {
			t.Fatalf("%s %s: got %d want %d: %s", method, target, res.StatusCode, status, data)
		}
		return data
	}
	loginAs := func(username, password string) string {
		t.Helper()
		var out struct {
			Token string `json:"token"`
		}
		data := request("POST", "/public/login", `{"username":"`+username+`","password":"`+password+`"}`, "", 200)
		if err := json.Unmarshal(data, &out); err != nil || out.Token == "" {
			t.Fatalf("login: %s %v", data, err)
		}
		return out.Token
	}
	for _, target := range []string{"/posts/individual?id=1", "/playlist/individual?id=1", "/users/me", "/uploads/missing.png"} {
		request("GET", target, "", "", 401)
	}
	token := loginAs("superadmin", "old-password")
	if err := os.MkdirAll(filepath.Join(consts.DirRoot, "music"), 0o750); err != nil {
		t.Fatal(err)
	}
	for _, filename := range []string{"track with spaces.m4a", "track with spaces.jpg"} {
		content := []byte("stored in music: " + filename)
		if err := os.WriteFile(filepath.Join(consts.DirRoot, "music", filename), content, 0o644); err != nil {
			t.Fatal(err)
		}
		url := "/music/" + strings.ReplaceAll(filename, " ", "%20")
		request("GET", url, "", "", 401)
		if result := request("GET", url, "", token, 200); !bytes.Equal(result, content) {
			t.Fatalf("wrong music file: %s", result)
		}
	}
	request("GET", "/users/me", "", token, 200)
	request("POST", "/users/new-user", `{"username":"normaluser","name":"Normal User","role_id":3,"password":"password"}`, token, 200)
	data := request("GET", "/users/search?search=normaluser&role=3&disable=false", "", token, 200)
	var found struct {
		Users []users.User `json:"users"`
	}
	if err := json.Unmarshal(data, &found); err != nil || len(found.Users) != 1 || found.Users[0].Username != "normaluser" {
		t.Fatalf("search filters: %s %v", data, err)
	}
	normalToken := loginAs("normaluser", "password")
	request("POST", "/users/new-user", `{}`, normalToken, 403)
	request("POST", "/posts/new", `{"title":"Post","content":"Body","categories":["cat","cat"],"keywords":["key"]}`, token, 200)
	request("GET", "/posts/individual?id=1", "", token, 200)
	request("GET", "/posts/by-user?id=1", "", token, 200)
	request("GET", "/posts/search?search_title=Post&author=superadmin&categories=cat&keywords=key", "", token, 200)
	request("PUT", "/posts/update", `{"id":1,"title":"Changed","content":"Body"}`, normalToken, 403)
	request("PUT", "/posts/update", `{"id":1,"title":"Changed","content":"Body"}`, token, 200)
	// Exercise the upload URL through storage, the static route and deletion.
	var upload bytes.Buffer
	form := multipart.NewWriter(&upload)
	part, err := form.CreateFormFile("thumbnail", "cover.png")
	if err != nil {
		t.Fatal(err)
	}
	png, err := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+jU1sAAAAASUVORK5CYII=")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(png); err != nil {
		t.Fatal(err)
	}
	if err := form.WriteField("title", "With image"); err != nil {
		t.Fatal(err)
	}
	for _, field := range [][2]string{{"categories", "photo"}, {"categories", "note"}, {"keywords", "frontend"}} {
		if err := form.WriteField(field[0], field[1]); err != nil {
			t.Fatal(err)
		}
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/posts/new", &upload)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("upload status: %d", res.StatusCode)
	}
	post, err := r.PostsDB.GetPostByID(2)
	if err != nil || post.ThumbnailURL == nil {
		t.Fatalf("uploaded post: %v %v", post, err)
	}
	if post.Categories == nil || !strings.Contains(*post.Categories, "photo") || !strings.Contains(*post.Categories, "note") || post.Keywords == nil || *post.Keywords != "frontend" {
		t.Fatalf("multipart tags were not saved: %+v", post)
	}
	uploadedURL := *post.ThumbnailURL
	if data := request("GET", uploadedURL, "", token, 200); !bytes.Equal(data, png) {
		t.Fatal("served upload differs")
	}
	request("PUT", "/posts/update", `{"id":2,"title":"Kept image","content":"Body"}`, token, 200)
	post, err = r.PostsDB.GetPostByID(2)
	if err != nil || post.ThumbnailURL == nil || *post.ThumbnailURL != uploadedURL {
		t.Fatalf("image preservation: %v %v", post, err)
	}
	request("DELETE", "/posts/individual?id=2", "", token, 200)
	if _, err := os.Stat(filepath.Join(consts.DirRoot, uploadedURL)); !os.IsNotExist(err) {
		t.Fatalf("deleted thumbnail remains: %v", err)
	}
	request("POST", "/posts/comments/new", `{"post_id":1,"content":"Comment","user_id":2}`, token, 200)
	request("GET", "/posts/comments/by-post?id=1", "", token, 200)
	request("DELETE", "/posts/comments/delete?id=999", "", token, 500)
	request("DELETE", "/posts/comments/delete?id=1", "", token, 200)
	request("POST", "/playlist/new", `{"name":"List","description":"Description","categories":["Ambient","Shared"],"keywords":["night"]}`, token, 200)
	request("GET", "/playlist/individual?id=1", "", token, 200)
	pl, err := r.PlaylistDB.GetPlaylistByID(1)
	if err != nil || pl.Categories == nil || !strings.Contains(*pl.Categories, "Ambient") || pl.Keywords == nil || *pl.Keywords != "night" {
		t.Fatalf("playlist tags missing: %+v %v", pl, err)
	}
	data = request("GET", "/playlist/search?categories=Ambient&keywords=night", "", token, 200)
	var playlists []json.RawMessage
	if err := json.Unmarshal(data, &playlists); err != nil || len(playlists) != 1 {
		t.Fatalf("playlist tag filters: %s %v", data, err)
	}
	data = request("GET", "/playlist/search?keywords=missing", "", token, 200)
	if err := json.Unmarshal(data, &playlists); err != nil || len(playlists) != 0 {
		t.Fatalf("unexpected playlist results: %s %v", data, err)
	}
	request("PUT", "/playlist/put", `{"id":1,"name":"Changed List","description":"New"}`, token, 200)
	pl, err = r.PlaylistDB.GetPlaylistByID(1)
	if err != nil || pl.Categories != nil || pl.Keywords != nil {
		t.Fatalf("playlist tags were not cleared: %+v %v", pl, err)
	}
	request("GET", "/playlist/search?search=Changed", "", token, 200)
	mid, err := r.MusicDB.NewMusic(&music.NewMusic{NewMusicBasic: music.NewMusicBasic{Title: "Song", CreatedBy: &uid}, OriginalURL: "test", MusicURL: "/music/test.m4a", ThumbnailURL: "/music/test.jpg"})
	if err != nil || mid != 1 {
		t.Fatalf("music insert: %d %v", mid, err)
	}
	request("GET", "/music/individual?id=1", "", token, 200)
	request("GET", "/music/search?search_title=Song&author=superadmin", "", token, 200)
	request("PUT", "/music/update", `{"id":1,"original_url":"test","title":"Changed Song","categories":["cat"]}`, token, 200)
	request("POST", "/music/comments/new", `{"music_id":1,"content":"Hello","user_id":2}`, token, 200)
	request("GET", "/music/comments/get?id=1", "", token, 200)
	var author int
	if err := db.Get(&author, "SELECT user_id FROM music_comments WHERE id=1"); err != nil || author != uid {
		t.Fatalf("comment author: %d %v", author, err)
	}
	request("DELETE", "/music/comments/delete?id=1", "", token, 200)
	request("POST", "/playlist/members/new", `{"music_id":1,"playlist_id":1}`, token, 200)
	request("GET", "/playlist/by-member?id=1", "", token, 200)
	request("GET", "/music/playlist?id=1", "", token, 200)
	request("DELETE", "/playlist/members/del", `{"music_id":1,"playlist_id":1}`, token, 200)
	request("POST", "/users/disable", `{"id":2,"disable":true}`, token, 200)
	request("GET", "/users/me", "", normalToken, 401)
	request("POST", "/users/disable", `{"id":2,"disable":false}`, token, 200)
	request("POST", "/public/password-reset", `{"username":"normaluser","new_password":"replacement"}`, "", 200)
	request("GET", "/password-resets/", "", token, 200)
	if _, err := db.Exec("UPDATE request_password_resets SET expires_at=datetime('now','-1 hour') WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	request("GET", "/password-resets/validate?id=1", "", token, 500)
	keysOf := func(id int) (publicKey, backup *string) {
		t.Helper()
		if err := db.QueryRow("SELECT public_key, encrypted_private_key FROM users WHERE id=?", id).Scan(&publicKey, &backup); err != nil {
			t.Fatal(err)
		}
		return
	}
	setKeys := func(id int) {
		t.Helper()
		if _, err := db.Exec("UPDATE users SET public_key='pk', encrypted_private_key='old-backup' WHERE id=?", id); err != nil {
			t.Fatal(err)
		}
	}
	// An approved reset request removes the member's keypair.
	setKeys(2)
	request("POST", "/public/password-reset", `{"username":"normaluser","new_password":"replacement"}`, "", 200)
	request("GET", "/password-resets/validate?id=1", "", token, 200)
	if pk, backup := keysOf(2); pk != nil || backup != nil {
		t.Fatalf("reset kept keys: %v %v", pk, backup)
	}
	request("GET", "/users/me", "", normalToken, 401)
	normalToken = loginAs("normaluser", "replacement")
	// Someone else changing the password removes the keypair too.
	setKeys(2)
	request("PUT", "/users/password-change", `{"user_id":2,"new_password":"by-admin","encrypted_private_key":"ignored"}`, token, 200)
	if pk, backup := keysOf(2); pk != nil || backup != nil {
		t.Fatalf("admin change kept keys: %v %v", pk, backup)
	}
	loginAs("normaluser", "by-admin")
	// Your own change needs the current password and keeps the keypair with
	// the re-encrypted backup.
	setKeys(1)
	request("PUT", "/users/password-change", `{"user_id":1,"new_password":"new-password"}`, token, 400)
	request("PUT", "/users/password-change", `{"user_id":1,"new_password":"new-password","current_password":"wrong"}`, token, 400)
	request("PUT", "/users/password-change", `{"user_id":1,"new_password":"new-password","current_password":"old-password","encrypted_private_key":"new-backup"}`, token, 200)
	if pk, backup := keysOf(1); pk == nil || *pk != "pk" || backup == nil || *backup != "new-backup" {
		t.Fatalf("self change keys: %v %v", pk, backup)
	}
	request("GET", "/users/me", "", token, 401)
	token = loginAs("superadmin", "new-password")
	request("DELETE", "/public/unlog", "", token, 200)
	request("GET", "/users/me", "", token, 401)
	sessions, err := r.UsersDB.GetAllBannedSessions()
	if err != nil || len(sessions) != 1 {
		t.Fatalf("persistent logout: %v %v", sessions, err)
	}
	if _, err := db.Exec("DELETE FROM users WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.PlaylistDB.GetPlaylistByID(1); err != nil {
		t.Fatalf("playlist with deleted author: %v", err)
	}
	if _, err := r.MusicDB.GetMusicByID(1); err != nil {
		t.Fatalf("music with deleted author: %v", err)
	}
}
