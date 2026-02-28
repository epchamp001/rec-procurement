package app

import (
	"context"

	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/config"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/pkg/closer"
	"go.uber.org/zap"
)

type ClientList struct {
	// Внешние клиенты (Kafka, и т.д.) при необходимости
}

func (cl *ClientList) init(ctx context.Context, cfg config.Config, log *zap.SugaredLogger, c *closer.Closer) error {
	// Инициализация внешних клиентов (пока пусто)
	return nil
}
