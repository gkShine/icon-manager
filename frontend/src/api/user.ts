import { getPaged, post, put, del } from './client'
import type { User } from './types'

export interface UserCreateInput {
  username: string
  password: string
  role: string
  display_name?: string
  email?: string
}

export interface UserUpdateInput {
  display_name?: string
  email?: string
  role?: string
  status?: number
}

export function listUsers(params?: {
  page?: number
  page_size?: number
  keyword?: string
  role?: string
  status?: number
}) {
  return getPaged<User>('/users', params)
}
export function createUser(input: UserCreateInput) {
  return post<User>('/users', input)
}
export function updateUser(id: number, input: UserUpdateInput) {
  return put<User>(`/users/${id}`, input)
}
export function deleteUser(id: number) {
  return del(`/users/${id}`)
}
export function resetUserPassword(id: number, password: string) {
  return put(`/users/${id}/password`, { password })
}