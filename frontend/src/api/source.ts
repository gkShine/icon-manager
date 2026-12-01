import { get, getPaged, post, http } from './client'
import type { Collection } from './types'

export function listCollections(params?: {
  page?: number
  page_size?: number
  keyword?: string
  license?: string
}) {
  return getPaged<Collection>('/sources/collections', params)
}
export function getCollection(prefix: string) {
  return get<Collection>(`/sources/collections/${prefix}`)
}

export type CollectionIconsResult =
  | { notCached: false; names: string[]; total: number }
  | { notCached: true; taskId: number }

export async function collectionIcons(
  prefix: string,
  params?: { page?: number; page_size?: number; keyword?: string },
): Promise<CollectionIconsResult> {
  const resp = await http.get(`/sources/collections/${prefix}/icons`, { params })
  const body = resp.data
  if (body && body.code === 'COLLECTION_NOT_CACHED') {
    return { notCached: true, taskId: body.details?.task_id ?? 0 }
  }
  return {
    notCached: false,
    names: body.data ?? [],
    total: body.meta?.total ?? 0,
  }
}

export interface PublicIconDetail {
  prefix: string
  name: string
  icon: Record<string, unknown>
  author: string
  license: string
  license_url: string
  version: string
  source_url: string
}
export function publicIconDetail(prefix: string, name: string) {
  return get<PublicIconDetail>(`/sources/collections/${prefix}/icons/${name}`)
}

export async function collectionJson(prefix: string): Promise<Record<string, unknown>> {
  const resp = await http.get(`/sources/collections/${prefix}/json`)
  return resp.data as Record<string, unknown>
}

export interface SourceImportInput {
  names: string[]
  target_library_id: number
  name_strategy?: string
  name_prefix?: string
  name_map?: Record<string, string>
  color_mode?: string
  category_ids?: number[]
  tag_ids?: number[]
}
export function importFromCollection(prefix: string, input: SourceImportInput, idempotencyKey?: string) {
  return post<{ import_id: number; task_id: number }>(
    `/sources/collections/${prefix}/import`,
    input,
    { headers: idempotencyKey ? { 'Idempotency-Key': idempotencyKey } : undefined },
  )
}

export function syncCatalog() {
  return post<{ sync_task_id: number; task_id: number }>('/sources/sync')
}
export function syncCollection(prefix: string) {
  return post<{ task_id: number }>(`/sources/collections/${prefix}/sync`)
}