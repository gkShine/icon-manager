import { get, post, setToken, clearToken } from './client'
import type { User } from './types'

export async function login(username: string, password: string): Promise<User> {
  const data = await post<{ token: string; user: User }>('/auth/login', { username, password })
  setToken(data.token)
  return data.user
}

export function me(): Promise<User> {
  return get<User>('/auth/me')
}

export function changePassword(oldPassword: string, newPassword: string) {
  return post<{ changed: boolean }>('/auth/change-password', {
    old_password: oldPassword,
    new_password: newPassword,
  })
}

export function logout() {
  clearToken()
}