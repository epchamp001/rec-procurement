import type { CatalogType } from '@/entities/catalog/types'

export const catalogTypes: CatalogType[] = [
  'CATALOG_TYPE_CATEGORY',
  'CATALOG_TYPE_UNIT',
  'CATALOG_TYPE_CURRENCY',
]

export const CatalogTypeLabels: Record<string, string> = {
  CATALOG_TYPE_CATEGORY: 'Категории',
  CATALOG_TYPE_UNIT: 'Единицы измерения',
  CATALOG_TYPE_CURRENCY: 'Валюты',
}
