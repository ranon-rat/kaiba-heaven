package proof

type Intention = int

const (
	Login Intention = iota
	ChangePassword
	PasswordChangeRequest
)
