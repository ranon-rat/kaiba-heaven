package users

type RepoDB interface {
	// you have to upload the images dude
	InsertUser(newUser *NewUser) (int, error)
	DeleteUser(id int) error
	GetUserByID(id int) (*User, error)
	GetUserBasicInfo(id int) (*BasicUserInfo, error)
	// obviamente deberia de ser en base a un offset
	SearchUsers(searchQueries *SearchUser) ([]User, error)
	UpdateUser(update *UpdateUser) error
	// security stuff
	ChangePassword(updatedBy, userID int, password string) error
	ChangeHashedPassword(updatedBy, userID int, hash string) error
	//
	GetHashedPasswordByUsername(username string) (*GetHashedPasswordResponse, error)
	//
	UpdateLastLogin(id int) error
	DisableUser(*DisableUser) error
	//
	GetAllBannedSessions() ([]BannedSession, error)
	DeleteOldSessions() error
	BanSession(id string) error
}

type UserCache interface {
	GetByID(id int) (*BasicUserInfo, error)
	Set(user *BasicUserInfo)
	Delete(id int)
}

type BannedSessionsCache interface {
	IsBanned(id string) bool
	Set(id string)
}
