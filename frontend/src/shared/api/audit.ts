import { apiFetch } from '@/shared/api/client'
import type { ListAuditRequest, ListAuditResponse } from '@/entities/audit/types'

function qs(params: Record<string, string | number | undefined>): string {
  const search = new URLSearchParams()
  Object.entries(params).forEach(([k, v]) => {
    if (v !== undefined && v !== '') search.set(k, String(v))
  })
  const s = search.toString()
  return s ? `?${s}` : ''
}

export const auditApi = {
  list(params: ListAuditRequest): Promise<ListAuditResponse> {
    const q: Record<string, string | number | undefined> = {
      actor_user_id: params.actorUserId,
      action: params.action,
      entity_type: params.entityType,
      date_from: params.dateFrom,
      date_to: params.dateTo,
      limit: params.limit,
      offset: params.offset,
    }
    return apiFetch<ListAuditResponse>(`/api/v1/admin/audit${qs(q)}`)
  },
}
