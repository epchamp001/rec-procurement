package domain

import "time"

type CatalogType string

const (
	CatalogTypeCategory CatalogType = "CATEGORY"
	CatalogTypeUnit     CatalogType = "UNIT"
	CatalogTypeCurrency CatalogType = "CURRENCY"
)

func (c CatalogType) Valid() bool {
	switch c {
	case CatalogTypeCategory, CatalogTypeUnit, CatalogTypeCurrency:
		return true
	default:
		return false
	}
}

type CatalogItem struct {
	ID        int64
	Type      CatalogType
	Code      string
	Name      string
	IsActive  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}
