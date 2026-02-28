import { useState } from 'react'
import { useNavigate, useLocation } from 'react-router-dom'
import { useAuth } from '@/app/providers/AuthProvider'
import { Button } from '@/shared/ui/Button'
import { Input } from '@/shared/ui/Input'

export function LoginPage() {
  const { login, isAuthenticated } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()
  const from = (location.state as { from?: { pathname: string } })?.from?.pathname ?? '/me'

  const [loginVal, setLoginVal] = useState('')
  const [password, setPassword] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  if (isAuthenticated) {
    navigate(from, { replace: true })
    return null
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    setError('')
    if (!loginVal.trim() || !password) {
      setError('Введите логин и пароль')
      return
    }
    setLoading(true)
    try {
      await login(loginVal.trim(), password)
      navigate(from, { replace: true })
    } catch (err: unknown) {
      const msg = err && typeof err === 'object' && 'message' in err ? String((err as { message: string }).message) : 'Ошибка входа'
      setError(msg)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="flex min-h-screen items-center justify-center bg-surface bg-grid-pattern bg-grid p-4">
      <div className="w-full max-w-sm rounded-xl border border-slate-200 bg-white p-6 shadow-sm">
        <h1 className="text-xl font-semibold text-slate-900">Вход в систему</h1>
        <p className="mt-1 text-sm text-slate-500">Закупки РЭК</p>
        <form onSubmit={handleSubmit} className="mt-6 space-y-4">
          <Input
            label="Логин"
            type="text"
            autoComplete="username"
            value={loginVal}
            onChange={(e) => setLoginVal(e.target.value)}
            error={error && !password ? error : undefined}
            disabled={loading}
          />
          <Input
            label="Пароль"
            type="password"
            autoComplete="current-password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            error={error && password ? error : undefined}
            disabled={loading}
          />
          <Button type="submit" className="w-full" loading={loading}>
            Войти
          </Button>
        </form>
      </div>
    </div>
  )
}
