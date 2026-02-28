import { useState, useEffect, useCallback } from 'react'
import { useSearchParams } from 'react-router-dom'
import { adminUsersApi } from '@/shared/api/adminUsers'
import type { User, Role } from '@/entities/user/types'
import { Button } from '@/shared/ui/Button'
import { Input } from '@/shared/ui/Input'
import { Select } from '@/shared/ui/Select'
import { Modal } from '@/shared/ui/Modal'
import { Table, TableHead, TableBody, TableRow, TableTh, TableTd } from '@/shared/ui/Table'
import { Badge } from '@/shared/ui/Badge'
import { Spinner } from '@/shared/ui/Spinner'
import { EmptyState } from '@/shared/ui/EmptyState'
import { useToast } from '@/shared/ui/Toast'
import { debounce } from '@/shared/lib/debounce'
import { buildSearchParams, parseSearchParams } from '@/shared/lib/querystring'

const LIMIT = 20
const roleOptions: { value: Role; label: string }[] = [
  { value: 'ROLE_ADMIN', label: 'Администратор' },
  { value: 'ROLE_PURCHASER', label: 'Закупщик' },
  { value: 'ROLE_SUPPLIER', label: 'Поставщик' },
  { value: 'ROLE_VIEWER', label: 'Наблюдатель' },
]

