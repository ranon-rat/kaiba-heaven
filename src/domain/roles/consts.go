package roles

type Role int

const (
	_ Role = iota
	RoleSuperAdmin
	RoleAdmin
	RoleNormal
)
