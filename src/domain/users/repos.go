package users

type RepoDB interface {
	// you have to upload the images dude
	InsertUser(newUser *NewUser) (int, error)
	DeleteUser(id int) error
	GetUserByID(id int) (*User, error)
	GetUserBasicInfo(id int) (*BasicUserInfo, error)
	GetAllIDs() ([]int, error)
	// obviamente deberia de ser en base a un offset
	SearchUsers(searchQueries *SearchUser) ([]User, error)
	UpdateUser(update *UpdateUser) error
	// security stuff
	// keyBackup is the private-key backup encrypted with the new password.
	// nil removes the keypair, since the old backup is tied to the old password.
	ChangePassword(updatedBy, userID int, password string, keyBackup *string) error
	ChangeHashedPassword(updatedBy, userID int, hash string, keyBackup *string) error
	//
	GetHashedPasswordByUsername(username string) (*GetHashedPasswordResponse, error)
	//
	UpdateLastLogin(id int) error
	DisableUser(*DisableUser) error
	//
	GetAllBannedSessions() ([]BannedSession, error)
	DeleteOldSessions() error
	BanSession(id string) error
	// maybe i should hash the password before doing the verification with bcrypt?
	// maybe? nah
	UpdateKeys(*KeyInfo) error
	GetKeysInfo(id int) (*KeyInfo, error)
	// now the cipher keys!!
	GetUserBasicInfoByUsername(username string) (*BasicUserInfo, error)
}

type UserCache interface {
	GetByID(id int) (*BasicUserInfo, error)
	GetByUsername(username string) (*BasicUserInfo, error)
	Set(user *BasicUserInfo)
	Delete(id int)
}

type BannedSessionsCache interface {
	IsBanned(id string) bool
	Set(id string)
}
