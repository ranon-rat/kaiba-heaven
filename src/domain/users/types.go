package users

import (
	"mime/multipart"
	"time"

	"github.com/ranon-rat/kaiba-heaven/src/domain/roles"
)

/*
CREATE TABLE IF NOT EXISTS users (

	id INTEGER PRIMARY KEY AUTOINCREMENT,
	role_id INTEGER NOT NULL,
	username VARCHAR(255) NOT NULL UNIQUE,
	name VARCHAR(255) NOT NULL,

	profile_picture_url TEXT DEFAULT NULL,
	profile_banner_url TEXT DEFAULT NULL,
	-- security things
	hashed_password VARCHAR(60) NOT NULL,
	valid_number INTEGER DEFAULT 0 NOT NULL,
	-- security
	added_by INTEGER,
	updated_by INTEGER,
	-- explains itself
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	-- this explains itself
	disabled_user BOOLEAN DEFAULT FALSE NOT NULL,
	disabled_at TIMESTAMP DEFAULT NULL,
	disabled_description VARCHAR(255) DEFAULT NULL,
	disabled_by INTEGER,
	last_login TIMESTAMP DEFAULT NULL,
	FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE,
	FOREIGN KEY (added_by) REFERENCES users(id) ON DELETE SET NULL,
	FOREIGN KEY (updated_by) REFERENCES users(id) ON DELETE SET NULL,
	FOREIGN KEY (disabled_by) REFERENCES users(id) ON DELETE SET NULL

);
*/
type UserUploads struct {
	ProfilePictureUploads []*multipart.FileHeader `json:"-" form:"profile_picture" db:"-" validate:"max=1"`
	ProfileBannerUploads  []*multipart.FileHeader `json:"-" form:"banner_picture" db:"-" validate:"max=1"`
}
type BasicImportantInfo struct {
	RoleID   roles.Role `json:"role_id" form:"role_id" db:"role_id" `
	Username string     `json:"username" form:"username" db:"username" validate:"max=255,min=1,required"`
}
type NewUserBasicInfo struct {
	BasicImportantInfo
	Name string `json:"name" form:"name" db:"name" validate:"max=255,min=1,required"`
	// some uploading stuff
	ProfilePictureURL *string `json:"profile_picture_url" form:"-" db:"profile_picture_url"` // just specify the path where it was installed
	ProfileBannerURL  *string `json:"profile_banner_url"  form:"-" db:"profile_banner_url"`
	// setup by the server
	AddedBy   *int `json:"added_by" form:"-" db:"added_by"`
	UpdatedBy *int `json:"updated_by" form:"-" db:"updated_by"`
}

type DisableInformation struct {
	DisableUser        bool       `json:"disable" db:"disabled_user"`
	DisabledAt         *time.Time `json:"disabled_at" db:"disabled_at"`
	DisableDescription *string    `json:"disabled_description" db:"disabled_description"`
	// setup by the server
	DisableBy *int `json:"disabled_by" db:"disabled_by"`
}
type DisableUser struct {
	ID int `json:"id" db:"id"`
	DisableInformation
}

type NewUser struct {
	NewUserBasicInfo
	UserUploads

	// security stuff
	Password       string `json:"password" form:"password" db:"-" validate:"required"`
	HashedPassword string `json:"-" form:"-" db:"hashed_password"`
	ValidNumber    int    `json:"-" form:"-" db:"valid_number"`
}
type User struct {
	ID                int        `json:"id" db:"id"`
	Rolename          string     `json:"role_name" db:"role_name"`
	AddedByUsername   *string    `json:"added_by_username" db:"added_by_username"`
	UpdatedByUsername *string    `json:"updated_by_username" db:"updated_by_username"`
	DisableByUsername *string    `json:"disbale_by_username" db:"disable_by_username"`
	CreatedAt         time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at" db:"updated_at"`
	LastLogin         *time.Time `json:"last_login" db:"last_login"`
	PublicKey         *string    `json:"public_key" db:"public_key"`
	DisableInformation
	NewUserBasicInfo
}

type BasicUserInfo struct {
	ID                int     `json:"id" db:"id"`
	ProfilePictureURL *string `json:"profile_picture_url" form:"-" db:"profile_picture_url"` // just specify the path where it was installed
	ValidNumber       int     `json:"valid_number" db:"valid_number"`
	DisableUser       bool    `json:"disable" db:"disabled_user"`
	PublicKey         *string `json:"public_key" db:"public_key"`
	BasicImportantInfo
}

type UpdateUser struct {
	ID int `json:"id" db:"id"`
	UserUploads
	NewUserBasicInfo
}
type KeyInfo struct {
	ID                  int     `json:"id" db:"id"`
	PublicKey           *string `json:"public_key" db:"public_key"`
	EncryptedPrivateKey *string `json:"encrypted_private_key" db:"encrypted_private_key"`
}
