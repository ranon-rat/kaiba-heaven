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
	UPDATE users
	SET
		disabled_description=:disabled_description,
		disabled_user=true,
		disabled_at=CURRENT_TIMESTAMP,
		updated_at=CURRENT_TIMESTAMP,
		disabled_by=:disabled_by
	WHERE 
		id=:id

	`
	_, err := u.DB.NamedExec(query, user)
	return err

}
func (u *UserDB) ActivateUser(user *users.DisableUser) error {
	query := `
	UPDATE users
	SET
		disabled_description=NULL,
		disabled_user=false,
		disabled_at=NULL,
		updated_at=CURRENT_TIMESTAMP,
		disabled_by=NULL
	WHERE 
		id=:id

	`
	_, err := u.DB.NamedExec(query, user)
	return err
}
