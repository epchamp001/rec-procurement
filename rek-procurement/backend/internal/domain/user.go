package domain

import "time"

type User struct {
	ID                   int64
	Login                string
	PasswordHash         string
	Role                 Role
	IsBlocked            bool
	FailedLoginAttempts  int
	LockedUntil          *time.Time
	CreatedAt            time.Time
	UpdatedAt            time.Time
}
