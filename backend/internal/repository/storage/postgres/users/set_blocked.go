package users

import (
	"context"
	"time"

	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/pkg/errs"
)

const setBlockedSQL = `UPDATE users SET is_blocked = $1, updated_at = $2 WHERE id = $3`

func (r *UsersPostgresRepo) SetBlocked(ctx context.Context, id int64, blocked bool) error {
	exec := r.tx.GetExecutor(ctx)
	now := time.Now()
	cmd, err := exec.Exec(ctx, setBlockedSQL, blocked, now, id)
	if err != nil {
		return errs.Wrap(err, errs.CodeDatabaseError, "SetBlocked")
	}
	if cmd.RowsAffected() == 0 {
		return errs.New(errs.CodeRecordNotFound, "user not found")
	}
	return nil
}
