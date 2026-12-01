<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { listAuditLogs } from '@/api/audit'
import type { AuditLog } from '@/api/types'

const { t } = useI18n()

const logs = ref<AuditLog[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const loading = ref(false)

const operation = ref('')
const resourceType = ref('')
const userId = ref('')
const dateRange = ref<[string, string] | null>(null)

const OPERATION_LABELS = computed<Record<string, string>>(() => ({
  login: t('登录'),
  'login:fail': t('登录失败'),
  'password:change': t('修改密码'),
  'user:create': t('创建用户'),
  'user:update': t('更新用户'),
  'user:delete': t('删除用户'),
  'user:reset_password': t('重置密码'),
  'role:create': t('创建角色'),
  'role:update': t('更新角色'),
  'role:delete': t('删除角色'),
  'library:create': t('创建图标库'),
  'library:update': t('更新图标库'),
  'library:delete': t('删除图标库'),
  'icon:create': t('创建图标'),
  'icon:upload': t('上传图标'),
  'icon:batch_upload': t('批量上传'),
  'icon:update': t('更新图标'),
  'icon:delete': t('删除图标'),
  'icon:batch_delete': t('批量删除'),
  'icon:batch_move': t('批量移动'),
  'icon:duplicate': t('复制图标'),
  'category:create': t('创建分类'),
  'category:update': t('更新分类'),
  'category:delete': t('删除分类'),
  'category:sort': t('分类排序'),
  'tag:create': t('创建标签'),
  'tag:update': t('更新标签'),
  'tag:delete': t('删除标签'),
  'import:svg': t('SVG 导入'),
  'import:iconify_json': t('IconifyJSON 导入'),
  'export:create': t('创建导出'),
  'export:download': t('下载导出'),
  'source:import': t('公共图标导入'),
  'sync:catalog': t('同步目录'),
  'sync:content': t('同步内容'),
}))

const RESOURCE_TYPES = [
  'auth', 'user', 'role', 'library', 'icon', 'category', 'tag', 'import', 'export', 'source', 'sync',
]

async function load() {
  loading.value = true
  try {
    const params: Record<string, unknown> = { page: page.value, page_size: pageSize.value }
    if (operation.value) params.operation = operation.value
    if (resourceType.value) params.resource_type = resourceType.value
    if (userId.value) params.user_id = Number(userId.value)
    if (dateRange.value) {
      params.start = dateRange.value[0]
      params.end = dateRange.value[1]
    }
    const { list, meta } = await listAuditLogs(params)
    logs.value = list
    total.value = meta.total
  } catch (e) {
    ElMessage.error(t((e as Error).message))
  } finally {
    loading.value = false
  }
}

onMounted(load)

function search() {
  page.value = 1
  load()
}

function opLabel(op: string) {
  return OPERATION_LABELS.value[op] || op
}

function fmtTime(s: string) {
  return new Date(s).toLocaleString('zh-CN', { hour12: false })
}
</script>

<template>
  <div class="im-page">
    <div class="im-page-header">
      <h1 class="im-page-title">{{ t('系统管理 · 审计日志') }}</h1>
    </div>
    <div class="im-card">
      <div class="filter-bar">
        <el-select v-model="operation" :placeholder="t('操作类型')" clearable filterable style="width: 170px" @change="search">
          <el-option v-for="(label, code) in OPERATION_LABELS" :key="code" :label="label" :value="code" />
        </el-select>
        <el-select v-model="resourceType" :placeholder="t('资源类型')" clearable style="width: 130px" @change="search">
          <el-option v-for="rt in RESOURCE_TYPES" :key="rt" :label="rt" :value="rt" />
        </el-select>
        <el-input v-model="userId" :placeholder="t('用户 ID')" clearable style="width: 110px" @keyup.enter="search" @clear="search" />
        <el-date-picker
          v-model="dateRange"
          type="daterange"
          value-format="YYYY-MM-DD"
          :start-placeholder="t('开始日期')"
          :end-placeholder="t('结束日期')"
          style="width: 260px"
          @change="search"
        />
        <el-button @click="search">{{ t('查询') }}</el-button>
      </div>
      <el-table v-loading="loading" :data="logs" size="default">
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column :label="t('时间')" width="170">
          <template #default="{ row }">{{ fmtTime(row.created_at) }}</template>
        </el-table-column>
        <el-table-column prop="username" :label="t('用户')" width="120" />
        <el-table-column :label="t('操作')" width="140">
          <template #default="{ row }">
            <el-tag size="small" :type="row.operation.endsWith(':fail') ? 'danger' : 'primary'" effect="plain">
              {{ opLabel(row.operation) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="resource_type" :label="t('资源')" width="90" />
        <el-table-column prop="resource_id" :label="t('资源 ID')" width="80" />
        <el-table-column prop="summary" :label="t('摘要')" show-overflow-tooltip />
        <el-table-column prop="ip" label="IP" width="130" />
      </el-table>
      <div class="pager">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="pageSize"
          :total="total"
          :page-sizes="[20, 50, 100]"
          layout="total, sizes, prev, pager, next"
          @current-change="load"
          @size-change="search"
        />
      </div>
    </div>
  </div>
</template>

<style scoped>
.filter-bar {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-bottom: 14px;
}
.pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 14px;
}
</style>