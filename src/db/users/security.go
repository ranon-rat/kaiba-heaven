package usersDB

import (
	"fmt"

	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
	"golang.org/x/crypto/bcrypt"
)

// ChangeHashedPassword implements [users.RepoDB].
// The password and the key backup change in one statement, so the backup can
// never end up encrypted with a password the account no longer has.
func (u *UserDB) ChangeHashedPassword(updatedBy int, userID int, hash string, keyBackup *string) error {
	query := `
	UPDATE users
	SET
		updated_by=?1,
		hashed_password=?2,
		valid_number=valid_number+1,
		updated_at=CURRENT_TIMESTAMP,
		public_key=CASE WHEN ?4 IS NULL THEN NULL ELSE public_key END,
		encrypted_private_key=CASE WHEN ?4 IS NULL OR public_key IS NULL THEN NULL ELSE ?4 END
	WHERE 
		id=?3
	`

	_, err := u.DB.Exec(query, updatedBy, hash, userID, keyBackup)
	return err
}

// ChangePassword implements [users.RepoDB].
func (u *UserDB) ChangePassword(updatedBy int, userID int, password string, keyBackup *string) error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return u.ChangeHashedPassword(updatedBy, userID, string(hashed), keyBackup)
}

// GetHashedPasswordByUsername implements [users.RepoDB].
func (u *UserDB) GetHashedPasswordByUsername(username string) (*users.GetHashedPasswordResponse, error) {
	query := `SELECT` + basicSelectColumns + " , u.hashed_password FROM users u WHERE u.username=?1"
	out := new(users.GetHashedPasswordResponse)
	if err := u.DB.Get(out, query, username); err != nil {
		return nil, err
	}
	return out, nil

}

// UpdateLastLogin implements [users.RepoDB].
func (u *UserDB) UpdateLastLogin(id int) error {
	query := `
	UPDATE users
	SET last_login=CURRENT_TIMESTAMP
	WHERE id=?1
	`
	_, err := u.DB.Exec(query, id)
	return err
}

// DeleteOldSessions implements [users.RepoDB].
func (u *UserDB) DeleteOldSessions() error {

	query := fmt.Sprintf(`
		DELETE FROM 
			banned_sessions 
		WHERE 
			created_at< (datetime('now', '-%d hour'))`,
		int(consts.LastingSession.Hours()))
	_, err := u.DB.Exec(query)
	return err
}

// GetAllBannedSessions implements [users.RepoDB].
func (u *UserDB) GetAllBannedSessions() ([]users.BannedSession, error) {
	query := `SELECT * FROM banned_sessions`
	out := []users.BannedSession{}
	if err := u.DB.Select(&out, query); err != nil {
		return nil, err
	}
	return out, nil
}

func (u *UserDB) BanSession(id string) error {
	query := `INSERT INTO banned_sessions (session)
		VALUES (?1)`
	_, err := u.DB.Exec(query, id)
	return err
}

const BaseSelectKeyInfo = `
SELECT 
	u.id,
	u.public_key,
	u.encrypted_private_key
FROM users u
`

// GetKeysInfo implements [users.RepoDB].
func (u *UserDB) GetKeysInfo(id int) (*users.KeyInfo, error) {
	query := BaseSelectKeyInfo + `
	WHERE u.id =?1	
	`
	out := new(users.KeyInfo)
	if err := u.DB.Get(out, query, id); err != nil {
		return nil, err
	}
	return out, nil
}

// UpdateKeys implements [users.RepoDB].
func (u *UserDB) UpdateKeys(update *users.KeyInfo) error {
	query := `
	UPDATE users
	SET
		public_key=:public_key,
		encrypted_private_key=:encrypted_private_key,
		updated_at=CURRENT_TIMESTAMP
	WHERE 
		id=:id
	`
	_, err := u.DB.NamedExec(query, update)
	return err
}
