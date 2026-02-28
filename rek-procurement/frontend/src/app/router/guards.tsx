import { Navigate, useLocation } from 'react-router-dom'
import { useAuth } from '@/app/providers/AuthProvider'

export function RequireAuth({ children }: { children: React.ReactNode }) {
  const { isAuthReady, isAuthenticated } = useAuth()
  const location = useLocation()

  if (!isAuthReady) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-surface">
        <div className="h-10 w-10 animate-spin rounded-full border-2 border-slate-200 border-t-accent" aria-label="Загрузка" />
      </div>
    )
  }

  if (!isAuthenticated) {
    return <Navigate to="/login" state={{ from: location }} replace />
  }

  return <>{children}</>
}

export function RequireAdmin({ children }: { children: React.ReactNode }) {
  const { user, isAuthReady, isAuthenticated } = useAuth()

  if (!isAuthReady || !isAuthenticated) return null

  if (user?.role !== 'ROLE_ADMIN') {
    return (
      <div className="flex min-h-[40vh] items-center justify-center p-4">
        <p className="text-slate-600">Недостаточно прав для просмотра раздела.</p>
      </div>
    )
  }

  return <>{children}</>
}
