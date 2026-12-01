<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { listExports, downloadExport } from '@/api/export'
import type { IconExport } from '@/api/types'

const { t } = useI18n()
const router = useRouter()
const history = ref<IconExport[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const loading = ref(false)
const downloadingId = ref(0)

const exportStatus = computed<Record<number, { label: string; type: 'info' | 'warning' | 'success' | 'danger' }>>(() => ({
  0: { label: t('排队'), type: 'info' },
  1: { label: t('处理中'), type: 'warning' },
  2: { label: t('成功'), type: 'success' },
  3: { label: t('失败'), type: 'danger' },
}))

async function load() {
  loading.value = true
  try {
    const { list, meta } = await listExports({ page: page.value, page_size: pageSize.value })
    history.value = list
    total.value = meta.total
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    loading.value = false
  }
}

onMounted(load)

async function download(row: IconExport) {
  downloadingId.value = row.id
  try {
    const ext = row.file_path?.endsWith('.zip') ? '.zip' : '.json'
    await downloadExport(row.id, `${row.prefix}-${row.version}${ext}`)
    ElMessage.success(t('下载成功'))
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    downloadingId.value = 0
  }
}

function fmtTime(s?: string | null) {
  if (!s) return '—'
  return new Date(s).toLocaleString('zh-CN', { hour12: false })
}
</script>

<template>
  <div class="im-page">
    <div class="im-page-header">
      <h1 class="im-page-title">{{ t('导出管理 · 导出历史') }}</h1>
      <div style="display: flex; gap: 10px">
        <el-button @click="load">{{ t('刷新') }}</el-button>
        <el-button type="primary" @click="router.push('/exports/config')">{{ t('新建导出') }}</el-button>
      </div>
    </div>
    <div class="im-card">
      <el-table v-loading="loading" :data="history" @row-click="(r: IconExport) => router.push(`/exports/${r.id}`)">
        <el-table-column prop="prefix" label="Prefix" width="140" />
        <el-table-column prop="version" :label="t('版本')" width="110" />
        <el-table-column prop="icon_count" :label="t('图标数')" width="90" />
        <el-table-column :label="t('状态')" width="100">
          <template #default="{ row }">
            <el-tag size="small" :type="exportStatus[row.status]?.type || 'info'">
              {{ exportStatus[row.status]?.label || t('未知') }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="t('创建时间')" width="180">
          <template #default="{ row }">{{ fmtTime(row.created_at) }}</template>
        </el-table-column>
        <el-table-column :label="t('内容 Hash')" show-overflow-tooltip>
          <template #default="{ row }">
            <span class="im-muted">{{ row.content_hash || '—' }}</span>
          </template>
        </el-table-column>
        <el-table-column :label="t('操作')" width="150" fixed="right">
          <template #default="{ row }">
            <div class="row-ops">
              <el-button link size="small" type="primary" @click.stop="router.push(`/exports/${row.id}`)">{{ t('详情') }}</el-button>
              <el-button
                v-perm="'export:download'"
                link
                size="small"
                :disabled="row.status !== 2"
                :loading="downloadingId === row.id"
                @click.stop="download(row)"
              >
                {{ t('下载') }}
              </el-button>
            </div>
          </template>
        </el-table-column>
      </el-table>
      <div class="pager">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="pageSize"
          :total="total"
          :page-sizes="[20, 50, 100]"
          layout="total, sizes, prev, pager, next"
          @current-change="load"
          @size-change="() => { page = 1; load() }"
        />
      </div>
    </div>
  </div>
</template>

<style scoped>
.pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 14px;
}
.row-ops {
  display: flex;
  align-items: center;
  gap: 2px;
  white-space: nowrap;
}
.row-ops .el-button {
  margin-left: 0;
  padding: 4px 6px;
}
</style>