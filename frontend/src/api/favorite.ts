import { get, getPaged, post, del } from './client'
import type { Icon } from './types'

export function listFavorites(params?: { page?: number; page_size?: number }) {
  return getPaged<Icon>('/favorites', params)
}
export function addFavorite(icon_id: number) {
  return post(`/favorites`, { icon_id })
}
export function removeFavorite(icon_id: number) {
  return del(`/favorites/${icon_id}`)
}
export function recentIcons(limit = 30) {
  return get<Icon[]>('/recent-icons', { limit })
}