import { apiFetch } from '@/shared/api/client'
import type {
  CreateUserRequest,
  UserResponse,
  ListUsersRequest,
  ListUsersResponse,
} from '@/entities/user/types'

function qs(params: Record<string, string | number | boolean | undefined>): string {
  const search = new URLSearchParams()
  Object.entries(params).forEach(([k, v]) => {
    if (v !== undefined && v !== '' && v !== 'ROLE_UNSPECIFIED' && v !== 'CATALOG_TYPE_UNSPECIFIED') {
      search.set(k, String(v))
    }
  })
  const s = search.toString()
  return s ? `?${s}` : ''
}

export const adminUsersApi = {
  list(params: ListUsersRequest): Promise<ListUsersResponse> {
    const query: Record<string, string | number | boolean | undefined> = {}
    if (params.search != null) query.search = params.search
    if (params.role != null) query.role = params.role
    if (params.isBlocked != null) query.isBlocked = params.isBlocked
    if (params.limit != null) query.limit = params.limit
    if (params.offset != null) query.offset = params.offset
    return apiFetch<ListUsersResponse>(`/api/v1/admin/users${qs(query)}`)
  },

  create(body: CreateUserRequest): Promise<UserResponse> {
    return apiFetch<UserResponse>('/api/v1/admin/users', {
      method: 'POST',
      body: JSON.stringify(body),
    })
  },

  setBlocked(id: string, blocked: boolean): Promise<UserResponse> {
    return apiFetch<UserResponse>(`/api/v1/admin/users/${id}/block`, {
      method: 'PATCH',
      body: JSON.stringify({ blocked }),
    })
  },

  delete(id: string): Promise<void> {
    return apiFetch<void>(`/api/v1/admin/users/${id}`, { method: 'DELETE' })
  },
}
