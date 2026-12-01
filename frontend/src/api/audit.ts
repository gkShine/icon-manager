import { getPaged } from './client'
import type { AuditLog } from './types'

export function listAuditLogs(params?: {
  page?: number
  page_size?: number
  user_id?: number
  operation?: string
  resource_type?: string
  start?: string
  end?: string
}) {
  return getPaged<AuditLog>('/audit/logs', params)
}