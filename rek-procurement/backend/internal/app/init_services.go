package app

import (
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/config"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pkg/jwt"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pkg/password"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/usecase/adminuser"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/usecase/audit"
	authsvc "gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/usecase/auth"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/usecase/catalog"
	"go.uber.org/zap"
)

type ServiceList struct {
	AuthService      *authsvc.AuthService
	AdminUserService *adminuser.AdminUserService
	CatalogService   *catalog.CatalogService
	AuditService     *audit.AuditService
	JWT              jwt.TokenService
}

func (sl *ServiceList) init(cfg config.Config, rl *RepositoryList, clients *ClientList, log *zap.SugaredLogger) {
	hasher := password.NewBCryptHasher(cfg.Auth.BcryptCost, cfg.Auth.PasswordPepper)
	sl.JWT = jwt.NewTokenService(cfg.Auth.JWT.AccessSecret, cfg.Auth.JWT.AccessExpSec)

	lockout := authsvc.LockoutConfig{
		MaxAttempts:     cfg.Auth.Lockout.MaxAttempts,
		LockDurationMin: cfg.Auth.Lockout.LockDurationMin,
	}
	if lockout.MaxAttempts <= 0 {
		lockout.MaxAttempts = 5
	}
	if lockout.LockDurationMin <= 0 {
		lockout.LockDurationMin = 15
	}

	sl.AuthService = authsvc.NewAuthService(rl.Tx, rl.UsersRepo, rl.AuditRepo, hasher, sl.JWT, lockout)
	sl.AdminUserService = adminuser.NewAdminUserService(rl.Tx, rl.UsersRepo, rl.AuditRepo, hasher)
	sl.CatalogService = catalog.NewCatalogService(rl.Tx, rl.CatalogRepo, rl.AuditRepo)
	sl.AuditService = audit.NewAuditService(rl.AuditRepo)
}
