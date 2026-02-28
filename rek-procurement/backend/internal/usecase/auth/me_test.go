package auth

import (
	"context"
	"testing"

	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/domain"
	authmock "gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/usecase/auth/mocks"
	txmock "gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pkg/txmanager/mocks"
)

func TestAuthService_Me(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name    string
		prepare func(t *testing.T, userRepo *authmock.UserRepoMock)
		userID  int64
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "success",
			prepare: func(t *testing.T, userRepo *authmock.UserRepoMock) {
				userRepo.GetByIDMock.Expect(ctx, int64(1)).Return(&domain.User{
					ID: 1, Login: "u1", PasswordHash: "hash", Role: domain.RoleAdmin,
				}, nil)
			},
			userID:  1,
			wantErr: assert.NoError,
		},
		{
			name: "not_found",
			prepare: func(t *testing.T, userRepo *authmock.UserRepoMock) {
				userRepo.GetByIDMock.Expect(ctx, int64(999)).Return(nil, assert.AnError)
			},
			userID:  999,
			wantErr: assert.Error,
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctrl := minimock.NewController(t)
			userRepo := authmock.NewUserRepoMock(ctrl)
			auditRepo := authmock.NewAuditRepoMock(ctrl)
			tx := txmock.NewTxManagerMock(ctrl)
			if tt.prepare != nil {
				tt.prepare(t, userRepo)
			}
			svc := NewAuthService(tx, userRepo, auditRepo, nil, nil, LockoutConfig{})
			u, err := svc.Me(ctx, tt.userID)
			tt.wantErr(t, err)
			if err == nil {
				assert.NotNil(t, u)
				assert.Empty(t, u.PasswordHash)
			}
		})
	}
}
