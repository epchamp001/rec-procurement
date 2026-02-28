package auth

import (
	"context"
	"encoding/json"
	"time"

	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/domain"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/pkg/errs"
)

func (s *AuthService) Login(ctx context.Context, login, password string) (accessToken string, expiresInSec int64, err error) {
	err = s.tx.WithTx(ctx, func(txCtx context.Context) error {
		u, getErr := s.userRepo.GetByLogin(txCtx, login)
		if getErr != nil {
			if errs.IsCode(getErr, errs.CodeRecordNotFound) {
				return errs.New(errs.CodeInvalidCredentials, "invalid login or password")
			}
			return getErr
		}

		if u.IsBlocked {
			s.auditAuth(txCtx, u.ID, "auth.login.blocked", nil)
			return errs.New(errs.CodeAccountDisabled, "account is blocked")
		}
		if u.LockedUntil != nil && u.LockedUntil.After(time.Now()) {
			s.auditAuth(txCtx, u.ID, "auth.login.locked", nil)
			return errs.New(errs.CodeResourceLocked, "account temporarily locked")
		}

		ok, checkErr := s.hasher.Check(u.PasswordHash, password)
		if checkErr != nil {
			return errs.Wrap(checkErr, errs.CodeInternalError, "password check")
		}
		if !ok {
			attempts := u.FailedLoginAttempts + 1
			var lockedUntil *time.Time
			if attempts >= s.lockout.MaxAttempts {
				lockUntil := time.Now().Add(time.Duration(s.lockout.LockDurationMin) * time.Minute)
				lockedUntil = &lockUntil
				s.auditAuth(txCtx, u.ID, "auth.locked", map[string]interface{}{"attempts": attempts})
			}
			s.auditAuth(txCtx, u.ID, "auth.login.failed", map[string]interface{}{"attempts": attempts})
			upErr := s.userRepo.UpdateLoginAttemptsAndLock(txCtx, u.ID, attempts, lockedUntil)
			if upErr != nil {
				return upErr
			}
			return errs.New(errs.CodeInvalidCredentials, "invalid login or password")
		}

		if err := s.userRepo.ResetLoginAttempts(txCtx, u.ID); err != nil {
			return err
		}
		s.auditAuth(txCtx, u.ID, "auth.login.success", nil)

		token, exp, genErr := s.jwt.Generate(u.ID, string(u.Role))
		if genErr != nil {
			return genErr
		}
		accessToken = token
		expiresInSec = exp
		return nil
	})
	if err != nil {
		return "", 0, err
	}
	return accessToken, expiresInSec, nil
}

func (s *AuthService) auditAuth(ctx context.Context, actorID int64, action string, meta map[string]interface{}) {
	var metaJSON json.RawMessage
	if meta != nil {
		metaJSON, _ = json.Marshal(meta)
	}
	_ = s.auditRepo.Write(ctx, &domain.AuditLog{
		ActorUserID: &actorID,
		Action:      action,
		EntityType:  "auth",
		EntityID:    "",
		Meta:        metaJSON,
	})
}
