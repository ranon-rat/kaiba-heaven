package passwordReset

type RepoDB interface {
	InsertPasswordReset(passwordReset *InsertPasswordReset) error
	SelectPasswordReset(search string) ([]PasswordReset, error)
	GetPasswordResetByID(id int) (*PasswordReset, error)
	DeletePasswordReset(id int) error
	DeleteOldPasswords() error
}
