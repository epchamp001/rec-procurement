import { useState, useEffect, useCallback } from 'react'
import { useParams } from 'react-router-dom'
import { useAuth } from '@/app/providers/AuthProvider'
import { catalogApi } from '@/shared/api/catalog'
import type { CatalogItem, CatalogType } from '@/entities/catalog/types'
import { Button } from '@/shared/ui/Button'
import { Input } from '@/shared/ui/Input'
import { Modal } from '@/shared/ui/Modal'
import { Table, TableHead, TableBody, TableRow, TableTh, TableTd } from '@/shared/ui/Table'
import { Badge } from '@/shared/ui/Badge'
import { Spinner } from '@/shared/ui/Spinner'
import { EmptyState } from '@/shared/ui/EmptyState'
import { useToast } from '@/shared/ui/Toast'
import { CatalogTypeLabels } from '@/shared/lib/catalogLabels'

const LIMIT = 20

export function CatalogPage() {
  const { type } = useParams<{ type: string }>()
  const catalogType = (type ?? 'CATALOG_TYPE_CATEGORY') as CatalogType
  const { user } = useAuth()
  const toast = useToast()
  const isAdmin = user?.role === 'ROLE_ADMIN'

  const [items, setItems] = useState<CatalogItem[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(true)
  const [offset, setOffset] = useState(0)
  const [search, setSearch] = useState('')
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<CatalogItem | null>(null)
  const [formCode, setFormCode] = useState('')
  const [formName, setFormName] = useState('')
  const [formActive, setFormActive] = useState(true)
  const [saving, setSaving] = useState(false)
  const [formError, setFormError] = useState('')

  const fetchItems = useCallback(
    async (off: number) => {
      setLoading(true)
      try {
        const res = await catalogApi.list(catalogType, {
          onlyActive: false,
          limit: LIMIT,
          offset: off,
        })
        const list = (res as { items?: CatalogItem[] }).items ?? []
        const tot = (res as { total?: number }).total ?? list.length
        setItems(list)
        setTotal(tot)
      } catch (err: unknown) {
        const msg = err && typeof err === 'object' && 'message' in err ? String((err as { message: string }).message) : 'Ошибка загрузки'
        toast.error(msg)
      } finally {
        setLoading(false)
      }
    },
    [catalogType, toast]
  )

  useEffect(() => {
    fetchItems(offset)
  }, [catalogType, offset, fetchItems])

  const filteredItems = search.trim()
    ? items.filter(
        (i) =>
          i.code.toLowerCase().includes(search.toLowerCase()) ||
          i.name.toLowerCase().includes(search.toLowerCase())
      )
    : items

  const openCreate = () => {
    setEditing(null)
    setFormCode('')
    setFormName('')
    setFormActive(true)
    setFormError('')
    setModalOpen(true)
  }

  const openEdit = (item: CatalogItem) => {
    setEditing(item)
    setFormCode(item.code)
    setFormName(item.name)
    setFormActive(item.isActive ?? true)
    setFormError('')
    setModalOpen(true)
  }

  const closeModal = () => {
    setModalOpen(false)
    setEditing(null)
  }

  const save = async () => {
    setFormError('')
    if (!formCode.trim() || !formName.trim()) {
      setFormError('Заполните код и название')
      return
    }
    setSaving(true)
    try {
      if (editing) {
        await catalogApi.adminUpdate(catalogType, editing.id, { code: formCode.trim(), name: formName.trim(), isActive: formActive })
        toast.success('Элемент обновлён')
      } else {
        await catalogApi.adminCreate(catalogType, { code: formCode.trim(), name: formName.trim() })
        toast.success('Элемент создан')
      }
      closeModal()
      fetchItems(offset)
    } catch (err: unknown) {
      const msg = err && typeof err === 'object' && 'message' in err ? String((err as { message: string }).message) : 'Ошибка сохранения'
      setFormError(msg)
    } finally {
      setSaving(false)
    }
  }

  const remove = async (item: CatalogItem) => {
    if (!window.confirm(`Удалить «${item.name}»?`)) return
    try {
      await catalogApi.adminDelete(catalogType, item.id)
      toast.success('Элемент удалён')
      fetchItems(offset)
    } catch (err: unknown) {
      const msg = err && typeof err === 'object' && 'message' in err ? String((err as { message: string }).message) : 'Ошибка удаления'
      toast.error(msg)
    }
  }

  const title = CatalogTypeLabels[catalogType] ?? type ?? 'Справочник'

  return (
    <div>
      <div className="mb-4 flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <h1 className="text-2xl font-semibold text-slate-900">{title}</h1>
        <div className="flex gap-2">
          <input
            type="search"
            placeholder="Поиск по коду, названию..."
            className="rounded-lg border border-slate-300 px-3 py-2 text-sm focus:border-accent focus:outline-none focus:ring-1 focus:ring-accent"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            aria-label="Поиск"
          />
          {isAdmin && (
            <Button onClick={openCreate}>Создать</Button>
          )}
        </div>
      </div>

      <div className="rounded-xl border border-slate-200 bg-white shadow-sm">
        {loading ? (
          <div className="flex justify-center py-12">
            <Spinner />
          </div>
        ) : filteredItems.length === 0 ? (
          <EmptyState title="Нет данных" description={search ? 'Нет совпадений по фильтру' : isAdmin ? 'Создайте первый элемент' : undefined} action={isAdmin && !search ? <Button onClick={openCreate}>Создать</Button> : undefined} />
        ) : (
          <>
            <Table>
              <TableHead>
                <TableRow>
                  <TableTh>Код</TableTh>
                  <TableTh>Название</TableTh>
                  <TableTh>Статус</TableTh>
                  {isAdmin && <TableTh />}
                </TableRow>
              </TableHead>
              <TableBody>
                {filteredItems.map((item) => (
                  <TableRow key={item.id}>
                    <TableTd>{item.code}</TableTd>
                    <TableTd>{item.name}</TableTd>
                    <TableTd>
                      <Badge variant={item.isActive !== false ? 'success' : 'default'}>{item.isActive !== false ? 'Активен' : 'Неактивен'}</Badge>
                    </TableTd>
                    {isAdmin && (
                      <TableTd>
                        <div className="flex gap-2">
                          <Button variant="ghost" onClick={() => openEdit(item)}>Изменить</Button>
                          <Button variant="danger" onClick={() => remove(item)}>Удалить</Button>
                        </div>
                      </TableTd>
                    )}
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

      <Modal open={modalOpen} onClose={closeModal} title={editing ? 'Редактировать' : 'Создать'}>
        <div className="space-y-4">
          <Input label="Код" value={formCode} onChange={(e) => setFormCode(e.target.value)} disabled={!!editing} />
          <Input label="Название" value={formName} onChange={(e) => setFormName(e.target.value)} />
          {editing && (
            <label className="flex items-center gap-2">
              <input type="checkbox" checked={formActive} onChange={(e) => setFormActive(e.target.checked)} className="rounded border-slate-300 text-accent focus:ring-accent" />
              <span className="text-sm text-slate-700">Активен</span>
            </label>
          )}
          {formError && <p className="text-sm text-red-600" role="alert">{formError}</p>}
          <div className="flex gap-2 pt-2">
            <Button onClick={save} loading={saving}>Сохранить</Button>
            <Button variant="secondary" onClick={closeModal}>Отмена</Button>
          </div>
        </div>
      </Modal>
    </div>
  )
}
