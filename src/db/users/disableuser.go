package usersDB

import "github.com/ranon-rat/kaiba-heaven/src/domain/users"

// DisableUser implements [users.RepoDB].
func (u *UserDB) DisableUser(user *users.DisableUser) error {
	if user.DisableUser {
		return u.DeactivateUser(user)
	}
	return u.ActivateUser(user)
}

func (u *UserDB) DeactivateUser(user *users.DisableUser) error {
	query := `
	UPDATE users u
	SET
		u.disabled_description=:disabled_description,
		u.disabled_user=true,
		u.disabled_at=CURRENT_TIMESTAMP,
		u.updated_at=CURRENT_TIMESTAMP
		u.disable_by=:disabled_by
	WHERE 
		u.id=:id

	`
	_, err := u.DB.NamedExec(query, user)
	return err

}
func (u *UserDB) ActivateUser(user *users.DisableUser) error {
	query := `
	UPDATE users u
	SET
		u.disabled_description=NULL
		u.disabled_user=false,
		u.disabled_at=NULL,
		u.updated_at=CURRENT_TIMESTAMP
		u.disable_by=NULL
	WHERE 
		u.id=:id

	`
	_, err := u.DB.NamedExec(query, user)
	return err
}
