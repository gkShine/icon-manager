import { get, post, put, del } from './client'
import type { Category } from './types'

export interface CategoryInput {
  library_id: number
  parent_id?: number
  name: string
  sort?: number
}

export function categoryTree(library_id?: number) {
  return get<Category[]>('/categories', library_id ? { library_id } : undefined)
}
export function createCategory(input: CategoryInput) {
  return post<Category>('/categories', input)
}
export function updateCategory(id: number, input: Partial<CategoryInput>) {
  return put<Category>(`/categories/${id}`, input)
}
export function deleteCategory(id: number) {
  return del(`/categories/${id}`)
}
export function sortCategories(items: { id: number; sort: number; parent_id?: number }[]) {
  return put('/categories/sort', items)
}