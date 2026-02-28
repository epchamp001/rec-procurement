import { apiFetch, clearToken } from '@/shared/api/client'
import type { LoginRequest, LoginResponse, MeResponse } from '@/entities/user/types'

export const authApi = {
  login(body: LoginRequest): Promise<LoginResponse> {
    return apiFetch<LoginResponse>('/api/v1/auth/login', {
      method: 'POST',
      body: JSON.stringify(body),
    })
  },

  me(): Promise<MeResponse> {
    return apiFetch<MeResponse>('/api/v1/auth/me')
  },

  logout(): void {
    clearToken()
  },
}
