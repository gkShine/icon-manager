<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { Task } from '@/api/types'

const { t } = useI18n()

const props = defineProps<{ task: Task | null; polling?: boolean }>()
const emit = defineEmits<{ (e: 'cancel'): void }>()

const statusType = computed(() => {
  switch (props.task?.status) {
    case 'succeeded':
      return 'success'
    case 'failed':
      return 'danger'
    case 'cancelled':
      return 'info'
    default:
      return 'warning'
  }
})
const statusLabel = computed(() => {
  const map: Record<string, string> = {
    queued: t('排队中'),
    running: t('处理中'),
    succeeded: t('已完成'),
    failed: t('失败'),
    cancelled: t('已取消'),
  }
  return props.task ? map[props.task.status] || props.task.status : t('等待任务')
})
const isTerminal = computed(() =>
  ['succeeded', 'failed', 'cancelled'].includes(props.task?.status || ''),
)
</script>

<template>
  <div class="im-card">
    <div style="display: flex; align-items: center; justify-content: space-between">
      <div style="display: flex; align-items: center; gap: 10px">
        <el-tag :type="statusType">{{ statusLabel }}</el-tag>
        <span v-if="task" class="im-muted">{{ t('任务') }} #{{ task.task_id }} · {{ task.task_type }}</span>
      </div>
      <el-button
        v-if="task && !isTerminal"
        size="small"
        type="danger"
        plain
        @click="emit('cancel')"
      >
        {{ t('取消') }}
      </el-button>
    </div>
    <el-progress
      v-if="task && !isTerminal"
      :percentage="task.progress.total ? Math.round(((task.progress.succeeded || 0) + (task.progress.failed || 0)) / task.progress.total * 100) : 0"
      :indeterminate="!task.progress.total"
      style="margin-top: 12px"
    />
    <div v-if="task?.progress.total" class="im-muted" style="margin-top: 8px">
      {{ t('成功 {succeeded} / 失败 {failed} / 共 {total}', { succeeded: task.progress.succeeded || 0, failed: task.progress.failed || 0, total: task.progress.total }) }}
    </div>
    <el-alert
      v-if="task?.status === 'failed' && task.error.message"
      :title="task.error.message"
      :description="task.error.code"
      type="error"
      :closable="false"
      style="margin-top: 12px"
    />
  </div>
</template>