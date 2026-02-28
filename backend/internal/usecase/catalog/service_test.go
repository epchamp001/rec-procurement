package catalog

import (
	"context"
	"testing"

	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/domain"
	catmock "gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/usecase/catalog/mocks"
	txmock "gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pkg/txmanager/mocks"
)

func TestCatalogService_List(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name      string
		prepare   func(t *testing.T, catalogRepo *catmock.CatalogRepoMock)
		typ       domain.CatalogType
		onlyActive bool
		limit     int32
		offset    int32
		wantLen   int
		wantErr   assert.ErrorAssertionFunc
	}{
		{
			name: "success",
			prepare: func(t *testing.T, catalogRepo *catmock.CatalogRepoMock) {
				catalogRepo.ListByTypeMock.Expect(ctx, domain.CatalogTypeCategory, true, int32(20), int32(0)).
					Return([]*domain.CatalogItem{{ID: 1, Type: domain.CatalogTypeCategory, Code: "c1"}}, nil)
			},
			typ: domain.CatalogTypeCategory, onlyActive: true, limit: 20, offset: 0,
			wantLen: 1, wantErr: assert.NoError,
		},
		{
			name: "invalid_type",
			prepare: nil,
			typ: domain.CatalogType("INVALID"), onlyActive: true, limit: 10, offset: 0,
			wantErr: assert.Error,
		},
		{
			name: "default_limit",
			prepare: func(t *testing.T, catalogRepo *catmock.CatalogRepoMock) {
				catalogRepo.ListByTypeMock.Expect(ctx, domain.CatalogTypeUnit, false, int32(20), int32(0)).
					Return([]*domain.CatalogItem{}, nil)
			},
			typ: domain.CatalogTypeUnit, onlyActive: false, limit: 0, offset: 0,
			wantLen: 0, wantErr: assert.NoError,
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctrl := minimock.NewController(t)
			tx := txmock.NewTxManagerMock(ctrl)
			catalogRepo := catmock.NewCatalogRepoMock(ctrl)
			auditRepo := catmock.NewAuditRepoMock(ctrl)
			if tt.prepare != nil {
				tt.prepare(t, catalogRepo)
			}
			svc := NewCatalogService(tx, catalogRepo, auditRepo)
			list, err := svc.List(ctx, tt.typ, tt.onlyActive, tt.limit, tt.offset)
			tt.wantErr(t, err)
			if err == nil {
				assert.Len(t, list, tt.wantLen)
			}
		})
	}
}

func TestCatalogService_GetByID(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name       string
		prepare    func(t *testing.T, catalogRepo *catmock.CatalogRepoMock)
		id         int64
		typ        domain.CatalogType
		wantNil    bool
		wantErr    assert.ErrorAssertionFunc
	}{
		{
			name: "success",
			prepare: func(t *testing.T, catalogRepo *catmock.CatalogRepoMock) {
				catalogRepo.GetByIDMock.Expect(ctx, int64(1), domain.CatalogTypeCategory).
					Return(&domain.CatalogItem{ID: 1, Type: domain.CatalogTypeCategory, Code: "c1"}, nil)
			},
			id: 1, typ: domain.CatalogTypeCategory,
			wantNil: false, wantErr: assert.NoError,
		},
		{
			name: "not_found",
			prepare: func(t *testing.T, catalogRepo *catmock.CatalogRepoMock) {
				catalogRepo.GetByIDMock.Expect(ctx, int64(999), domain.CatalogTypeCategory).Return(nil, assert.AnError)
			},
			id: 999, typ: domain.CatalogTypeCategory,
			wantNil: true, wantErr: assert.Error,
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctrl := minimock.NewController(t)
			tx := txmock.NewTxManagerMock(ctrl)
			catalogRepo := catmock.NewCatalogRepoMock(ctrl)
			auditRepo := catmock.NewAuditRepoMock(ctrl)
			if tt.prepare != nil {
				tt.prepare(t, catalogRepo)
			}
			svc := NewCatalogService(tx, catalogRepo, auditRepo)
			item, err := svc.GetByID(ctx, tt.id, tt.typ)
			tt.wantErr(t, err)
			if err == nil {
				assert.Equal(t, tt.wantNil, item == nil)
			}
		})
	}
}

