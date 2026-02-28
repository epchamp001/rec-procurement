package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/app"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/config"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/handler/adminuser"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/handler/audit"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/handler/auth"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/handler/catalog"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/handler/procurement"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/pkg/closer"
)

func main() {
	cfgPath, envPath := setupFlag()

	cfg, err := config.LoadConfig(cfgPath, envPath)
	if err != nil {
		log.Fatal("Load config: ", err)
	}

	appLog, err := app.SetupSugarLogger(cfg.Logging)
	if err != nil {
		log.Fatal("Logger init: ", err)
	}
	defer appLog.Sync()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGQUIT)
	defer stop()

	c := closer.NewCloser()

	a, err := app.NewApp(ctx, *cfg, appLog, c)
	if err != nil {
		appLog.Fatalw("Init app failed", "error", err)
	}

	srv := app.NewServer(cfg, appLog, c, app.ServerOpts{
		EnableRef: true,
	}, a)

	if err := srv.Run(ctx,
		auth.NewAuthServer(a.Services.AuthService, appLog),
		adminuser.NewAdminUserServer(a.Services.AdminUserService, appLog),
		catalog.NewCatalogServer(a.Services.CatalogService, appLog),
		audit.NewAuditServer(a.Services.AuditService, appLog),
		procurement.NewProcurementServiceServer(appLog),
	); err != nil {
		appLog.Fatalw("Server stopped with error", "error", err)
	}

	appLog.Info("Application stopped gracefully")
}
