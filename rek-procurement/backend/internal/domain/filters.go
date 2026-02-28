package domain

type UserListFilter struct {
	Search    string
	Role      Role
	IsBlocked *bool
	Limit     int32
	Offset    int32
}

type AuditListFilter struct {
	ActorUserID *int64
	Action      string
	EntityType  string
	DateFrom    string
	DateTo      string
	Limit       int32
	Offset      int32
}
