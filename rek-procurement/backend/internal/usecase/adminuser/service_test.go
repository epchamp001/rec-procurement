package adminuser

import (
	"context"
	"testing"

	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/domain"
	adminmock "gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/usecase/adminuser/mocks"
	passwordmock "gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pkg/password/mocks"
	txmock "gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pkg/txmanager/mocks"
)

func TestAdminUserService_CreateUser(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name    string
		prepare func(t *testing.T, tx *txmock.TxManagerMock, userRepo *adminmock.UserRepoMock, auditRepo *adminmock.AuditRepoMock, hasher *passwordmock.PasswordHasherMock)
		actorID int64
		login   string
		pass    string
		role    domain.Role
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "success",
			prepare: func(t *testing.T, tx *txmock.TxManagerMock, userRepo *adminmock.UserRepoMock, auditRepo *adminmock.AuditRepoMock, hasher *passwordmock.PasswordHasherMock) {
				tx.WithTxMock.Set(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) })
				hasher.HashMock.Expect("pass").Return("hash", nil)
				userRepo.CreateMock.Set(func(ctx context.Context, u *domain.User) error {
					u.ID = 1
					return nil
				})
				auditRepo.WriteMock.Set(func(ctx context.Context, log *domain.AuditLog) error { return nil })
			},
			actorID: 1, login: "u1", pass: "pass", role: domain.RoleViewer,
			wantErr: assert.NoError,
		},
		{
			name:    "invalid_role",
			prepare: nil,
			actorID: 1, login: "u1", pass: "pass", role: domain.Role("invalid"),
			wantErr: assert.Error,
		},
		{
			name: "hash_error",
			prepare: func(t *testing.T, tx *txmock.TxManagerMock, userRepo *adminmock.UserRepoMock, auditRepo *adminmock.AuditRepoMock, hasher *passwordmock.PasswordHasherMock) {
				hasher.HashMock.Expect("pass").Return("", assert.AnError)
			},
			actorID: 1, login: "u1", pass: "pass", role: domain.RoleAdmin,
			wantErr: assert.Error,
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctrl := minimock.NewController(t)
			tx := txmock.NewTxManagerMock(ctrl)
			userRepo := adminmock.NewUserRepoMock(ctrl)
			auditRepo := adminmock.NewAuditRepoMock(ctrl)
			hasher := passwordmock.NewPasswordHasherMock(ctrl)
			if tt.prepare != nil {
				tt.prepare(t, tx, userRepo, auditRepo, hasher)
			}
			svc := NewAdminUserService(tx, userRepo, auditRepo, hasher)
			u, err := svc.CreateUser(ctx, tt.actorID, tt.login, tt.pass, tt.role)
			tt.wantErr(t, err)
			if err == nil {
				assert.NotNil(t, u)
				assert.Empty(t, u.PasswordHash)
			}
		})
	}
}

func TestAdminUserService_ListUsers(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name    string
		prepare func(t *testing.T, userRepo *adminmock.UserRepoMock)
		filter  domain.UserListFilter
		wantLen int
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "success",
			prepare: func(t *testing.T, userRepo *adminmock.UserRepoMock) {
				userRepo.ListMock.Expect(ctx, domain.UserListFilter{Limit: 10}).Return([]*domain.User{{ID: 1, Login: "a"}}, int64(1), nil)
			},
			filter:  domain.UserListFilter{Limit: 10},
			wantLen: 1,
			wantErr: assert.NoError,
		},
		{
			name: "repo_error",
			prepare: func(t *testing.T, userRepo *adminmock.UserRepoMock) {
				userRepo.ListMock.Expect(ctx, domain.UserListFilter{}).Return(nil, int64(0), assert.AnError)
			},
			filter:  domain.UserListFilter{},
			wantErr: assert.Error,
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctrl := minimock.NewController(t)
			tx := txmock.NewTxManagerMock(ctrl)
			userRepo := adminmock.NewUserRepoMock(ctrl)
			auditRepo := adminmock.NewAuditRepoMock(ctrl)
			if tt.prepare != nil {
				tt.prepare(t, userRepo)
			}
			svc := NewAdminUserService(tx, userRepo, auditRepo, nil)
			list, total, err := svc.ListUsers(ctx, tt.filter)
			tt.wantErr(t, err)
			if err == nil {
				assert.Len(t, list, tt.wantLen)
				assert.GreaterOrEqual(t, total, int64(0))
			}
		})
	}
}

