<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { TaskResultItem } from '@/api/types'

const { t } = useI18n()

defineProps<{ items: TaskResultItem[] }>()

function statusType(s: string) {
  if (s === 'ok' || s === 'succeeded' || s === 'success') return 'success'
  if (s === 'skipped') return 'info'
  return 'danger'
}
</script>

<template>
  <el-table :data="items" size="small" border style="width: 100%">
    <el-table-column :label="t('文件 / 名称')" min-width="180">
      <template #default="{ row }">{{ row.name || row.filename || '—' }}</template>
    </el-table-column>
    <el-table-column :label="t('状态')" width="100">
      <template #default="{ row }">
        <el-tag :type="statusType(row.status)" size="small">{{ row.status }}</el-tag>
      </template>
    </el-table-column>
    <el-table-column :label="t('图标 ID')" width="90">
      <template #default="{ row }">{{ row.icon_id ?? '—' }}</template>
    </el-table-column>
    <el-table-column :label="t('说明')" min-width="220">
      <template #default="{ row }">
        <span v-if="row.error" style="color: #f56c6c">{{ row.error_code ? `[${row.error_code}] ` : '' }}{{ row.error }}</span>
        <span v-else-if="row.warnings?.length" class="im-muted">{{ row.warnings.join('; ') }}</span>
        <span v-else class="im-muted">—</span>
      </template>
    </el-table-column>
  </el-table>
</template>