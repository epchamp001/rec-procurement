package users

import (
	"context"
	"fmt"
	"time"

	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/domain"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/pkg/errs"
)

func (r *UsersPostgresRepo) List(ctx context.Context, f domain.UserListFilter) ([]*domain.User, int64, error) {
	exec := r.tx.GetExecutor(ctx)

	base := `FROM users WHERE 1=1`
	args := []interface{}{}
	argNum := 1
	if f.Search != "" {
		base += ` AND login ILIKE $` + fmt.Sprint(argNum)
		args = append(args, "%"+f.Search+"%")
		argNum++
	}
	if f.Role != "" {
		base += ` AND role = $` + fmt.Sprint(argNum)
		args = append(args, string(f.Role))
		argNum++
	}
	if f.IsBlocked != nil {
		base += ` AND is_blocked = $` + fmt.Sprint(argNum)
		args = append(args, *f.IsBlocked)
		argNum++
	}

	var total int64
	err := exec.QueryRow(ctx, `SELECT COUNT(*) `+base, args...).Scan(&total)
	if err != nil {
		return nil, 0, errs.Wrap(err, errs.CodeDatabaseError, "List count")
	}

	limit, offset := f.Limit, f.Offset
	if limit <= 0 {
		limit = 20
	}
	args = append(args, limit, offset)
	sel := `SELECT id, login, password_hash, role, is_blocked, failed_login_attempts, locked_until, created_at, updated_at ` +
		base + ` ORDER BY id LIMIT $` + fmt.Sprint(argNum) + ` OFFSET $` + fmt.Sprint(argNum+1)

	rows, err := exec.Query(ctx, sel, args...)
	if err != nil {
		return nil, 0, errs.Wrap(err, errs.CodeDatabaseError, "List query")
	}
	defer rows.Close()

	var list []*domain.User
	for rows.Next() {
		var u domain.User
		var role string
		var lockedUntil *time.Time
		err := rows.Scan(&u.ID, &u.Login, &u.PasswordHash, &role, &u.IsBlocked, &u.FailedLoginAttempts,
			&lockedUntil, &u.CreatedAt, &u.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		u.Role = domain.Role(role)
		u.LockedUntil = lockedUntil
		list = append(list, &u)
	}
	return list, total, nil
}
