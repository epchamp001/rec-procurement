import { useAuth } from '@/app/providers/AuthProvider'

const roleLabels: Record<string, string> = {
  ROLE_ADMIN: 'Администратор',
  ROLE_PURCHASER: 'Закупщик',
  ROLE_SUPPLIER: 'Поставщик',
  ROLE_VIEWER: 'Наблюдатель',
}

export function Topbar() {
  const { user } = useAuth()

  return (
    <header className="sticky top-0 z-30 flex h-14 items-center justify-between border-b border-slate-200 bg-white/95 px-4 backdrop-blur sm:px-6">
      <h1 className="text-lg font-semibold text-slate-900">Закупки РЭК</h1>
      <div className="flex items-center gap-4">
        {user && (
          <span className="text-sm text-slate-600">
            {user.login}
            <span className="ml-2 text-slate-400">({roleLabels[user.role] ?? user.role})</span>
          </span>
        )}
      </div>
    </header>
  )
}
