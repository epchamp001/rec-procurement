package audit

import (
	"context"

	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/domain"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/pkg/errs"
)

const writeSQL = `
INSERT INTO audit_logs (actor_user_id, action, entity_type, entity_id, meta, created_at)
VALUES ($1, $2, $3, $4, $5, NOW())
RETURNING id, created_at`

func (r *AuditPostgresRepo) Write(ctx context.Context, log *domain.AuditLog) error {
	exec := r.tx.GetExecutor(ctx)
	err := exec.QueryRow(ctx, writeSQL,
		log.ActorUserID, log.Action, log.EntityType, log.EntityID, log.Meta,
	).Scan(&log.ID, &log.CreatedAt)
	if err != nil {
		return errs.Wrap(err, errs.CodeDatabaseError, "Write audit")
	}
	return nil
}
