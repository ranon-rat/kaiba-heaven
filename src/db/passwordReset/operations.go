package passwordResetDB

import (
	"fmt"

	"github.com/ranon-rat/kaiba-heaven/src/domain/passwordReset"
	"golang.org/x/crypto/bcrypt"
)

// DeleteOldPasswords implements [passwordReset.RepositoryDB].
func (r *PasswordResetRepo) DeleteOldPasswords() error {
	_, err := r.db.Exec("DELETE FROM request_password_resets WHERE current_timestamp>expires_at ")
	return err
}

/*
CREATE TABLE IF NOT EXISTS request_password_resets (

	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
	hashed_password VARCHAR(60) NOT NULL,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	expires_at TIMESTAMP DEFAULT (datetime('now', '+1 hour'))

);
*/
func (r PasswordResetRepo) InsertPasswordReset(passwordReset *passwordReset.InsertPasswordReset) error {
	query := `
        INSERT INTO request_password_resets (
                user_id,
                hashed_password
        ) VALUES (:user_id, :hashed_password  ) 
        ON CONFLICT (user_id) DO 
           UPDATE SET hashed_password = :hashed_password, 
           expires_at = datetime('now', '+1 hour')
        `

	if err := r.db.Get(&passwordReset.UserID, "SELECT id FROM users WHERE username=?", passwordReset.Username); err != nil {
		return err
	}
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(passwordReset.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("error generating hashed password: %w", err)
	}
	passwordReset.HashedPassword = string(hashedPassword)
	_, err = r.db.NamedExec(query, passwordReset)
	if err != nil {
		return fmt.Errorf("error inserting password reset: %w", err)
	}
	return nil
}

var baseSelectPasswordReset = `
        SELECT 
                rpr.*,
                u.username
        FROM request_password_resets rpr
        JOIN users u ON u.id = rpr.user_id
`

func (r PasswordResetRepo) SelectPasswordReset(search string) ([]passwordReset.PasswordReset, error) {
	query := fmt.Sprintf(`%s WHERE LOWER(u.username) LIKE ?1 AND rpr.expires_at > CURRENT_TIMESTAMP`, baseSelectPasswordReset)
	passwordResets := []passwordReset.PasswordReset{}
	err := r.db.Select(&passwordResets, query, "%"+search+"%")
	if err != nil {
		return nil, fmt.Errorf("error selecting password reset: %w", err)
	}
	return passwordResets, nil
}

func (r PasswordResetRepo) GetPasswordResetByID(id int) (*passwordReset.PasswordReset, error) {
	query := fmt.Sprintf(`%s WHERE rpr.id = ?1 AND rpr.expires_at > CURRENT_TIMESTAMP`, baseSelectPasswordReset)
	passwordReset := passwordReset.PasswordReset{}
	err := r.db.Get(&passwordReset, query, id)
	if err != nil {
		return nil, fmt.Errorf("error getting password reset by id: %w", err)
	}
	return &passwordReset, nil
}

func (r PasswordResetRepo) DeletePasswordReset(id int) error {
	query := `DELETE FROM request_password_resets WHERE id = ?1`
	_, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("error deleting password reset: %w", err)
	}
	return nil
}
