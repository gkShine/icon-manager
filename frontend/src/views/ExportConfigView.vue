<script setup lang="ts">
import { onMounted, ref, computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import ExportConfigForm from '@/components/ExportConfigForm.vue'
import LicenseSummary from '@/components/LicenseSummary.vue'
import TaskProgress from '@/components/TaskProgress.vue'
import { previewExport, createExport, type ExportInput } from '@/api/export'
import { categoryTree } from '@/api/category'
import { useLibraryStore } from '@/stores/library'
import { useTaskPolling } from '@/composables/useTaskPolling'
import type { Category, ExportPreview } from '@/api/types'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const library = useLibraryStore()
const categories = ref<Category[]>([])
const preview = ref<ExportPreview | null>(null)
const { task, polling, start } = useTaskPolling()

const selectedIconIds = computed(() => {
  const raw = route.query.icon_ids as string
  return raw ? raw.split(',').map(Number).filter(Boolean) : []
})

onMounted(async () => {
  await library.load()
  categories.value = await categoryTree()
})

async function onPreview(input: ExportInput) {
  try {
    preview.value = await previewExport(input)
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function onCreate(input: ExportInput) {
  try {
    const { task_id, export_id } = await createExport(input)
    start(task_id)
    const unwatch = watch(task, (tk) => {
      if (tk && ['succeeded', 'failed', 'cancelled'].includes(tk.status)) {
        unwatch()
        if (tk.status === 'succeeded') {
          ElMessage.success(t('导出完成'))
          router.push(`/exports/${export_id}`)
        } else {
          ElMessage.error(tk.error.message || t('导出失败'))
        }
      }
    })
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}
</script>

<template>
  <div class="im-page">
    <div class="im-page-header">
      <h1 class="im-page-title">{{ t('导出管理 · 导出配置') }}</h1>
      <el-button @click="router.push('/exports/history')">{{ t('导出历史') }}</el-button>
    </div>
    <el-row :gutter="16">
      <el-col :span="14">
        <div class="im-card">
          <ExportConfigForm
            :libraries="library.libraries"
            :categories="categories"
            :selected-icon-ids="selectedIconIds"
            @preview="onPreview"
            @create="onCreate"
          />
        </div>
        <div v-if="task" style="margin-top: 16px">
          <TaskProgress :task="task" :polling="polling" />
        </div>
      </el-col>
      <el-col :span="10">
        <div v-if="preview" class="im-card">
          <h3 style="margin-top: 0">{{ t('预览：{count} 个图标 · {prefix} · {version}', { count: preview.icon_count, prefix: preview.prefix, version: preview.version }) }}</h3>
          <LicenseSummary :groups="preview.license_summary" :warnings="preview.warnings" />
        </div>
        <div v-else class="im-card preview-empty">
          <span class="im-muted">{{ t('点击「预览」后，此处显示图标数量、许可证分布与告警。') }}</span>
        </div>
      </el-col>
    </el-row>
  </div>
</template>

<style scoped>
.preview-empty {
  min-height: 160px;
  display: flex;
  align-items: center;
  justify-content: center;
}
</style>