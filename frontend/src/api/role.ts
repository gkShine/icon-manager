import { get, post, put, del } from './client'
import type { PermissionGroup, Role } from './types'

export interface RoleInput {
  code: string
  name: string
  description?: string
  permissions: string[]
}

export interface RoleUpdateInput {
  name?: string
  description?: string
  permissions?: string[]
}

export function listRoles() {
  return get<Role[]>('/roles')
}
export function getRole(id: number) {
  return get<Role>(`/roles/${id}`)
}
export function createRole(input: RoleInput) {
  return post<Role>('/roles', input)
}
export function updateRole(id: number, input: RoleUpdateInput) {
  return put<Role>(`/roles/${id}`, input)
}
export function deleteRole(id: number) {
  return del(`/roles/${id}`)
}
export function listPermissions() {
  return get<PermissionGroup[]>('/permissions')
}