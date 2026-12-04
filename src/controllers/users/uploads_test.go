package usersC

import (
	"bytes"
	"encoding/base64"
	"errors"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
	"github.com/ranon-rat/kaiba-heaven/src/domain/roles"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
	"github.com/ranon-rat/kaiba-heaven/src/services/localfiles"
)

type uploadUserRepo struct {
	users.RepoDB
	insert func(*users.NewUser) (int, error)
}

func (r uploadUserRepo) InsertUser(user *users.NewUser) (int, error) {
	return r.insert(user)
}

func TestCreateUserUploadsBeforeInsertAndCleansFailures(t *testing.T) {
	for _, scenario := range []struct {
		name       string
		badImage   bool
		insertFail bool
	}{
		{name: "success"}, {name: "invalid profile image", badImage: true}, {name: "insert failure", insertFail: true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			previousRoot, previousLocal, previousRepo := consts.DirRoot, local, uDB
			consts.DirRoot = t.TempDir()
			local = localfiles.New()
			t.Cleanup(func() {
				consts.DirRoot, local, uDB = previousRoot, previousLocal, previousRepo
			})
			calls := 0
			uDB = uploadUserRepo{insert: func(user *users.NewUser) (int, error) {
				calls++
				if user.ProfilePictureURL == nil || user.ProfileBannerURL == nil {
					t.Fatal("images must be available when inserting the user")
				}
				for _, url := range []*string{user.ProfilePictureURL, user.ProfileBannerURL} {
					if _, err := os.Stat(filepath.Join(consts.DirRoot, strings.TrimPrefix(*url, "/"))); err != nil {
						t.Fatalf("image was not saved before insert: %v", err)
					}
				}
				if scenario.insertFail {
					return 0, errors.New("test insert failure")
				}
				return 42, nil
			}}
			app := fiber.New()
			app.Post("/", func(c fiber.Ctx) error {
				c.Locals("user", &users.AccountJWT{BasicUserInfo: users.BasicUserInfo{
					ID: 1, BasicImportantInfo: users.BasicImportantInfo{RoleID: roles.RoleSuperAdmin},
				}})
				return PostUser(c)
			})
			var body bytes.Buffer
			writer := multipart.NewWriter(&body)
			for name, value := range map[string]string{"username": "new-user", "name": "New User", "password": "password", "role_id": "3"} {
				if err := writer.WriteField(name, value); err != nil {
					t.Fatal(err)
				}
			}
			png, err := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+jU1sAAAAASUVORK5CYII=")
			if err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"banner_picture", "profile_picture"} {
				file, err := writer.CreateFormFile(name, "picture.png")
				if err != nil {
					t.Fatal(err)
				}
				data := png
				if scenario.badImage && name == "profile_picture" {
					data = []byte("not an image")
				}
				if _, err := file.Write(data); err != nil {
					t.Fatal(err)
				}
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			request := httptest.NewRequest("POST", "/", &body)
			request.Header.Set("Content-Type", writer.FormDataContentType())
			response, err := app.Test(request)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			wantStatus, wantFiles, wantCalls := 200, 2, 1
			if scenario.badImage || scenario.insertFail {
				wantStatus, wantFiles = 500, 0
			}
			if scenario.badImage {
				wantCalls = 0
			}
			files, err := os.ReadDir(filepath.Join(consts.DirRoot, "uploads"))
			if err != nil || response.StatusCode != wantStatus || len(files) != wantFiles || calls != wantCalls {
				t.Fatalf("status=%d files=%d calls=%d err=%v", response.StatusCode, len(files), calls, err)
			}
		})
	}
}
