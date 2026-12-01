<script setup lang="ts">
import { onMounted, ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { listFavorites, removeFavorite } from '@/api/favorite'
import { useLibraryStore } from '@/stores/library'
import IconGrid from '@/components/IconGrid.vue'
import IconDetailDrawer from '@/components/IconDetailDrawer.vue'
import type { Icon } from '@/api/types'

const { t } = useI18n()
const library = useLibraryStore()
const icons = ref<Icon[]>([])
const total = ref(0)
const page = ref(1)
const loading = ref(false)
const detailVisible = ref(false)
const detailIcon = ref<Icon | null>(null)
const prefix = computed(() => library.current?.prefix || 'icon')

async function load() {
  loading.value = true
  try {
    const { list, meta } = await listFavorites({ page: page.value, page_size: 48 })
    icons.value = list
    total.value = meta.total
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    loading.value = false
  }
}
onMounted(async () => {
  await library.load()
  await load()
})

async function toggleFavorite(icon: Icon) {
  if (icon.favorite) {
    await removeFavorite(icon.id)
    await load()
  }
}
</script>

<template>
  <div class="im-page">
    <div class="im-page-header">
      <h1 class="im-page-title">{{ t('我的收藏') }}</h1>
    </div>
    <div v-loading="loading">
      <IconGrid
        :icons="icons"
        :prefix="prefix"
        :selectable="false"
        @open="(i: Icon) => { detailIcon = i; detailVisible = true }"
        @toggle-favorite="toggleFavorite"
      />
    </div>
    <el-pagination
      v-if="total > 48"
      layout="prev, pager, next"
      :total="total"
      :page-size="48"
      :current-page="page"
      style="margin-top: 12px; justify-content: center"
      @current-change="(p: number) => { page = p; load() }"
    />
    <IconDetailDrawer v-model="detailVisible" :icon="detailIcon" :prefix="prefix" @favorite="toggleFavorite" @deleted="load" />
  </div>
</template>