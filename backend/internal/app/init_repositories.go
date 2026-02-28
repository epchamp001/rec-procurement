package app

import (
	"context"

	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/config"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pkg/txmanager"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/repository/storage/postgres/audit"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/repository/storage/postgres/catalog"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/repository/storage/postgres/users"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/pkg/closer"
	"go.uber.org/zap"
)

type RepositoryList struct {
	Tx          txmanager.TxManager
	UsersRepo   *users.UsersPostgresRepo
	CatalogRepo *catalog.CatalogPostgresRepo
	AuditRepo   *audit.AuditPostgresRepo
}

func (rl *RepositoryList) init(cfg config.Config, log *zap.SugaredLogger, c *closer.Closer) {
	pool, err := cfg.Storage.ConnectMaster(log)
	if err != nil {
		log.Fatalw("connect postgres", "error", err)
	}
	c.Add(func(ctx context.Context) error {
		log.Infow("Closing PostgreSQL pool")
		pool.Close()
		return nil
	})
	rl.Tx = txmanager.NewTransactor(pool)
	rl.UsersRepo = users.NewUsersRepo(rl.Tx)
	rl.CatalogRepo = catalog.NewCatalogRepo(rl.Tx)
	rl.AuditRepo = audit.NewAuditRepo(rl.Tx)
}
