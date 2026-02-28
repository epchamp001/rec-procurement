package users

import (
	"context"
	"errors"
	"time"

	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/domain"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/pkg/errs"

	"github.com/jackc/pgx/v5"
)

const getByLoginSQL = `
SELECT id, login, password_hash, role, is_blocked, failed_login_attempts, locked_until, created_at, updated_at
FROM users WHERE login = $1`

func (r *UsersPostgresRepo) GetByLogin(ctx context.Context, login string) (*domain.User, error) {
	exec := r.tx.GetExecutor(ctx)
	var u domain.User
	var role string
	var lockedUntil *time.Time
	err := exec.QueryRow(ctx, getByLoginSQL, login).Scan(
		&u.ID, &u.Login, &u.PasswordHash, &role, &u.IsBlocked, &u.FailedLoginAttempts,
		&lockedUntil, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.New(errs.CodeRecordNotFound, "user not found")
		}
		return nil, errs.Wrap(err, errs.CodeDatabaseError, "GetByLogin")
	}
	u.Role = domain.Role(role)
	u.LockedUntil = lockedUntil
	return &u, nil
}
