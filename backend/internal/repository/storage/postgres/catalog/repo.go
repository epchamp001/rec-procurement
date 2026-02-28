package catalog

import (
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pkg/txmanager"
)

type CatalogPostgresRepo struct {
	tx txmanager.TxManager
}

func NewCatalogRepo(tx txmanager.TxManager) *CatalogPostgresRepo {
	return &CatalogPostgresRepo{tx: tx}
}