func TestAdminUserService_SetBlocked(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name    string
		prepare func(t *testing.T, tx *txmock.TxManagerMock, userRepo *adminmock.UserRepoMock, auditRepo *adminmock.AuditRepoMock)
		actorID int64
		userID  int64
		blocked bool
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "success_block",
			prepare: func(t *testing.T, tx *txmock.TxManagerMock, userRepo *adminmock.UserRepoMock, auditRepo *adminmock.AuditRepoMock) {
				tx.WithTxMock.Set(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) })
				userRepo.SetBlockedMock.Expect(ctx, int64(1), true).Return(nil)
				userRepo.GetByIDMock.Expect(ctx, int64(1)).Return(&domain.User{ID: 1, Login: "u1"}, nil)
				auditRepo.WriteMock.Set(func(ctx context.Context, log *domain.AuditLog) error { return nil })
			},
			actorID: 1, userID: 1, blocked: true,
			wantErr: assert.NoError,
		},
		{
			name: "success_unblock",
			prepare: func(t *testing.T, tx *txmock.TxManagerMock, userRepo *adminmock.UserRepoMock, auditRepo *adminmock.AuditRepoMock) {
				tx.WithTxMock.Set(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) })
				userRepo.SetBlockedMock.Expect(ctx, int64(1), false).Return(nil)
				userRepo.GetByIDMock.Expect(ctx, int64(1)).Return(&domain.User{ID: 1}, nil)
				auditRepo.WriteMock.Set(func(ctx context.Context, log *domain.AuditLog) error { return nil })
			},
			actorID: 1, userID: 1, blocked: false,
			wantErr: assert.NoError,
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctrl := minimock.NewController(t)
			tx := txmock.NewTxManagerMock(ctrl)
			userRepo := adminmock.NewUserRepoMock(ctrl)
			auditRepo := adminmock.NewAuditRepoMock(ctrl)
			if tt.prepare != nil {
				tt.prepare(t, tx, userRepo, auditRepo)
			}
			svc := NewAdminUserService(tx, userRepo, auditRepo, nil)
			u, err := svc.SetBlocked(ctx, tt.actorID, tt.userID, tt.blocked)
			tt.wantErr(t, err)
			if err == nil {
				if u != nil {
					assert.Empty(t, u.PasswordHash)
				}
			}
		})
	}
}

func TestAdminUserService_DeleteUser(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name    string
		prepare func(t *testing.T, tx *txmock.TxManagerMock, userRepo *adminmock.UserRepoMock, auditRepo *adminmock.AuditRepoMock)
		actorID int64
		userID  int64
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "success",
			prepare: func(t *testing.T, tx *txmock.TxManagerMock, userRepo *adminmock.UserRepoMock, auditRepo *adminmock.AuditRepoMock) {
				tx.WithTxMock.Set(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) })
				userRepo.DeleteMock.Expect(ctx, int64(1)).Return(nil)
				auditRepo.WriteMock.Set(func(ctx context.Context, log *domain.AuditLog) error { return nil })
			},
			actorID: 1, userID: 1,
			wantErr: assert.NoError,
		},
		{
			name: "repo_error",
			prepare: func(t *testing.T, tx *txmock.TxManagerMock, userRepo *adminmock.UserRepoMock, auditRepo *adminmock.AuditRepoMock) {
				tx.WithTxMock.Set(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) })
				userRepo.DeleteMock.Expect(ctx, int64(1)).Return(assert.AnError)
			},
			actorID: 1, userID: 1,
			wantErr: assert.Error,
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctrl := minimock.NewController(t)
			tx := txmock.NewTxManagerMock(ctrl)
			userRepo := adminmock.NewUserRepoMock(ctrl)
			auditRepo := adminmock.NewAuditRepoMock(ctrl)
			if tt.prepare != nil {
				tt.prepare(t, tx, userRepo, auditRepo)
			}
			svc := NewAdminUserService(tx, userRepo, auditRepo, nil)
			err := svc.DeleteUser(ctx, tt.actorID, tt.userID)
			tt.wantErr(t, err)
		})
	}
}
