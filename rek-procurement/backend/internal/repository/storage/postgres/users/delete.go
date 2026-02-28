package users

import (
	"context"

	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/pkg/errs"
)

const deleteSQL = `DELETE FROM users WHERE id = $1`

func (r *UsersPostgresRepo) Delete(ctx context.Context, id int64) error {
	exec := r.tx.GetExecutor(ctx)
	cmd, err := exec.Exec(ctx, deleteSQL, id)
	if err != nil {
		return errs.Wrap(err, errs.CodeDatabaseError, "Delete user")
	}
	if cmd.RowsAffected() == 0 {
		return errs.New(errs.CodeRecordNotFound, "user not found")
	}
	return nil
}
