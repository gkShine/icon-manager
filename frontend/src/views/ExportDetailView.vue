<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import TaskProgress from '@/components/TaskProgress.vue'
import { getExport, downloadExport } from '@/api/export'
import { getTask } from '@/api/task'
import { useTaskPolling } from '@/composables/useTaskPolling'
import type { IconExport, Task } from '@/api/types'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const id = Number(route.params.id)
const record = ref<IconExport | null>(null)
const { task, polling, start } = useTaskPolling()
const downloading = ref(false)

const exportStatus = computed<Record<number, string>>(() => ({ 0: t('排队'), 1: t('处理中'), 2: t('成功'), 3: t('失败') }))

const isZip = computed(() => (record.value?.file_path || '').endsWith('.zip'))
const downloadName = computed(() => {
  const r = record.value
  if (!r) return ''
  return `${r.prefix}-${r.version}${isZip.value ? '.zip' : '.json'}`
})

async function load() {
  record.value = await getExport(id)
  if (record.value.task_id) start(record.value.task_id)
}
onMounted(load)

async function download() {
  if (!record.value) return
  downloading.value = true
  try {
    await downloadExport(record.value.id, downloadName.value)
    ElMessage.success(t('下载成功'))
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    downloading.value = false
  }
}
</script>

<template>
  <div class="im-page">
    <div class="im-page-header">
      <h1 class="im-page-title">{{ t('导出详情') }}</h1>
      <el-button text @click="router.push('/exports/history')">{{ t('← 返回列表') }}</el-button>
    </div>
    <el-skeleton v-if="!record" :rows="4" animated />
    <template v-else>
      <div class="im-card">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="Prefix">{{ record.prefix }}</el-descriptions-item>
          <el-descriptions-item :label="t('版本')">{{ record.version }}</el-descriptions-item>
          <el-descriptions-item :label="t('图标数')">{{ record.icon_count }}</el-descriptions-item>
          <el-descriptions-item :label="t('状态')">{{ exportStatus[record.status] }}</el-descriptions-item>
          <el-descriptions-item :label="t('格式')" :span="2">
            {{ isZip ? t('Vue 组件包 (.zip)') : 'IconifyJSON (.json)' }}
          </el-descriptions-item>
          <el-descriptions-item label="Content Hash" :span="2">
            <code>{{ record.content_hash || '—' }}</code>
          </el-descriptions-item>
          <el-descriptions-item :label="t('文件路径')" :span="2">
            <code>{{ record.file_path || '—' }}</code>
          </el-descriptions-item>
          <el-descriptions-item v-if="record.error_message" :label="t('错误')" :span="2">
            <span style="color: var(--el-color-danger)">{{ record.error_message }}</span>
          </el-descriptions-item>
        </el-descriptions>
        <div style="margin-top: 16px">
          <el-button
            type="primary"
            :disabled="record.status !== 2"
            :loading="downloading"
            @click="download"
          >
            {{ t('下载 {name}', { name: downloadName }) }}
          </el-button>
        </div>
      </div>
      <div v-if="task" style="margin-top: 16px">
        <TaskProgress :task="task" :polling="polling" />
      </div>
    </template>
  </div>
</template>