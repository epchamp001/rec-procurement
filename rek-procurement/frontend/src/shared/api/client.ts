import { config } from '@/shared/config/env'

const TOKEN_KEY = 'access_token'

export function getToken(): string | null {
  return localStorage.getItem(TOKEN_KEY)
}

export function setToken(token: string): void {
  localStorage.setItem(TOKEN_KEY, token)
}

export function clearToken(): void {
  localStorage.removeItem(TOKEN_KEY)
}

let on401Callback: (() => void) | null = null
export function setOn401(cb: () => void) {
  on401Callback = cb
}

export interface ApiError {
  code?: number
  message: string
  details?: unknown[]
}

export async function apiFetch<T>(
  path: string,
  options: RequestInit = {},
  opts?: { on401?: () => void; on403?: () => void }
): Promise<T> {
  const url = `${config.apiBaseUrl}${path}`
  const token = getToken()
  const headers: HeadersInit = {
    'Content-Type': 'application/json',
    ...(options.headers as Record<string, string>),
  }
  if (token) {
    ;(headers as Record<string, string>)['Authorization'] = `Bearer ${token}`
  }

  const res = await fetch(url, { ...options, headers })

  if (res.status === 401) {
    clearToken()
    opts?.on401?.()
    on401Callback?.()
    const data = await res.json().catch(() => ({}))
    throw { message: (data as ApiError).message || 'Требуется авторизация', code: 401 }
  }

  if (res.status === 403) {
    opts?.on403?.()
    const data = await res.json().catch(() => ({}))
    throw { message: (data as ApiError).message || 'Недостаточно прав', code: 403 }
  }

  const text = await res.text()
  if (!res.ok) {
    let message = `Ошибка ${res.status}`
    try {
      const data = JSON.parse(text) as ApiError
      message = data.message || message
    } catch {
      if (text) message = text
    }
    throw { code: res.status, message }
  }

  if (!text) return undefined as T
  return JSON.parse(text) as T
}
