package catalog

import (
	"context"
	"errors"
	"time"

	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/domain"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/pkg/errs"

	"github.com/jackc/pgx/v5"
)

const createSQL = `
INSERT INTO catalog_items (type, code, name, is_active, created_at, updated_at)
VALUES ($1, $2, $3, TRUE, $4, $4)
RETURNING id, type, code, name, is_active, created_at, updated_at`

func (r *CatalogPostgresRepo) Create(ctx context.Context, item *domain.CatalogItem) error {
	now := time.Now()
	exec := r.tx.GetExecutor(ctx)
	var typ string
	err := exec.QueryRow(ctx, createSQL,
		string(item.Type), item.Code, item.Name, now,
	).Scan(&item.ID, &typ, &item.Code, &item.Name, &item.IsActive, &item.CreatedAt, &item.UpdatedAt)
	item.Type = domain.CatalogType(typ)
	if err != nil {
		return errs.Wrap(err, errs.CodeDatabaseError, "Create catalog item")
	}
	return nil
}

const updateSQL = `
UPDATE catalog_items SET code = COALESCE($1, code), name = COALESCE($2, name), is_active = COALESCE($3, is_active), updated_at = $4
WHERE id = $5 AND type = $6`

func (r *CatalogPostgresRepo) Update(ctx context.Context, item *domain.CatalogItem) error {
	now := time.Now()
	exec := r.tx.GetExecutor(ctx)
	cmd, err := exec.Exec(ctx, updateSQL, item.Code, item.Name, item.IsActive, now, item.ID, string(item.Type))
	if err != nil {
		return errs.Wrap(err, errs.CodeDatabaseError, "Update catalog item")
	}
	if cmd.RowsAffected() == 0 {
		return errs.New(errs.CodeRecordNotFound, "catalog item not found")
	}
	item.UpdatedAt = now
	return nil
}

const deleteSQL = `DELETE FROM catalog_items WHERE id = $1 AND type = $2`

func (r *CatalogPostgresRepo) Delete(ctx context.Context, id int64, typ domain.CatalogType) error {
	exec := r.tx.GetExecutor(ctx)
	cmd, err := exec.Exec(ctx, deleteSQL, id, string(typ))
	if err != nil {
		return errs.Wrap(err, errs.CodeDatabaseError, "Delete catalog item")
	}
	if cmd.RowsAffected() == 0 {
		return errs.New(errs.CodeRecordNotFound, "catalog item not found")
	}
	return nil
}

const listSQL = `
SELECT id, type, code, name, is_active, created_at, updated_at
FROM catalog_items WHERE type = $1 AND ($2 = FALSE OR is_active = TRUE)
ORDER BY code LIMIT $3 OFFSET $4`

func (r *CatalogPostgresRepo) ListByType(ctx context.Context, typ domain.CatalogType, onlyActive bool, limit, offset int32) ([]*domain.CatalogItem, error) {
	exec := r.tx.GetExecutor(ctx)
	rows, err := exec.Query(ctx, listSQL, string(typ), !onlyActive, limit, offset)
	if err != nil {
		return nil, errs.Wrap(err, errs.CodeDatabaseError, "List catalog")
	}
	defer rows.Close()
	var list []*domain.CatalogItem
	for rows.Next() {
		var c domain.CatalogItem
		var typ string
		err := rows.Scan(&c.ID, &typ, &c.Code, &c.Name, &c.IsActive, &c.CreatedAt, &c.UpdatedAt)
		if err != nil {
			return nil, err
		}
		c.Type = domain.CatalogType(typ)
		list = append(list, &c)
	}
	return list, nil
}

const getByIDSQL = `SELECT id, type, code, name, is_active, created_at, updated_at FROM catalog_items WHERE id = $1 AND type = $2`

func (r *CatalogPostgresRepo) GetByID(ctx context.Context, id int64, typ domain.CatalogType) (*domain.CatalogItem, error) {
	exec := r.tx.GetExecutor(ctx)
	var c domain.CatalogItem
	var typeStr string
	err := exec.QueryRow(ctx, getByIDSQL, id, string(typ)).Scan(
		&c.ID, &typeStr, &c.Code, &c.Name, &c.IsActive, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.New(errs.CodeRecordNotFound, "catalog item not found")
		}
		return nil, errs.Wrap(err, errs.CodeDatabaseError, "GetByID catalog")
	}
	c.Type = domain.CatalogType(typeStr)
	return &c, nil
}
