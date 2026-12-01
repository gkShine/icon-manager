import { get } from './client'
import type { DashboardStats } from './types'

export function dashboardStats() {
  return get<DashboardStats>('/dashboard/stats')
}