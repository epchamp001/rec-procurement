export interface AuditEntry {
  id: string
  actorUserId?: string
  actor_user_id?: string
  action: string
  entityType?: string
  entity_type?: string
  entityId?: string
  entity_id?: string
  metaJson?: string
  meta_json?: string
  createdAt?: string
  created_at?: string
}

export interface ListAuditRequest {
  actorUserId?: string
  action?: string
  entityType?: string
  dateFrom?: string
  dateTo?: string
  limit?: number
  offset?: number
}

export interface ListAuditResponse {
  entries: AuditEntry[]
  total?: number
}
