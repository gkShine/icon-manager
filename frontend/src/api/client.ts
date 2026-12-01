import axios, { AxiosError, type AxiosRequestConfig } from 'axios'
import { i18n } from '@/i18n'
import type { ApiError, PageMeta } from './types'

const TOKEN_KEY = 'im_token'

export function getToken(): string {
  return localStorage.getItem(TOKEN_KEY) || ''
}
export function setToken(token: string) {
  localStorage.setItem(TOKEN_KEY, token)
}
export function clearToken() {
  localStorage.removeItem(TOKEN_KEY)
}

export const http = axios.create({
  baseURL: '/api/v1',
  timeout: 60000,
})

http.interceptors.request.use((config) => {
  const token = getToken()
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

export class ApiRequestError extends Error {
  code: string
  details?: Record<string, unknown>
  status: number
  constructor(err: ApiError, status: number) {
    super(err.message)
    this.code = err.code
    this.details = err.details
    this.status = status
  }
}

http.interceptors.response.use(
  (resp) => resp,
  (error: AxiosError<ApiError>) => {
    const status = error.response?.status ?? 0
    if (status === 401) {
      clearToken()
      if (!location.pathname.startsWith('/login')) {
        location.href = '/login'
      }
    }
    const body = error.response?.data
    const apiErr: ApiError = body && body.code
      ? body
      : { code: 'NETWORK_ERROR', message: error.message || i18n.global.t('网络请求失败') }
    // 后端中文错误文案：词典中存在对应 key 时按当前语言翻译，否则原样透传。
    const message = i18n.global.te(apiErr.message) ? i18n.global.t(apiErr.message) : apiErr.message
    return Promise.reject(new ApiRequestError({ ...apiErr, message }, status))
  },
)

interface Envelope<T> {
  data: T
  meta: { request_id: string } & Partial<PageMeta>
}

export async function get<T>(url: string, params?: Record<string, unknown>): Promise<T> {
  const resp = await http.get<Envelope<T>>(url, { params })
  return resp.data.data
}

export async function getPaged<T>(
  url: string,
  params?: Record<string, unknown>,
): Promise<{ list: T[]; meta: PageMeta }> {
  const resp = await http.get<Envelope<T[]>>(url, { params })
  const m = resp.data.meta
  return {
    list: resp.data.data ?? [],
    meta: {
      request_id: m.request_id,
      page: m.page ?? 1,
      page_size: m.page_size ?? 50,
      total: m.total ?? 0,
    },
  }
}

export async function post<T>(url: string, body?: unknown, config?: AxiosRequestConfig): Promise<T> {
  const resp = await http.post<Envelope<T>>(url, body, config)
  return resp.data.data
}

export async function put<T>(url: string, body?: unknown): Promise<T> {
  const resp = await http.put<Envelope<T>>(url, body)
  return resp.data.data
}

export async function del<T>(url: string, body?: unknown): Promise<T> {
  const resp = await http.delete<Envelope<T>>(url, { data: body })
  return resp.data.data
}

export async function downloadBlob(url: string): Promise<Blob> {
  const resp = await http.get(url, { responseType: 'blob' })
  return resp.data as Blob
}

export function saveBlob(blob: Blob, filename: string) {
  const objectUrl = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = objectUrl
  a.download = filename
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(objectUrl)
}