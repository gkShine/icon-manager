import { get, getPaged, post, downloadBlob, saveBlob, http } from './client'
import type { ExportPreview, IconExport } from './types'

export interface ExportInput {
  library_id: number
  prefix?: string
  export_type: number
  icon_ids?: number[]
  category_ids?: number[]
  include_info?: boolean
  include_categories?: boolean
  include_aliases?: boolean
  version?: string
  format?: string
}

export function previewExport(input: ExportInput) {
  return post<ExportPreview>('/exports/preview', input)
}
export function createExport(input: ExportInput, idempotencyKey?: string) {
  return post<{ export_id: number; task_id: number; icon_count: number }>('/exports', input, {
    headers: idempotencyKey ? { 'Idempotency-Key': idempotencyKey } : undefined,
  })
}
export function listExports(params?: { page?: number; page_size?: number; library_id?: number }) {
  return getPaged<IconExport>('/exports', params)
}
export function getExport(id: number) {
  return get<IconExport>(`/exports/${id}`)
}
export async function downloadExport(id: number, filename: string) {
  const blob = await downloadBlob(`/exports/${id}/download`)
  saveBlob(blob, filename)
}
export async function validateJson(jsonText: string) {
  const resp = await http.post('/exports/validate', jsonText, {
    headers: { 'Content-Type': 'application/json' },
  })
  return resp.data.data as { task_id: number }
}