export type Role =
  | 'ROLE_UNSPECIFIED'
  | 'ROLE_ADMIN'
  | 'ROLE_PURCHASER'
  | 'ROLE_SUPPLIER'
  | 'ROLE_VIEWER'

export interface User {
  id: string
  login: string
  role: Role
  isBlocked?: boolean
}

export interface LoginRequest {
  login: string
  password: string
}

export interface LoginResponse {
  accessToken: string
  expiresIn: number
}

export interface MeResponse {
  user: User
}

export interface CreateUserRequest {
  login: string
  password: string
  role: Role
}

export interface UserResponse {
  user: User
}

export interface ListUsersRequest {
  search?: string
  role?: Role
  isBlocked?: boolean
  limit?: number
  offset?: number
}

export interface ListUsersResponse {
  users: User[]
  total?: number
}

export interface SetUserBlockedRequest {
  id: string
  blocked: boolean
}
