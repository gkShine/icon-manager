import { post } from './client'
import type { AsyncTaskResult } from './icon'

export interface JsonImportOptions {
  library_id: number
  color_mode?: string
  name_strategy?: string
  name_prefix?: string
  category_ids?: number[]
  tag_ids?: number[]
  provider?: string
  collection_prefix?: string
  source_url?: string
  author?: string
  license?: string
  license_url?: string
  attribution?: string
}

export function importIconifyJson(file: File, opts: JsonImportOptions, idempotencyKey?: string) {
  const form = new FormData()
  form.append('library_id', String(opts.library_id))
  form.append('file', file)
  const fields: (keyof JsonImportOptions)[] = [
    'color_mode', 'name_strategy', 'name_prefix', 'provider', 'collection_prefix',
    'source_url', 'author', 'license', 'license_url', 'attribution',
  ]
  for (const k of fields) {
    const v = opts[k]
    if (typeof v === 'string' && v) form.append(k, v)
  }
  if (opts.category_ids?.length) form.append('category_ids', opts.category_ids.join(','))
  if (opts.tag_ids?.length) form.append('tag_ids', opts.tag_ids.join(','))
  return post<AsyncTaskResult>('/imports/iconify-json', form, {
    headers: idempotencyKey ? { 'Idempotency-Key': idempotencyKey } : undefined,
  })
}

export interface IconfontImportOptions {
  library_id: number
  color_mode?: string
  name_strategy?: string
  name_prefix?: string
  strip_prefix?: string
  category_ids?: number[]
  tag_ids?: number[]
}

export function importIconfontJs(file: File, opts: IconfontImportOptions, idempotencyKey?: string) {
  const form = new FormData()
  form.append('library_id', String(opts.library_id))
  form.append('file', file)
  const fields: (keyof IconfontImportOptions)[] = ['color_mode', 'name_strategy', 'name_prefix', 'strip_prefix']
  for (const k of fields) {
    const v = opts[k]
    if (typeof v === 'string' && v) form.append(k, v)
  }
  if (opts.category_ids?.length) form.append('category_ids', opts.category_ids.join(','))
  if (opts.tag_ids?.length) form.append('tag_ids', opts.tag_ids.join(','))
  return post<AsyncTaskResult>('/imports/iconfont-js', form, {
    headers: idempotencyKey ? { 'Idempotency-Key': idempotencyKey } : undefined,
  })
}