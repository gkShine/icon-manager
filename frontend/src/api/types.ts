export interface User {
  id: number
  username: string
  role: string
  role_name?: string
  display_name?: string
  email?: string
  status?: number
  last_login_at?: string | null
  created_at?: string
  permissions?: string[]
}

export interface Role {
  id: number
  code: string
  name: string
  description: string
  is_builtin: number
  permissions: string[]
  user_count: number
  created_at: string
  updated_at: string
}

export interface Permission {
  id: number
  code: string
  module: string
  name: string
  description: string
  sort: number
}

export interface PermissionGroup {
  module: string
  module_name: string
  permissions: Permission[]
}

export interface AuditLog {
  id: number
  user_id: number
  username: string
  operation: string
  resource_type: string
  resource_id: number
  summary: string
  ip: string
  created_at: string
}

export interface Library {
  id: number
  name: string
  prefix: string
  description: string
  library_type: number
  status: number
  version: string
  created_by: number
  created_at: string
  updated_at: string
}

export interface CategoryRef {
  id: number
  name: string
}

export interface Icon {
  id: number
  library_id: number
  name: string
  title: string
  width: number
  height: number
  body: string
  original_file: string
  processed_file: string
  content_hash: string
  source_type: number
  source_id: number
  status: number
  created_at: string
  updated_at: string
  favorite: boolean
  license: string
  author: string
  categories: CategoryRef[] | null
  tags: string[] | null
}

export interface Category {
  id: number
  library_id: number
  parent_id: number
  name: string
  sort: number
  children?: Category[]
}

export interface Tag {
  id: number
  name: string
  created_at: string
}

export interface Collection {
  id: number
  prefix: string
  name: string
  total: number
  author: string
  license: string
  license_url: string
  version: string
  category: string
  cached: number
  cached_version: string
  synced_at: string | null
}

export interface IconExport {
  id: number
  library_id: number
  version: string
  prefix: string
  export_type: number
  icon_count: number
  file_path: string
  content_hash: string
  status: number
  error_message: string
  task_id: number
  created_at: string
  finished_at: string | null
}

export interface IconImport {
  id: number
  library_id: number
  import_type: number
  name_strategy: string
  total_count: number
  success_count: number
  fail_count: number
  status: number
  error_message: string
  task_id: number
  created_at: string
}

export interface SyncTask {
  id: number
  mode: string
  prefix: string
  status: number
  task_id: number
  error_message: string
  created_at: string
}

export interface DashboardStats {
  library_count: number
  icon_count: number
  favorite_count: number
  license_pending: number
  recent_imports: IconImport[]
  recent_exports: IconExport[]
  recent_sync_tasks: SyncTask[]
}

export type TaskStatus = 'queued' | 'running' | 'succeeded' | 'failed' | 'cancelled'

export interface TaskResultItem {
  filename?: string
  name?: string
  status: string
  icon_id?: number
  content_hash?: string
  warnings?: string[]
  error?: string
  error_code?: string
}

export interface Task {
  task_id: number
  task_type: string
  status: TaskStatus
  progress: Record<string, number>
  result: {
    items?: TaskResultItem[]
    succeeded?: number
    failed?: number
    total?: number
    icon_count?: number
    valid?: boolean
    prefix?: string
    errors?: string[]
    warnings?: string[]
    [k: string]: unknown
  } | null
  error: { code: string; message: string }
  ref_type: string
  ref_id: number
  created_at: string
}

export interface ExportPreview {
  icon_count: number
  prefix: string
  version: string
  license_summary: { license: string; count: number; icons: string[] }[]
  warnings: string[]
}

export interface PageMeta {
  request_id: string
  page: number
  page_size: number
  total: number
}

export interface ApiError {
  code: string
  message: string
  details?: Record<string, unknown>
  request_id?: string
}