export function AdminUsersPage() {
  const [searchParams, setSearchParams] = useSearchParams()
  const toast = useToast()

  const [users, setUsers] = useState<User[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(true)
  const [search, setSearch] = useState(() => parseSearchParams(searchParams.toString()).search ?? '')
  const [role, setRole] = useState<Role>(() => (parseSearchParams(searchParams.toString()).role as Role) ?? 'ROLE_UNSPECIFIED')
  const [isBlocked, setIsBlocked] = useState<boolean | undefined>(() => {
    const b = parseSearchParams(searchParams.toString()).isBlocked
    if (b === 'true') return true
    if (b === 'false') return false
    return undefined
  })
  const [offset, setOffset] = useState(() => Math.max(0, parseInt(parseSearchParams(searchParams.toString()).offset ?? '0', 10)))
  const [modalOpen, setModalOpen] = useState(false)
  const [createLogin, setCreateLogin] = useState('')
  const [createPassword, setCreatePassword] = useState('')
  const [createRole, setCreateRole] = useState<Role>('ROLE_VIEWER')
  const [creating, setCreating] = useState(false)
  const [formError, setFormError] = useState('')

  const fetchUsers = useCallback(async (off: number) => {
    setLoading(true)
    try {
      const res = await adminUsersApi.list({
        search: search || undefined,
        role: role === 'ROLE_UNSPECIFIED' ? undefined : role,
        isBlocked,
        limit: LIMIT,
        offset: off,
      })
      const list = (res as { users?: User[] }).users ?? []
      const tot = (res as { total?: number }).total ?? (res as { total?: string }).total
      setUsers(list)
      setTotal(typeof tot === 'string' ? parseInt(tot, 10) : (tot ?? list.length))
    } catch (err: unknown) {
      const msg = err && typeof err === 'object' && 'message' in err ? String((err as { message: string }).message) : 'Ошибка загрузки'
      toast.error(msg)
    } finally {
      setLoading(false)
    }
  }, [search, role, isBlocked, toast])

  useEffect(() => {
    fetchUsers(offset)
  }, [fetchUsers, offset])

  useEffect(() => {
    const params: Record<string, string | undefined> = {}
    if (search) params.search = search
    if (role && role !== 'ROLE_UNSPECIFIED') params.role = role
    if (isBlocked !== undefined) params.isBlocked = String(isBlocked)
    if (offset > 0) params.offset = String(offset)
    setSearchParams(buildSearchParams(params).slice(1), { replace: true })
  }, [search, role, isBlocked, offset, setSearchParams])

  const debouncedSearch = useCallback(debounce(() => setOffset(0), 300), [])

  const openCreate = () => {
    setCreateLogin('')
    setCreatePassword('')
    setCreateRole('ROLE_VIEWER')
    setFormError('')
    setModalOpen(true)
  }

  const create = async () => {
    setFormError('')
    if (!createLogin.trim() || !createPassword) {
      setFormError('Введите логин и пароль')
      return
    }
    setCreating(true)
    try {
      await adminUsersApi.create({ login: createLogin.trim(), password: createPassword, role: createRole })
      toast.success('Пользователь создан')
      setModalOpen(false)
      fetchUsers(offset)
    } catch (err: unknown) {
      const msg = err && typeof err === 'object' && 'message' in err ? String((err as { message: string }).message) : 'Ошибка создания'
      setFormError(msg)
    } finally {
      setCreating(false)
    }
  }

  const setBlocked = async (u: User, blocked: boolean) => {
    try {
      await adminUsersApi.setBlocked(u.id, blocked)
      toast.success(blocked ? 'Пользователь заблокирован' : 'Пользователь разблокирован')
      fetchUsers(offset)
    } catch (err: unknown) {
      const msg = err && typeof err === 'object' && 'message' in err ? String((err as { message: string }).message) : 'Ошибка'
      toast.error(msg)
    }
  }

  const deleteUser = async (u: User) => {
    if (!window.confirm(`Удалить пользователя ${u.login}? Это действие необратимо.`)) return
    try {
      await adminUsersApi.delete(u.id)
      toast.success('Пользователь удалён')
      fetchUsers(offset)
    } catch (err: unknown) {
      const msg = err && typeof err === 'object' && 'message' in err ? String((err as { message: string }).message) : 'Ошибка удаления'
      toast.error(msg)
    }
  }

  return (
    <div>
      <div className="mb-4 flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <h1 className="text-2xl font-semibold text-slate-900">Пользователи</h1>
        <Button onClick={openCreate}>Создать пользователя</Button>
      </div>

      <div className="mb-4 flex flex-wrap gap-2 rounded-lg border border-slate-200 bg-white p-4">
        <input
          type="search"
          placeholder="Поиск по логину"
          className="rounded-lg border border-slate-300 px-3 py-2 text-sm focus:border-accent focus:outline-none focus:ring-1 focus:ring-accent"
          value={search}
          onChange={(e) => {
            setSearch(e.target.value)
            debouncedSearch()
          }}
          aria-label="Поиск"
        />
        <Select
          options={[{ value: 'ROLE_UNSPECIFIED', label: 'Все роли' }, ...roleOptions]}
          value={role}
          onChange={(e) => {
            setRole(e.target.value as Role)
            setOffset(0)
          }}
        />
        <select
          className="rounded-lg border border-slate-300 px-3 py-2 text-sm focus:border-accent focus:outline-none focus:ring-1 focus:ring-accent"
          value={isBlocked === undefined ? '' : String(isBlocked)}
          onChange={(e) => {
            const v = e.target.value
            setIsBlocked(v === '' ? undefined : v === 'true')
            setOffset(0)
          }}
        >
          <option value="">Все</option>
          <option value="false">Активные</option>
          <option value="true">Заблокированные</option>
        </select>
      </div>

      <div className="rounded-xl border border-slate-200 bg-white shadow-sm">
        {loading ? (
          <div className="flex justify-center py-12">
            <Spinner />
          </div>
        ) : users.length === 0 ? (
          <EmptyState title="Нет пользователей" />
        ) : (
          <>
            <Table>
              <TableHead>
                <TableRow>
                  <TableTh>Логин</TableTh>
                  <TableTh>Роль</TableTh>
                  <TableTh>Статус</TableTh>
                  <TableTh>Действия</TableTh>
                </TableRow>
              </TableHead>
              <TableBody>
                {users.map((u) => (
                  <TableRow key={u.id}>
                    <TableTd>{u.login}</TableTd>
                    <TableTd><Badge>{u.role}</Badge></TableTd>
                    <TableTd>
                      <Badge variant={u.isBlocked ? 'danger' : 'success'}>{u.isBlocked ? 'Заблокирован' : 'Активен'}</Badge>
                    </TableTd>
                    <TableTd>
                      <div className="flex gap-2">
                        <Button variant="secondary" onClick={() => setBlocked(u, !u.isBlocked)}>
                          {u.isBlocked ? 'Разблокировать' : 'Заблокировать'}
                        </Button>
                        <Button variant="danger" onClick={() => deleteUser(u)}>Удалить</Button>
                      </div>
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

      <Modal open={modalOpen} onClose={() => setModalOpen(false)} title="Создать пользователя">
        <div className="space-y-4">
          <Input label="Логин" value={createLogin} onChange={(e) => setCreateLogin(e.target.value)} />
          <Input label="Пароль" type="password" value={createPassword} onChange={(e) => setCreatePassword(e.target.value)} />
          <Select label="Роль" options={roleOptions} value={createRole} onChange={(e) => setCreateRole(e.target.value as Role)} />
          {formError && <p className="text-sm text-red-600" role="alert">{formError}</p>}
          <div className="flex gap-2 pt-2">
            <Button onClick={create} loading={creating}>Создать</Button>
            <Button variant="secondary" onClick={() => setModalOpen(false)}>Отмена</Button>
          </div>
        </div>
      </Modal>
    </div>
  )
}
