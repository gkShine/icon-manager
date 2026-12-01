import { get, getPaged, post, put, del, http } from './client'
import type { Icon } from './types'

export interface IconQuery {
  library_id?: number
  keyword?: string
  category_id?: number
  tag_id?: number
  source_type?: number
  favorite?: boolean
  status?: number
  page?: number
  page_size?: number
  sort?: string
}

export function listIcons(params: IconQuery) {
  return getPaged<Icon>('/icons', params as Record<string, unknown>)
}
export function getIcon(id: number) {
  return get<Icon>(`/icons/${id}`)
}
export function updateIcon(
  id: number,
  input: { title?: string; name?: string; status?: number; category_ids?: number[]; tag_ids?: number[] },
) {
  return put<Icon>(`/icons/${id}`, input)
}
export function deleteIcon(id: number) {
  return del(`/icons/${id}`)
}
export function batchDelete(ids: number[]) {
  return post<{ deleted: number }>('/icons/batch-delete', { ids })
}
export function batchMove(ids: number[], category_ids: number[]) {
  return post<{ moved: number }>('/icons/batch-move', { ids, category_ids })
}
export function duplicateIcon(id: number) {
  return post<Icon>(`/icons/${id}/duplicate`)
}

export interface UploadOptions {
  library_id: number
  color_mode?: string
  name_strategy?: string
  name_prefix?: string
  category_ids?: number[]
  tag_ids?: number[]
}

function buildUploadForm(files: File[], opts: UploadOptions, field: string): FormData {
  const form = new FormData()
  form.append('library_id', String(opts.library_id))
  if (opts.color_mode) form.append('color_mode', opts.color_mode)
  if (opts.name_strategy) form.append('name_strategy', opts.name_strategy)
  if (opts.name_prefix) form.append('name_prefix', opts.name_prefix)
  if (opts.category_ids?.length) form.append('category_ids', opts.category_ids.join(','))
  if (opts.tag_ids?.length) form.append('tag_ids', opts.tag_ids.join(','))
  for (const f of files) form.append(field, f)
  return form
}

export interface AsyncTaskResult {
  import_id: number
  task_id: number
}

export function uploadSvg(files: File[], opts: UploadOptions, idempotencyKey?: string) {
  const form = buildUploadForm(files, opts, files.length > 1 ? 'files' : 'file')
  return post<AsyncTaskResult>('/icons/batch-upload', form, {
    headers: idempotencyKey ? { 'Idempotency-Key': idempotencyKey } : undefined,
  })
}

export function createManualIcon(input: {
  library_id: number
  name: string
  title?: string
  body: string
  width?: number
  height?: number
  color_mode?: string
  category_ids?: number[]
  tag_ids?: number[]
}) {
  return post<AsyncTaskResult & { name: string }>('/icons', input)
}

export async function fetchIconSvg(id: number): Promise<string> {
  const resp = await http.get(`/icons/${id}/svg`, { responseType: 'text' })
  return resp.data as string
}