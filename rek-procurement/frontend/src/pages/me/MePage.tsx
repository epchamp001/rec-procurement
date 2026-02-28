import { useAuth } from '@/app/providers/AuthProvider'
import { Button } from '@/shared/ui/Button'
import { Badge } from '@/shared/ui/Badge'

const roleLabels: Record<string, string> = {
  ROLE_ADMIN: 'Администратор',
  ROLE_PURCHASER: 'Закупщик',
  ROLE_SUPPLIER: 'Поставщик',
  ROLE_VIEWER: 'Наблюдатель',
}

export function MePage() {
  const { user, logout } = useAuth()

  if (!user) return null

  return (
    <div className="mx-auto max-w-2xl">
      <h1 className="text-2xl font-semibold text-slate-900">Профиль</h1>
      <div className="mt-6 rounded-xl border border-slate-200 bg-white p-6 shadow-sm">
        <dl className="space-y-4">
          <div>
            <dt className="text-sm font-medium text-slate-500">Логин</dt>
            <dd className="mt-1 text-slate-900">{user.login}</dd>
          </div>
          <div>
            <dt className="text-sm font-medium text-slate-500">Роль</dt>
            <dd className="mt-1">
              <Badge variant={user.role === 'ROLE_ADMIN' ? 'default' : 'success'}>
                {roleLabels[user.role] ?? user.role}
              </Badge>
            </dd>
          </div>
          <div>
            <dt className="text-sm font-medium text-slate-500">Статус</dt>
            <dd className="mt-1">
              {user.isBlocked ? (
                <Badge variant="danger">Заблокирован</Badge>
              ) : (
                <Badge variant="success">Активен</Badge>
              )}
            </dd>
          </div>
        </dl>
        <div className="mt-6 border-t border-slate-200 pt-4">
          <Button variant="secondary" onClick={() => logout()}>
            Выйти
          </Button>
        </div>
      </div>
    </div>
  )
}
