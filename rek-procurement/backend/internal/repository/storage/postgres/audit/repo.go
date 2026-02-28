package audit

import (
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pkg/txmanager"
)

type AuditPostgresRepo struct {
	tx txmanager.TxManager
}

func NewAuditRepo(tx txmanager.TxManager) *AuditPostgresRepo {
	return &AuditPostgresRepo{tx: tx}
}
