package notificationsDB

import (
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"

	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
	"github.com/ranon-rat/kaiba-heaven/src/domain/notifications"
)

const baseNotificationSelector = `
SELECT 
	n.id AS id,
	n.user_id,
	n.content,
	n.redirect_to,
	n.created_at,
	n.seen AS seen
FROM notifications n
`

// GetNotifications implements [notifications.RepoDB].
func (n *NotificationsDB) GetNotifications(search *notifications.Search) ([]notifications.Notification, error) {
	queryArgs := []string{baseNotificationSelector}
	whereArgs := []string{`WHERE n.user_id=?1`}
	args := []any{search.SearchedBy}
	if search.Search != "" {
		args = append(args, "%"+search.Search+"%")
		whereArgs = append(whereArgs, fmt.Sprintf("n.content LIKE ?%d", len(args)))
	}
	if search.Seen != nil {
		args = append(args, *search.Seen)
		whereArgs = append(whereArgs, fmt.Sprintf("n.seen =?%d", len(args)))
	}
	if search.AfterID > 0 {
		args = append(args, search.AfterID)
		whereArgs = append(whereArgs, fmt.Sprintf("n.id > ?%d", len(args)))
	}
	queryArgs = append(queryArgs, strings.Join(whereArgs, " AND "), "ORDER BY n.id ASC")

	queryArgs = append(queryArgs, fmt.Sprintf(" LIMIT %d OFFSET %d",
		consts.LimitElements,
		(search.Page-1)*consts.LimitElements))
	out := make([]notifications.Notification, 0, consts.LimitElements)
	if err := n.db.Select(&out, strings.Join(queryArgs, " "), args...); err != nil {
		return nil, err
	}
	return out, nil
}

// MakeNotificationsSeen implements [notifications.RepoDB].
func (n *NotificationsDB) MakeNotificationsSeen(userID int) error {

	query := `
	UPDATE notifications 
	SET seen=true
	WHERE user_id=?1
	`
	_, err := n.db.Exec(query, userID)
	return err
}
func (n *NotificationsDB) DeleteAllNotifications(userID int) error {
	query := `
	DELETE FROM notifications
	WHERE user_id=?1
	`
	_, err := n.db.Exec(query, userID)
	return err
}

// NewNotification implements [notifications.RepoDB].
func (n *NotificationsDB) NewNotification(newnot *notifications.NewNotification) error {
	query := `
	INSERT INTO notifications(
		user_id,
		content,
		redirect_to)
	VALUES (
		:user_id,
		:content,
		:redirect_to
	)
	`
	_, err := n.db.NamedExec(query, newnot)
	return err
}

func (n *NotificationsDB) GetCountNotSeenNotifications(userID int) (int, error) {
	query := `
	SELECT COUNT(*)
	FROM notifications
	WHERE user_id=?1 AND seen=false
	`
	count := 0
	if err := n.db.Get(&count, query, userID); err != nil {
		return 0, err
	}
	return count, nil
}

// MakeSelectedNotificationsSeen only updates notifications owned by the viewer.
func (n *NotificationsDB) MakeSelectedNotificationsSeen(userID int, ids []int) error {
	if len(ids) == 0 {
		return nil
	}
	query, args, err := sqlx.In(`UPDATE notifications SET seen=true WHERE user_id=? AND id IN (?)`, userID, ids)
	if err != nil {
		return err
	}
	_, err = n.db.Exec(n.db.Rebind(query), args...)
	return err
}
