package audit

import (
	"context"

	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/domain"
)

type AuditRepo interface {
	List(ctx context.Context, f domain.AuditListFilter) ([]*domain.AuditLog, int64, error)
}

type AuditService struct {
	auditRepo AuditRepo
}

func NewAuditService(auditRepo AuditRepo) *AuditService {
	return &AuditService{auditRepo: auditRepo}
}

func (s *AuditService) List(ctx context.Context, f domain.AuditListFilter) ([]*domain.AuditLog, int64, error) {
	return s.auditRepo.List(ctx, f)
}
