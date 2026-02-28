import { createContext, useCallback, useContext, useEffect, useState, type ReactNode } from 'react'
import { getToken, setToken, clearToken } from '@/shared/api/client'
import { authApi } from '@/shared/api/auth'
import type { User } from '@/entities/user/types'

interface AuthState {
  user: User | null
  isAuthReady: boolean
  isAuthenticated: boolean
}

interface AuthContextValue extends AuthState {
  login: (login: string, password: string) => Promise<void>
  logout: () => void
  refreshMe: () => Promise<void>
}

const AuthContext = createContext<AuthContextValue | null>(null)

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be used within AuthProvider')
  return ctx
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [state, setState] = useState<AuthState>({
    user: null,
    isAuthReady: false,
    isAuthenticated: false,
  })

  const refreshMe = useCallback(async () => {
    const token = getToken()
    if (!token) {
      setState((s) => ({ ...s, isAuthReady: true, user: null, isAuthenticated: false }))
      return
    }
    try {
      const res = await authApi.me()
      const user = (res as { user?: User }).user
      if (user) {
        setState((s) => ({ ...s, isAuthReady: true, user, isAuthenticated: true }))
      } else {
        setState((s) => ({ ...s, isAuthReady: true, user: null, isAuthenticated: false }))
      }
    } catch {
      clearToken()
      setState((s) => ({ ...s, isAuthReady: true, user: null, isAuthenticated: false }))
    }
  }, [])

  useEffect(() => {
    if (getToken()) {
      refreshMe()
    } else {
      setState((s) => ({ ...s, isAuthReady: true }))
    }
  }, [refreshMe])

  const login = useCallback(
    async (loginName: string, password: string) => {
      const res = await authApi.login({ login: loginName, password })
      const token =
        (res as { access_token?: string }).access_token ?? (res as { accessToken?: string }).accessToken
      if (!token) throw new Error('Нет токена в ответе')
      setToken(token)
      await refreshMe()
    },
    [refreshMe]
  )

  const logout = useCallback(() => {
    clearToken()
    setState({ user: null, isAuthReady: true, isAuthenticated: false })
  }, [])

  const value: AuthContextValue = {
    ...state,
    login,
    logout,
    refreshMe,
  }

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}
