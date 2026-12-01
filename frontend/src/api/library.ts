import { get, getPaged, post, put, del } from './client'
import type { Library } from './types'

export interface LibraryInput {
  name: string
  prefix: string
  description?: string
  version?: string
}

export function listLibraries(params?: { page?: number; page_size?: number; keyword?: string }) {
  return getPaged<Library>('/libraries', params)
}
export function getLibrary(id: number) {
  return get<Library>(`/libraries/${id}`)
}
export function createLibrary(input: LibraryInput) {
  return post<Library>('/libraries', input)
}
export function updateLibrary(id: number, input: Partial<LibraryInput>) {
  return put<Library>(`/libraries/${id}`, input)
}
export function deleteLibrary(id: number) {
  return del(`/libraries/${id}`)
}
export function libraryStats(id: number) {
  return get<Record<string, number>>(`/libraries/${id}/stats`)
}