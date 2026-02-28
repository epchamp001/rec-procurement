package users

import (
	"context"
	"time"

	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/domain"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/pkg/errs"
)

const createSQL = `
INSERT INTO users (login, password_hash, role, is_blocked, failed_login_attempts, created_at, updated_at)
VALUES ($1, $2, $3, FALSE, 0, $4, $4)
RETURNING id, login, password_hash, role, is_blocked, failed_login_attempts, locked_until, created_at, updated_at`

func (r *UsersPostgresRepo) Create(ctx context.Context, u *domain.User) error {
	now := time.Now()
	exec := r.tx.GetExecutor(ctx)
	var role string
	err := exec.QueryRow(ctx, createSQL,
		u.Login, u.PasswordHash, string(u.Role), now,
	).Scan(
		&u.ID, &u.Login, &u.PasswordHash, &role, &u.IsBlocked, &u.FailedLoginAttempts, &u.LockedUntil, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return errs.New(errs.CodeRecordAlreadyExists, "login already exists")
		}
		return errs.Wrap(err, errs.CodeDatabaseError, "Create user")
	}
	u.Role = domain.Role(role)
	return nil
}
