package users

import (
	"context"
	"time"

	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/pkg/errs"
)

const resetAttemptsSQL = `UPDATE users SET failed_login_attempts = 0, locked_until = NULL, updated_at = $1 WHERE id = $2`

func (r *UsersPostgresRepo) ResetLoginAttempts(ctx context.Context, id int64) error {
	exec := r.tx.GetExecutor(ctx)
	now := time.Now()
	cmd, err := exec.Exec(ctx, resetAttemptsSQL, now, id)
	if err != nil {
		return errs.Wrap(err, errs.CodeDatabaseError, "ResetLoginAttempts")
	}
	if cmd.RowsAffected() == 0 {
		return errs.New(errs.CodeRecordNotFound, "user not found")
	}
	return nil
}
