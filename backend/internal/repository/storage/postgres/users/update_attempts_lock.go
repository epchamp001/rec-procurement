package users

import (
	"context"
	"time"

	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/pkg/errs"
)

const updateAttemptsLockSQL = `
UPDATE users SET failed_login_attempts = $1, locked_until = $2, updated_at = $3 WHERE id = $4`

func (r *UsersPostgresRepo) UpdateLoginAttemptsAndLock(ctx context.Context, id int64, attempts int, lockedUntil *time.Time) error {
	exec := r.tx.GetExecutor(ctx)
	now := time.Now()
	cmd, err := exec.Exec(ctx, updateAttemptsLockSQL, attempts, lockedUntil, now, id)
	if err != nil {
		return errs.Wrap(err, errs.CodeDatabaseError, "UpdateLoginAttemptsAndLock")
	}
	if cmd.RowsAffected() == 0 {
		return errs.New(errs.CodeRecordNotFound, "user not found")
	}
	return nil
}
