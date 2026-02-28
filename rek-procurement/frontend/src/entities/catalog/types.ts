export type CatalogType =
  | 'CATALOG_TYPE_UNSPECIFIED'
  | 'CATALOG_TYPE_CATEGORY'
  | 'CATALOG_TYPE_UNIT'
  | 'CATALOG_TYPE_CURRENCY'

export interface CatalogItem {
  id: string
  type: CatalogType
  code: string
  name: string
  isActive?: boolean
}

export interface ListCatalogRequest {
  type: CatalogType
  onlyActive?: boolean
  limit?: number
  offset?: number
}

export interface ListCatalogResponse {
  items: CatalogItem[]
  total?: number
}

export interface AdminCreateCatalogItemRequest {
  code: string
  name: string
}

export interface AdminUpdateCatalogItemRequest {
  code?: string
  name?: string
  isActive?: boolean
}

export interface CatalogItemResponse {
  item?: CatalogItem
}
