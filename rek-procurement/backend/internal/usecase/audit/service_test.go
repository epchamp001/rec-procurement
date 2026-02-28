package audit

import (
	"context"
	"testing"

	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/domain"
	auditmock "gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/usecase/audit/mocks"
)

func TestAuditService_List(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name    string
		prepare func(t *testing.T, auditRepo *auditmock.AuditRepoMock)
		filter  domain.AuditListFilter
		wantLen int
		wantTot int64
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "success",
			prepare: func(t *testing.T, auditRepo *auditmock.AuditRepoMock) {
				auditRepo.ListMock.Expect(ctx, domain.AuditListFilter{Limit: 20, Offset: 0}).
					Return([]*domain.AuditLog{{ID: 1, Action: "user.create"}}, int64(1), nil)
			},
			filter:  domain.AuditListFilter{Limit: 20, Offset: 0},
			wantLen: 1, wantTot: 1,
			wantErr: assert.NoError,
		},
		{
			name: "repo_error",
			prepare: func(t *testing.T, auditRepo *auditmock.AuditRepoMock) {
				auditRepo.ListMock.Expect(ctx, domain.AuditListFilter{}).Return(nil, int64(0), assert.AnError)
			},
			filter:  domain.AuditListFilter{},
			wantErr: assert.Error,
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctrl := minimock.NewController(t)
			auditRepo := auditmock.NewAuditRepoMock(ctrl)
			if tt.prepare != nil {
				tt.prepare(t, auditRepo)
			}
			svc := NewAuditService(auditRepo)
			list, total, err := svc.List(ctx, tt.filter)
			tt.wantErr(t, err)
			if err == nil {
				assert.Len(t, list, tt.wantLen)
				assert.Equal(t, tt.wantTot, total)
			}
		})
	}
}
