package app

import (
	"context"

	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/config"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/pkg/closer"
	"go.uber.org/zap"
)

type WorkersList struct {
	// Воркеры (фоновые задачи) при необходимости
}

func (wl *WorkersList) init(ctx context.Context, cfg config.Config, log *zap.SugaredLogger, c *closer.Closer, repos *RepositoryList, services *ServiceList) {
	// Инициализация воркеров (пока пусто)
}
