import { useState, useEffect, useCallback } from 'react'
import { useSearchParams } from 'react-router-dom'
import { auditApi } from '@/shared/api/audit'
import type { AuditEntry } from '@/entities/audit/types'
import { Button } from '@/shared/ui/Button'
import { Input } from '@/shared/ui/Input'
import { Modal } from '@/shared/ui/Modal'
import { Table, TableHead, TableBody, TableRow, TableTh, TableTd } from '@/shared/ui/Table'
import { Spinner } from '@/shared/ui/Spinner'
import { EmptyState } from '@/shared/ui/EmptyState'
import { useToast } from '@/shared/ui/Toast'
import { buildSearchParams, parseSearchParams } from '@/shared/lib/querystring'

const LIMIT = 20

export function AdminAuditPage() {
  const [searchParams, setSearchParams] = useSearchParams()
  const toast = useToast()

  const [entries, setEntries] = useState<AuditEntry[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(true)
  const [actorUserId, setActorUserId] = useState(() => parseSearchParams(searchParams.toString()).actorUserId ?? '')
  const [action, setAction] = useState(() => parseSearchParams(searchParams.toString()).action ?? '')
  const [entityType, setEntityType] = useState(() => parseSearchParams(searchParams.toString()).entityType ?? '')
  const [dateFrom, setDateFrom] = useState(() => parseSearchParams(searchParams.toString()).dateFrom ?? '')
  const [dateTo, setDateTo] = useState(() => parseSearchParams(searchParams.toString()).dateTo ?? '')
  const [offset, setOffset] = useState(() => Math.max(0, parseInt(parseSearchParams(searchParams.toString()).offset ?? '0', 10)))
  const [detailEntry, setDetailEntry] = useState<AuditEntry | null>(null)

  const fetchAudit = useCallback(async (off: number) => {
    setLoading(true)
    try {
      const res = await auditApi.list({
        actorUserId: actorUserId || undefined,
        action: action || undefined,
        entityType: entityType || undefined,
        dateFrom: dateFrom || undefined,
        dateTo: dateTo || undefined,
        limit: LIMIT,
        offset: off,
      })
      const list = (res as { entries?: AuditEntry[] }).entries ?? (res as { items?: AuditEntry[] }).items ?? []
      const tot = (res as { total?: number }).total ?? (res as { total?: string }).total
      setEntries(list)
      setTotal(typeof tot === 'string' ? parseInt(tot, 10) : (tot ?? list.length))
    } catch (err: unknown) {
      const msg = err && typeof err === 'object' && 'message' in err ? String((err as { message: string }).message) : 'Ошибка загрузки'
      toast.error(msg)
    } finally {
      setLoading(false)
    }
  }, [actorUserId, action, entityType, dateFrom, dateTo, toast])

  useEffect(() => {
    fetchAudit(offset)
  }, [fetchAudit, offset])

  useEffect(() => {
    const params: Record<string, string | undefined> = {}
    if (actorUserId) params.actorUserId = actorUserId
    if (action) params.action = action
    if (entityType) params.entityType = entityType
    if (dateFrom) params.dateFrom = dateFrom
    if (dateTo) params.dateTo = dateTo
    if (offset > 0) params.offset = String(offset)
    setSearchParams(buildSearchParams(params).slice(1), { replace: true })
  }, [actorUserId, action, entityType, dateFrom, dateTo, offset, setSearchParams])

  const applyFilters = () => setOffset(0)

  return (
    <div>
      <h1 className="mb-4 text-2xl font-semibold text-slate-900">Журнал аудита</h1>

      <div className="mb-4 flex flex-wrap gap-2 rounded-lg border border-slate-200 bg-white p-4">
        <Input
          label="ID пользователя"
          value={actorUserId}
          onChange={(e) => setActorUserId(e.target.value)}
          placeholder="actor_user_id"
        />
        <Input label="Действие" value={action} onChange={(e) => setAction(e.target.value)} placeholder="action" />
        <Input label="Тип сущности" value={entityType} onChange={(e) => setEntityType(e.target.value)} placeholder="entity_type" />
        <Input label="Дата от" type="date" value={dateFrom} onChange={(e) => setDateFrom(e.target.value)} />
        <Input label="Дата до" type="date" value={dateTo} onChange={(e) => setDateTo(e.target.value)} />
        <div className="flex items-end">
          <Button onClick={applyFilters}>Применить</Button>
        </div>
      </div>

      <div className="rounded-xl border border-slate-200 bg-white shadow-sm">
        {loading ? (
          <div className="flex justify-center py-12">
            <Spinner />
          </div>
        ) : entries.length === 0 ? (
          <EmptyState title="Нет записей" />
        ) : (
          <>
            <Table>
              <TableHead>
                <TableRow>
                  <TableTh>Дата</TableTh>
                  <TableTh>Пользователь (ID)</TableTh>
                  <TableTh>Действие</TableTh>
                  <TableTh>Тип</TableTh>
                  <TableTh>ID сущности</TableTh>
                  <TableTh />
                </TableRow>
              </TableHead>
              <TableBody>
                {entries.map((e) => (
                  <TableRow key={e.id}>
                    <TableTd>{e.createdAt ?? e.created_at}</TableTd>
                    <TableTd>{e.actorUserId ?? e.actor_user_id ?? '—'}</TableTd>
                    <TableTd>{e.action}</TableTd>
                    <TableTd>{e.entityType ?? e.entity_type}</TableTd>
                    <TableTd>{e.entityId ?? e.entity_id}</TableTd>
                    <TableTd>
                      <Button variant="ghost" onClick={() => setDetailEntry(e)}>Подробности</Button>
                    </TableTd>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
            {total > LIMIT && (
              <div className="flex justify-between border-t border-slate-200 px-4 py-3">
                <span className="text-sm text-slate-600">Всего: {total}</span>
                <div className="flex gap-2">
                  <Button variant="secondary" disabled={offset === 0} onClick={() => setOffset((o) => Math.max(0, o - LIMIT))}>Назад</Button>
                  <Button variant="secondary" disabled={offset + LIMIT >= total} onClick={() => setOffset((o) => o + LIMIT)}>Вперёд</Button>
                </div>
              </div>
            )}
          </>
        )}
      </div>

      <Modal open={!!detailEntry} onClose={() => setDetailEntry(null)} title="Подробности записи">
        {detailEntry && (
          <div className="space-y-2 font-mono text-sm">
            <p><span className="text-slate-500">action:</span> {detailEntry.action}</p>
            <p><span className="text-slate-500">entity_type:</span> {detailEntry.entityType ?? detailEntry.entity_type}</p>
            <p><span className="text-slate-500">entity_id:</span> {detailEntry.entityId ?? detailEntry.entity_id}</p>
            {(detailEntry.metaJson ?? (detailEntry as { meta_json?: string }).meta_json) && (
              <pre className="mt-2 max-h-48 overflow-auto rounded bg-slate-100 p-2 text-xs">
                {(detailEntry.metaJson ?? (detailEntry as { meta_json?: string }).meta_json)}
              </pre>
            )}
          </div>
        )}
      </Modal>
    </div>
  )
}