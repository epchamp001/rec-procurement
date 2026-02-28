package catalog

import (
	"context"
	"encoding/json"
	"fmt"

	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/domain"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pkg/txmanager"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/pkg/errs"
)

type CatalogRepo interface {
	Create(ctx context.Context, item *domain.CatalogItem) error
	Update(ctx context.Context, item *domain.CatalogItem) error
	Delete(ctx context.Context, id int64, typ domain.CatalogType) error
	ListByType(ctx context.Context, typ domain.CatalogType, onlyActive bool, limit, offset int32) ([]*domain.CatalogItem, error)
	GetByID(ctx context.Context, id int64, typ domain.CatalogType) (*domain.CatalogItem, error)
}

type AuditRepo interface {
	Write(ctx context.Context, log *domain.AuditLog) error
}

type CatalogService struct {
	tx        txmanager.TxManager
	catalogRepo CatalogRepo
	auditRepo   AuditRepo
}

func NewCatalogService(tx txmanager.TxManager, catalogRepo CatalogRepo, auditRepo AuditRepo) *CatalogService {
	return &CatalogService{tx: tx, catalogRepo: catalogRepo, auditRepo: auditRepo}
}

func (s *CatalogService) GetByID(ctx context.Context, id int64, typ domain.CatalogType) (*domain.CatalogItem, error) {
	return s.catalogRepo.GetByID(ctx, id, typ)
}

func (s *CatalogService) List(ctx context.Context, typ domain.CatalogType, onlyActive bool, limit, offset int32) ([]*domain.CatalogItem, error) {
	if !typ.Valid() {
		return nil, errs.New(errs.CodeValidationError, "invalid catalog type")
	}
	if limit <= 0 {
		limit = 20
	}
	return s.catalogRepo.ListByType(ctx, typ, onlyActive, limit, offset)
}

func (s *CatalogService) AdminCreate(ctx context.Context, actorID int64, item *domain.CatalogItem) (*domain.CatalogItem, error) {
	if !item.Type.Valid() {
		return nil, errs.New(errs.CodeValidationError, "invalid catalog type")
	}
	err := s.tx.WithTx(ctx, func(txCtx context.Context) error {
		if err := s.catalogRepo.Create(txCtx, item); err != nil {
			return err
		}
		s.audit(txCtx, actorID, "catalog.create", item.Type, item.ID, map[string]interface{}{"code": item.Code, "name": item.Name})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return item, nil
}

func (s *CatalogService) AdminUpdate(ctx context.Context, actorID int64, item *domain.CatalogItem) (*domain.CatalogItem, error) {
	err := s.tx.WithTx(ctx, func(txCtx context.Context) error {
		if err := s.catalogRepo.Update(txCtx, item); err != nil {
			return err
		}
		s.audit(txCtx, actorID, "catalog.update", item.Type, item.ID, nil)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return item, nil
}

func (s *CatalogService) AdminDelete(ctx context.Context, actorID int64, typ domain.CatalogType, id int64) error {
	return s.tx.WithTx(ctx, func(txCtx context.Context) error {
		if err := s.catalogRepo.Delete(txCtx, id, typ); err != nil {
			return err
		}
		s.audit(txCtx, actorID, "catalog.delete", typ, id, nil)
		return nil
	})
}

func (s *CatalogService) audit(ctx context.Context, actorID int64, action string, typ domain.CatalogType, entityID int64, meta map[string]interface{}) {
	metaJSON, _ := json.Marshal(meta)
	_ = s.auditRepo.Write(ctx, &domain.AuditLog{
		ActorUserID: &actorID,
		Action:      action,
		EntityType:  string(typ),
		EntityID:    fmt.Sprintf("%d", entityID),
		Meta:        metaJSON,
	})
}
