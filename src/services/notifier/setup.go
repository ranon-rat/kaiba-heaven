package notifier

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/ranon-rat/kaiba-heaven/src/domain"
	"github.com/ranon-rat/kaiba-heaven/src/domain/notifications"
	"github.com/ranon-rat/kaiba-heaven/src/domain/roles"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
)

var nDB notifications.RepoDB
var uCache users.UserCache
var uDB users.RepoDB

func Setup(repos *domain.Repositories) {
	nDB = repos.Notifications
	uCache = repos.UsersCache
	uDB = repos.UsersDB
}

var mentionRegex = regexp.MustCompile("@" + users.AllowedUsernameRegexStr)

func NotifyIfMention(doneBy int, content string, sendTo string) error {
	mentions := SearchForMentions(content)
	currentGuy, err := uCache.GetByID(doneBy)
	if err != nil {
		return err
	}
	for _, who := range mentions {
		if who == "everyone" {
			return NotifyEveryone(currentGuy, sendTo)
		}
		if who == currentGuy.Username {
			continue
		}
		mentionedGuy, _ := uCache.GetByUsername(who)
		if mentionedGuy == nil {
			continue
		}

		if err := nDB.NewNotification(&notifications.NewNotification{
			Content:    fmt.Sprintf("You have been mentioned by %s", currentGuy.Username),
			UserID:     mentionedGuy.ID,
			RedirectTo: sendTo,
		}); err != nil {
			return err
		}
	}
	return nil
}

func NotifyEveryone(doneBy *users.BasicUserInfo, sendTo string) error {
	if doneBy.RoleID != roles.RoleSuperAdmin {
		return errors.New("guy is not superadmin, not allowed")
	}
	all, err := uDB.GetAllIDs()
	if err != nil {
		return err
	}
	for _, idToSend := range all {
		if idToSend == doneBy.ID {
			continue
		}
		if err := nDB.NewNotification(&notifications.NewNotification{
			Content:    fmt.Sprintf("You have been mentioned by %s", doneBy.Username),
			UserID:     idToSend,
			RedirectTo: sendTo,
		}); err != nil {
			return err
		}
	}

	return nil
}
func SearchForMentions(content string) []string {
	matches := mentionRegex.FindAllString(content, 10)
	out := make([]string, 0, len(matches))
	for _, match := range matches {
		out = append(out, strings.TrimPrefix(match, "@"))
	}
	return out
}
