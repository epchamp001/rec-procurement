package auth

import (
	"context"
	"testing"
	"time"

	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/domain"
	authmock "gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/usecase/auth/mocks"
	jwtmock "gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pkg/jwt/mocks"
	passwordmock "gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pkg/password/mocks"
	txmock "gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pkg/txmanager/mocks"
)

func TestAuthService_Login(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	lockedUntil := time.Now().Add(10 * time.Minute)

	tests := []struct {
		name    string
		prepare func(t *testing.T, tx *txmock.TxManagerMock, userRepo *authmock.UserRepoMock, auditRepo *authmock.AuditRepoMock, hasher *passwordmock.PasswordHasherMock, jwt *jwtmock.TokenServiceMock)
		login   string
		pass    string
		wantTok bool
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "success",
			prepare: func(t *testing.T, tx *txmock.TxManagerMock, userRepo *authmock.UserRepoMock, auditRepo *authmock.AuditRepoMock, hasher *passwordmock.PasswordHasherMock, jwt *jwtmock.TokenServiceMock) {
				tx.WithTxMock.Set(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) })
				userRepo.GetByLoginMock.Expect(ctx, "u1").Return(&domain.User{ID: 1, Login: "u1", PasswordHash: "hash", Role: domain.RoleViewer, IsBlocked: false, FailedLoginAttempts: 0, LockedUntil: nil}, nil)
				hasher.CheckMock.Expect("hash", "pass").Return(true, nil)
				userRepo.ResetLoginAttemptsMock.Expect(ctx, int64(1)).Return(nil)
				auditRepo.WriteMock.Set(func(ctx context.Context, log *domain.AuditLog) error { return nil })
				jwt.GenerateMock.Expect(int64(1), "viewer").Return("token1", int64(900), nil)
			},
			login:   "u1",
			pass:    "pass",
			wantTok: true,
			wantErr: assert.NoError,
		},
		{
			name: "wrong password increments attempts",
			prepare: func(t *testing.T, tx *txmock.TxManagerMock, userRepo *authmock.UserRepoMock, auditRepo *authmock.AuditRepoMock, hasher *passwordmock.PasswordHasherMock, jwt *jwtmock.TokenServiceMock) {
				tx.WithTxMock.Set(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) })
				userRepo.GetByLoginMock.Expect(ctx, "u1").Return(&domain.User{ID: 1, Login: "u1", PasswordHash: "hash", Role: domain.RoleViewer, FailedLoginAttempts: 0}, nil)
				hasher.CheckMock.Expect("hash", "wrong").Return(false, nil)
				userRepo.UpdateLoginAttemptsAndLockMock.Expect(ctx, int64(1), 1, (*time.Time)(nil)).Return(nil)
				auditRepo.WriteMock.Set(func(ctx context.Context, log *domain.AuditLog) error { return nil })
			},
			login:   "u1",
			pass:    "wrong",
			wantTok: false,
			wantErr: assert.Error,
		},
		{
			name: "blocked user",
			prepare: func(t *testing.T, tx *txmock.TxManagerMock, userRepo *authmock.UserRepoMock, auditRepo *authmock.AuditRepoMock, hasher *passwordmock.PasswordHasherMock, jwt *jwtmock.TokenServiceMock) {
				tx.WithTxMock.Set(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) })
				userRepo.GetByLoginMock.Expect(ctx, "u1").Return(&domain.User{ID: 1, Login: "u1", IsBlocked: true}, nil)
				auditRepo.WriteMock.Set(func(ctx context.Context, log *domain.AuditLog) error { return nil })
			},
			login:   "u1",
			pass:    "pass",
			wantTok: false,
			wantErr: assert.Error,
		},
		{
			name: "login while locked",
			prepare: func(t *testing.T, tx *txmock.TxManagerMock, userRepo *authmock.UserRepoMock, auditRepo *authmock.AuditRepoMock, hasher *passwordmock.PasswordHasherMock, jwt *jwtmock.TokenServiceMock) {
				tx.WithTxMock.Set(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) })
				userRepo.GetByLoginMock.Expect(ctx, "u1").Return(&domain.User{ID: 1, Login: "u1", LockedUntil: &lockedUntil}, nil)
				auditRepo.WriteMock.Set(func(ctx context.Context, log *domain.AuditLog) error { return nil })
			},
			login:   "u1",
			pass:    "pass",
			wantTok: false,
			wantErr: assert.Error,
		},
		{
			name: "lock after 5 wrong",
			prepare: func(t *testing.T, tx *txmock.TxManagerMock, userRepo *authmock.UserRepoMock, auditRepo *authmock.AuditRepoMock, hasher *passwordmock.PasswordHasherMock, jwt *jwtmock.TokenServiceMock) {
				tx.WithTxMock.Set(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) })
				userRepo.GetByLoginMock.Expect(ctx, "u1").Return(&domain.User{ID: 1, Login: "u1", PasswordHash: "hash", FailedLoginAttempts: 4}, nil)
				hasher.CheckMock.Expect("hash", "wrong").Return(false, nil)
				userRepo.UpdateLoginAttemptsAndLockMock.Set(func(ctx context.Context, id int64, attempts int, until *time.Time) error {
					assert.Equal(t, int64(1), id)
					assert.Equal(t, 5, attempts)
					assert.NotNil(t, until, "locked_until must be set on 5th attempt")
					return nil
				})
				auditRepo.WriteMock.Set(func(ctx context.Context, log *domain.AuditLog) error { return nil })
			},
			login:   "u1",
			pass:    "wrong",
			wantTok: false,
			wantErr: assert.Error,
		},
		{
			name: "repo error",
			prepare: func(t *testing.T, tx *txmock.TxManagerMock, userRepo *authmock.UserRepoMock, auditRepo *authmock.AuditRepoMock, hasher *passwordmock.PasswordHasherMock, jwt *jwtmock.TokenServiceMock) {
				tx.WithTxMock.Set(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) })
				userRepo.GetByLoginMock.Expect(ctx, "u1").Return(nil, assert.AnError)
			},
			login:   "u1",
			pass:    "pass",
			wantTok: false,
			wantErr: assert.Error,
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctrl := minimock.NewController(t)
			tx := txmock.NewTxManagerMock(ctrl)
			userRepo := authmock.NewUserRepoMock(ctrl)
			auditRepo := authmock.NewAuditRepoMock(ctrl)
			hasher := passwordmock.NewPasswordHasherMock(ctrl)
			jwtSvc := jwtmock.NewTokenServiceMock(ctrl)
			if tt.prepare != nil {
				tt.prepare(t, tx, userRepo, auditRepo, hasher, jwtSvc)
			}
			svc := NewAuthService(tx, userRepo, auditRepo, hasher, jwtSvc, LockoutConfig{MaxAttempts: 5, LockDurationMin: 15})
			token, exp, err := svc.Login(ctx, tt.login, tt.pass)
			tt.wantErr(t, err)
			if tt.wantTok {
				assert.NotEmpty(t, token)
				assert.Greater(t, exp, int64(0))
			}
		})
	}
}
