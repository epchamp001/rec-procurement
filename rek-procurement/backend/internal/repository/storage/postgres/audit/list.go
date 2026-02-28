package audit

import (
	"context"
	"fmt"

	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/domain"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/pkg/errs"
)

func (r *AuditPostgresRepo) List(ctx context.Context, f domain.AuditListFilter) ([]*domain.AuditLog, int64, error) {
	exec := r.tx.GetExecutor(ctx)
	base := `FROM audit_logs WHERE 1=1`
	args := []interface{}{}
	n := 1
	if f.ActorUserID != nil {
		base += ` AND actor_user_id = $` + fmt.Sprint(n)
		args = append(args, *f.ActorUserID)
		n++
	}
	if f.Action != "" {
		base += ` AND action = $` + fmt.Sprint(n)
		args = append(args, f.Action)
		n++
	}
	if f.EntityType != "" {
		base += ` AND entity_type = $` + fmt.Sprint(n)
		args = append(args, f.EntityType)
		n++
	}
	if f.DateFrom != "" {
		base += ` AND created_at >= $` + fmt.Sprint(n)
		args = append(args, f.DateFrom)
		n++
	}
	if f.DateTo != "" {
		base += ` AND created_at <= $` + fmt.Sprint(n)
		args = append(args, f.DateTo)
		n++
	}

	var total int64
	err := exec.QueryRow(ctx, `SELECT COUNT(*) `+base, args...).Scan(&total)
	if err != nil {
		return nil, 0, errs.Wrap(err, errs.CodeDatabaseError, "Audit list count")
	}

	limit, offset := f.Limit, f.Offset
	if limit <= 0 {
		limit = 50
	}
	args = append(args, limit, offset)
	sel := `SELECT id, actor_user_id, action, entity_type, entity_id, meta, created_at ` +
		base + ` ORDER BY created_at DESC LIMIT $` + fmt.Sprint(n) + ` OFFSET $` + fmt.Sprint(n+1)
	rows, err := exec.Query(ctx, sel, args...)
	if err != nil {
		return nil, 0, errs.Wrap(err, errs.CodeDatabaseError, "Audit list")
	}
	defer rows.Close()

	var list []*domain.AuditLog
	for rows.Next() {
		var a domain.AuditLog
		err := rows.Scan(&a.ID, &a.ActorUserID, &a.Action, &a.EntityType, &a.EntityID, &a.Meta, &a.CreatedAt)
		if err != nil {
			return nil, 0, err
		}
		list = append(list, &a)
	}
	return list, total, nil
}
