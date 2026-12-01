import { get, post, put, del } from './client'
import type { Tag } from './types'

export function listTags() {
  return get<Tag[]>('/tags')
}
export function createTag(name: string) {
  return post<Tag>('/tags', { name })
}
export function updateTag(id: number, name: string) {
  return put<Tag>(`/tags/${id}`, { name })
}
export function deleteTag(id: number) {
  return del(`/tags/${id}`)
}