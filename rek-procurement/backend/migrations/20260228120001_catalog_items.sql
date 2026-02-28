-- +goose Up
CREATE TABLE catalog_items (
    id BIGSERIAL PRIMARY KEY,
    type VARCHAR(50) NOT NULL CHECK (type IN ('CATEGORY', 'UNIT', 'CURRENCY')),
    code VARCHAR(100) NOT NULL,
    name VARCHAR(500) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(type, code)
);

CREATE INDEX idx_catalog_items_type ON catalog_items(type);
CREATE INDEX idx_catalog_items_type_code ON catalog_items(type, code);

-- +goose Down
DROP TABLE IF EXISTS catalog_items;