func TestCatalogService_AdminCreate(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name    string
		prepare func(t *testing.T, tx *txmock.TxManagerMock, catalogRepo *catmock.CatalogRepoMock, auditRepo *catmock.AuditRepoMock)
		actorID int64
		item    *domain.CatalogItem
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "success",
			prepare: func(t *testing.T, tx *txmock.TxManagerMock, catalogRepo *catmock.CatalogRepoMock, auditRepo *catmock.AuditRepoMock) {
				tx.WithTxMock.Set(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) })
				catalogRepo.CreateMock.Set(func(ctx context.Context, item *domain.CatalogItem) error {
					item.ID = 1
					return nil
				})
				auditRepo.WriteMock.Set(func(ctx context.Context, log *domain.AuditLog) error { return nil })
			},
			actorID: 1,
			item:    &domain.CatalogItem{Type: domain.CatalogTypeCategory, Code: "c1", Name: "Cat1"},
			wantErr: assert.NoError,
		},
		{
			name:    "invalid_type",
			prepare: nil,
			actorID: 1,
			item:    &domain.CatalogItem{Type: domain.CatalogType("INVALID"), Code: "c1", Name: "Cat1"},
			wantErr: assert.Error,
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctrl := minimock.NewController(t)
			tx := txmock.NewTxManagerMock(ctrl)
			catalogRepo := catmock.NewCatalogRepoMock(ctrl)
			auditRepo := catmock.NewAuditRepoMock(ctrl)
			if tt.prepare != nil {
				tt.prepare(t, tx, catalogRepo, auditRepo)
			}
			svc := NewCatalogService(tx, catalogRepo, auditRepo)
			got, err := svc.AdminCreate(ctx, tt.actorID, tt.item)
			tt.wantErr(t, err)
			if err == nil {
				assert.NotNil(t, got)
			}
		})
	}
}

func TestCatalogService_AdminUpdate(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name    string
		prepare func(t *testing.T, tx *txmock.TxManagerMock, catalogRepo *catmock.CatalogRepoMock, auditRepo *catmock.AuditRepoMock)
		actorID int64
		item    *domain.CatalogItem
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "success",
			prepare: func(t *testing.T, tx *txmock.TxManagerMock, catalogRepo *catmock.CatalogRepoMock, auditRepo *catmock.AuditRepoMock) {
				tx.WithTxMock.Set(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) })
				catalogRepo.UpdateMock.Expect(ctx, &domain.CatalogItem{ID: 1, Type: domain.CatalogTypeCategory, Code: "c1", Name: "New"}).Return(nil)
				auditRepo.WriteMock.Set(func(ctx context.Context, log *domain.AuditLog) error { return nil })
			},
			actorID: 1,
			item:    &domain.CatalogItem{ID: 1, Type: domain.CatalogTypeCategory, Code: "c1", Name: "New"},
			wantErr: assert.NoError,
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctrl := minimock.NewController(t)
			tx := txmock.NewTxManagerMock(ctrl)
			catalogRepo := catmock.NewCatalogRepoMock(ctrl)
			auditRepo := catmock.NewAuditRepoMock(ctrl)
			if tt.prepare != nil {
				tt.prepare(t, tx, catalogRepo, auditRepo)
			}
			svc := NewCatalogService(tx, catalogRepo, auditRepo)
			got, err := svc.AdminUpdate(ctx, tt.actorID, tt.item)
			tt.wantErr(t, err)
			if err == nil {
				assert.NotNil(t, got)
			}
		})
	}
}

func TestCatalogService_AdminDelete(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name    string
		prepare func(t *testing.T, tx *txmock.TxManagerMock, catalogRepo *catmock.CatalogRepoMock, auditRepo *catmock.AuditRepoMock)
		actorID int64
		typ     domain.CatalogType
		id      int64
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "success",
			prepare: func(t *testing.T, tx *txmock.TxManagerMock, catalogRepo *catmock.CatalogRepoMock, auditRepo *catmock.AuditRepoMock) {
				tx.WithTxMock.Set(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) })
				catalogRepo.DeleteMock.Expect(ctx, int64(1), domain.CatalogTypeCategory).Return(nil)
				auditRepo.WriteMock.Set(func(ctx context.Context, log *domain.AuditLog) error { return nil })
			},
			actorID: 1, typ: domain.CatalogTypeCategory, id: 1,
			wantErr: assert.NoError,
		},
		{
			name: "repo_error",
			prepare: func(t *testing.T, tx *txmock.TxManagerMock, catalogRepo *catmock.CatalogRepoMock, auditRepo *catmock.AuditRepoMock) {
				tx.WithTxMock.Set(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) })
				catalogRepo.DeleteMock.Expect(ctx, int64(1), domain.CatalogTypeCategory).Return(assert.AnError)
			},
			actorID: 1, typ: domain.CatalogTypeCategory, id: 1,
			wantErr: assert.Error,
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctrl := minimock.NewController(t)
			tx := txmock.NewTxManagerMock(ctrl)
			catalogRepo := catmock.NewCatalogRepoMock(ctrl)
			auditRepo := catmock.NewAuditRepoMock(ctrl)
			if tt.prepare != nil {
				tt.prepare(t, tx, catalogRepo, auditRepo)
			}
			svc := NewCatalogService(tx, catalogRepo, auditRepo)
			err := svc.AdminDelete(ctx, tt.actorID, tt.typ, tt.id)
			tt.wantErr(t, err)
		})
	}
}
