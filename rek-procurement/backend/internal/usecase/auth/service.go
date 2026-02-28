package auth

import (
	"context"
	"time"

	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/domain"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pkg/jwt"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pkg/password"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pkg/txmanager"
)

type UserRepo interface {
	GetByLogin(ctx context.Context, login string) (*domain.User, error)
	GetByID(ctx context.Context, id int64) (*domain.User, error)
	UpdateLoginAttemptsAndLock(ctx context.Context, id int64, attempts int, lockedUntil *time.Time) error
	ResetLoginAttempts(ctx context.Context, id int64) error
}

type AuditRepo interface {
	Write(ctx context.Context, log *domain.AuditLog) error
}

type AuthService struct {
	tx       txmanager.TxManager
	userRepo UserRepo
	auditRepo AuditRepo
	hasher   password.PasswordHasher
	jwt      jwt.TokenService
	lockout  LockoutConfig
}

type LockoutConfig struct {
	MaxAttempts     int
	LockDurationMin int
}

func NewAuthService(tx txmanager.TxManager, userRepo UserRepo, auditRepo AuditRepo, hasher password.PasswordHasher, jwt jwt.TokenService, lockout LockoutConfig) *AuthService {
	return &AuthService{tx: tx, userRepo: userRepo, auditRepo: auditRepo, hasher: hasher, jwt: jwt, lockout: lockout}
}
