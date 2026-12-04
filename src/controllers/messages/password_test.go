package messagesC

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain/messages"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
)

type resetMessagesRepo struct {
	messages.RepoDB
	deletedMessages, deletedKeys int
	failure                      bool
}

func (r *resetMessagesRepo) DeleteDirectMessages(id int) error {
	if r.failure {
		return errors.New("database unavailable")
	}
	r.deletedMessages = id
	return nil
}
func (r *resetMessagesRepo) DeleteCipherKeys(id int) error { r.deletedKeys = id; return nil }

func TestResetMessagePassword(t *testing.T) {
	for _, scenario := range []struct {
		name, body string
		failure    bool
		status     int
	}{
		{"confirmed", `{"confirmation":"DELETE MY DMS","user_id":999}`, false, 200},
		{"unconfirmed", `{"confirmation":""}`, false, 400},
		{"delete failure", `{"confirmation":"DELETE MY DMS"}`, true, 500},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			oldM := mDB
			t.Cleanup(func() { mDB = oldM })
			mr := &resetMessagesRepo{failure: scenario.failure}
			mDB = mr
			app := fiber.New()
			app.Post("/", func(c fiber.Ctx) error {
				c.Locals("user", &users.AccountJWT{BasicUserInfo: users.BasicUserInfo{ID: 7}})
				return ResetPassword(c)
			})
			req := httptest.NewRequest("POST", "/", strings.NewReader(scenario.body))
			req.Header.Set("Content-Type", "application/json")
			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != scenario.status {
				t.Fatalf("status=%d", resp.StatusCode)
			}
			if scenario.status == 200 {
				if mr.deletedMessages != 7 || mr.deletedKeys != 7 {
					t.Fatalf("reset must clear only authenticated user's DMs and cipher keys: %+v", mr)
				}
			} else if mr.deletedKeys != 0 {
				t.Fatal("reset continued after rejection or failure")
			}
		})
	}
}
