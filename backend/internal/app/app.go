package app

import (
	"context"

	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/config"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/pkg/closer"
	"go.uber.org/zap"
)

type App struct {
	Clients      *ClientList
	Repositories *RepositoryList
	Services     *ServiceList
	Middlewares  *MiddlewareList
	Workers      *WorkersList
}

func NewApp(ctx context.Context, cfg config.Config, log *zap.SugaredLogger, c *closer.Closer) (*App, error) {
	app := new(App)

	app.Repositories = new(RepositoryList)
	app.Repositories.init(cfg, log, c)

	app.Clients = new(ClientList)
	if err := app.Clients.init(ctx, cfg, log, c); err != nil {
		return nil, err
	}

	app.Services = new(ServiceList)
	app.Services.init(cfg, app.Repositories, app.Clients, log)

	app.Middlewares = new(MiddlewareList)
	if err := app.Middlewares.init(cfg, app.Services.JWT); err != nil {
		return nil, err
	}

	app.Workers = new(WorkersList)
	app.Workers.init(ctx, cfg, log, c, app.Repositories, app.Services)

	return app, nil
}
