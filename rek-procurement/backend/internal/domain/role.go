package domain

type Role string

const (
	RoleAdmin    Role = "admin"
	RolePurchaser Role = "purchaser"
	RoleSupplier  Role = "supplier"
	RoleViewer    Role = "viewer"
)

func (r Role) Valid() bool {
	switch r {
	case RoleAdmin, RolePurchaser, RoleSupplier, RoleViewer:
		return true
	default:
		return false
	}
}

func (r Role) IsAdmin() bool {
	return r == RoleAdmin
}
