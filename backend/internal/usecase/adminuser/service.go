package adminuser

import (
	"context"
	"encoding/json"
	"fmt"

	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/domain"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pkg/password"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pkg/txmanager"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/pkg/errs"
)

type UserRepo interface {
	Create(ctx context.Context, u *domain.User) error
	GetByID(ctx context.Context, id int64) (*domain.User, error)
	List(ctx context.Context, f domain.UserListFilter) ([]*domain.User, int64, error)
	SetBlocked(ctx context.Context, id int64, blocked bool) error
	Delete(ctx context.Context, id int64) error
}

type AuditRepo interface {
	Write(ctx context.Context, log *domain.AuditLog) error
}

type AdminUserService struct {
	tx       txmanager.TxManager
	userRepo UserRepo
	auditRepo AuditRepo
	hasher   password.PasswordHasher
}

func NewAdminUserService(tx txmanager.TxManager, userRepo UserRepo, auditRepo AuditRepo, hasher password.PasswordHasher) *AdminUserService {
	return &AdminUserService{tx: tx, userRepo: userRepo, auditRepo: auditRepo, hasher: hasher}
}

func (s *AdminUserService) CreateUser(ctx context.Context, actorID int64, login, pass string, role domain.Role) (*domain.User, error) {
	if !role.Valid() {
		return nil, errs.New(errs.CodeValidationError, "invalid role")
	}
	hash, err := s.hasher.Hash(pass)
	if err != nil {
		return nil, errs.Wrap(err, errs.CodeValidationError, "hash password")
	}
	u := &domain.User{Login: login, PasswordHash: hash, Role: role}
	err = s.tx.WithTx(ctx, func(txCtx context.Context) error {
		if err := s.userRepo.Create(txCtx, u); err != nil {
			return err
		}
		s.audit(txCtx, actorID, "user.create", "user", fmt.Sprintf("%d", u.ID), map[string]interface{}{"login": login, "role": string(role)})
		return nil
	})
	if err != nil {
		return nil, err
	}
	u.PasswordHash = ""
	return u, nil
}

func (s *AdminUserService) ListUsers(ctx context.Context, f domain.UserListFilter) ([]*domain.User, int64, error) {
	return s.userRepo.List(ctx, f)
}

func (s *AdminUserService) SetBlocked(ctx context.Context, actorID int64, userID int64, blocked bool) (*domain.User, error) {
	err := s.tx.WithTx(ctx, func(txCtx context.Context) error {
		if err := s.userRepo.SetBlocked(txCtx, userID, blocked); err != nil {
			return err
		}
		action := "user.unblock"
		if blocked {
			action = "user.block"
		}
		s.audit(txCtx, actorID, action, "user", fmt.Sprintf("%d", userID), nil)
		return nil
	})
	if err != nil {
		return nil, err
	}
	u, _ := s.userRepo.GetByID(ctx, userID)
	if u != nil {
		u.PasswordHash = ""
	}
	return u, nil
}

func (s *AdminUserService) DeleteUser(ctx context.Context, actorID int64, userID int64) error {
	return s.tx.WithTx(ctx, func(txCtx context.Context) error {
		if err := s.userRepo.Delete(txCtx, userID); err != nil {
			return err
		}
		s.audit(txCtx, actorID, "user.delete", "user", fmt.Sprintf("%d", userID), nil)
		return nil
	})
}

func (s *AdminUserService) audit(ctx context.Context, actorID int64, action, entityType, entityID string, meta map[string]interface{}) {
	var metaJSON json.RawMessage
	if meta != nil {
		metaJSON, _ = json.Marshal(meta)
	}
	_ = s.auditRepo.Write(ctx, &domain.AuditLog{
		ActorUserID: &actorID,
		Action:      action,
		EntityType:  entityType,
		EntityID:    entityID,
		Meta:        metaJSON,
	})
}
