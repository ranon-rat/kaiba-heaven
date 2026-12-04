package usersC

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain/messages"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
)

type keyUserRepo struct {
	users.RepoDB
	old     *users.KeyInfo
	updated *users.KeyInfo
}

func (r *keyUserRepo) GetKeysInfo(id int) (*users.KeyInfo, error) {
	return r.old, nil
}

func (r *keyUserRepo) UpdateKeys(update *users.KeyInfo) error {
	r.updated = update
	return nil
}

type keyMessagesRepo struct {
	messages.RepoDB
	deletedCipherKeys bool
	deletedMessages   bool
}

func (r *keyMessagesRepo) DeleteCipherKeys(userID int) error {
	r.deletedCipherKeys = true
	return nil
}

func (r *keyMessagesRepo) DeleteDirectMessages(userID int) error {
	r.deletedMessages = true
	return nil
}

type keyUserCache struct {
	users.UserCache
	deletedID int
}

func (c *keyUserCache) Delete(id int) {
	c.deletedID = id
}

func TestPutKeyInfoDeletesConversationsOnlyWhenPublicKeyChanges(t *testing.T) {
	for _, scenario := range []struct {
		name       string
		oldKey     string
		newKey     string
		wantDelete bool
	}{
		{name: "same keypair", oldKey: "same", newKey: "same"},
		{name: "new keypair", oldKey: "old", newKey: "new", wantDelete: true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			previousUDB, previousMDB, previousCache := uDB, mDB, uCache
			t.Cleanup(func() {
				uDB, mDB, uCache = previousUDB, previousMDB, previousCache
			})

			oldKey := scenario.oldKey
			userRepo := &keyUserRepo{old: &users.KeyInfo{ID: 1, PublicKey: &oldKey}}
			messageRepo := &keyMessagesRepo{}
			userCache := &keyUserCache{}
			uDB = userRepo
			mDB = messageRepo
			uCache = userCache

			app := fiber.New()
			app.Put("/", func(c fiber.Ctx) error {
				c.Locals("user", &users.AccountJWT{BasicUserInfo: users.BasicUserInfo{
					ID: 1, BasicImportantInfo: users.BasicImportantInfo{Username: "alice"},
				}})
				return PutKeyInfo(c)
			})
			body := `{"public_key":"` + scenario.newKey + `","encrypted_private_key":"encrypted"}`
			request := httptest.NewRequest("PUT", "/", strings.NewReader(body))
			request.Header.Set("Content-Type", "application/json")
			response, err := app.Test(request)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			if response.StatusCode != 200 {
				t.Fatalf("unexpected status: %d", response.StatusCode)
			}
			if userRepo.updated == nil || userRepo.updated.PublicKey == nil || *userRepo.updated.PublicKey != scenario.newKey {
				t.Fatalf("keys were not updated: %+v", userRepo.updated)
			}
			if messageRepo.deletedCipherKeys != scenario.wantDelete || messageRepo.deletedMessages != scenario.wantDelete {
				t.Fatalf("unexpected cleanup: cipher=%v messages=%v", messageRepo.deletedCipherKeys, messageRepo.deletedMessages)
			}
			if userCache.deletedID != 1 {
				t.Fatalf("user cache was not invalidated: %d", userCache.deletedID)
			}
		})
	}
}
