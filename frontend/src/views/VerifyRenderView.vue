<script setup lang="ts">
import { onMounted, ref, computed } from 'vue'
import { Icon, addCollection, iconLoaded } from '@iconify/vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { listExports } from '@/api/export'
import { downloadBlob } from '@/api/client'
import type { IconExport } from '@/api/types'

const { t } = useI18n()
const exports = ref<IconExport[]>([])
const selectedId = ref<number | null>(null)
const prefix = ref('')
const names = ref<string[]>([])
const loading = ref(false)
const loadedCount = computed(() => names.value.filter((n) => iconLoaded(`${prefix.value}:${n}`)).length)

onMounted(async () => {
  const { list } = await listExports({ page: 1, page_size: 50 })
  exports.value = list.filter((e) => e.status === 2)
  if (exports.value.length) selectedId.value = exports.value[0].id
})

async function render() {
  if (!selectedId.value) return
  loading.value = true
  names.value = []
  try {
    const blob = await downloadBlob(`/exports/${selectedId.value}/download`)
    const text = await blob.text()
    const data = JSON.parse(text)
    if (!data.prefix || !data.icons) {
      ElMessage.error(t('不是有效的 IconifyJSON'))
      return
    }
    addCollection(data)
    prefix.value = data.prefix
    names.value = Object.keys(data.icons)
    ElMessage.success(t('已离线注册 {n} 个图标（{prefix}）', { n: names.value.length, prefix: data.prefix }))
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="im-page">
    <div class="im-page-header">
      <h1 class="im-page-title">{{ t('离线渲染验证') }}</h1>
    </div>
    <div class="im-card">
      <p class="im-hint">
        {{ t('通过认证接口下载已导出的 IconifyJSON，使用 addCollection 本地注册后渲染。') }}
        {{ t('全程不请求公共 Iconify API（api.iconify.design），可在浏览器 Network 面板核验。') }}
      </p>
      <el-space>
        <el-select v-model="selectedId" :placeholder="t('选择导出记录')" style="width: 320px">
          <el-option
            v-for="e in exports"
            :key="e.id"
            :label="`${e.prefix} @ ${e.version}` + t('（{n} 图标）', { n: e.icon_count })"
            :value="e.id"
          />
        </el-select>
        <el-button type="primary" :loading="loading" :disabled="!selectedId" @click="render">
          {{ t('加载并渲染') }}
        </el-button>
      </el-space>
      <div v-if="prefix" style="margin-top: 12px">
        <el-tag type="success">prefix: {{ prefix }}</el-tag>
        <el-tag style="margin-left: 8px">{{ t('已渲染 {loaded} / {total}', { loaded: loadedCount, total: names.length }) }}</el-tag>
      </div>
    </div>

    <div v-if="names.length" class="im-card" style="margin-top: 16px">
      <div class="verify-grid">
        <div v-for="n in names" :key="n" class="verify-cell">
          <Icon v-if="iconLoaded(`${prefix}:${n}`)" :icon="`${prefix}:${n}`" :width="32" :height="32" />
          <span class="verify-name">{{ n }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.verify-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(96px, 1fr));
  gap: 12px;
}
.verify-cell {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  padding: 12px 4px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 8px;
}
.verify-name {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  word-break: break-all;
  text-align: center;
}
</style>