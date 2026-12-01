import { get, post } from './client'
import type { Task } from './types'

export function getTask(id: number) {
  return get<Task>(`/tasks/${id}`)
}
export function cancelTask(id: number) {
  return post<{ task_id: number; status: string }>(`/tasks/${id}/cancel`)
}