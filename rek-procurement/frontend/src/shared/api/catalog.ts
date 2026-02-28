import { apiFetch } from '@/shared/api/client'
import type {
  CatalogType,
  ListCatalogResponse,
  AdminCreateCatalogItemRequest,
  AdminUpdateCatalogItemRequest,
  CatalogItemResponse,
} from '@/entities/catalog/types'

function qs(params: Record<string, string | number | boolean | undefined>): string {
  const search = new URLSearchParams()
  Object.entries(params).forEach(([k, v]) => {
    if (v !== undefined && v !== '') search.set(k, String(v))
  })
  const s = search.toString()
  return s ? `?${s}` : ''
}

export const catalogApi = {
  list(type: CatalogType, params?: { onlyActive?: boolean; limit?: number; offset?: number }): Promise<ListCatalogResponse> {
    const query = { ...params }
    return apiFetch<ListCatalogResponse>(`/api/v1/catalog/${type}${qs(query)}`)
  },

  adminCreate(type: CatalogType, body: AdminCreateCatalogItemRequest): Promise<CatalogItemResponse> {
    return apiFetch<CatalogItemResponse>(`/api/v1/admin/catalog/${type}`, {
      method: 'POST',
      body: JSON.stringify(body),
    })
  },

  adminUpdate(type: CatalogType, id: string, body: AdminUpdateCatalogItemRequest): Promise<CatalogItemResponse> {
    return apiFetch<CatalogItemResponse>(`/api/v1/admin/catalog/${type}/${id}`, {
      method: 'PATCH',
      body: JSON.stringify(body),
    })
  },

  adminDelete(type: CatalogType, id: string): Promise<void> {
    return apiFetch<void>(`/api/v1/admin/catalog/${type}/${id}`, { method: 'DELETE' })
  },
}
