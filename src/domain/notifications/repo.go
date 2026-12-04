package notifications

type RepoDB interface {
	NewNotification(*NewNotification) error
	MakeNotificationsSeen(userID int) error
	MakeSelectedNotificationsSeen(userID int, ids []int) error
	DeleteAllNotifications(userID int) error
	GetCountNotSeenNotifications(userID int) (int, error)
	GetNotifications(*Search) ([]Notification, error)
}
