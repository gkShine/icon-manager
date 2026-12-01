<script setup lang="ts">
import { onMounted, ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { recentIcons } from '@/api/favorite'
import { useLibraryStore } from '@/stores/library'
import IconGrid from '@/components/IconGrid.vue'
import IconDetailDrawer from '@/components/IconDetailDrawer.vue'
import type { Icon } from '@/api/types'

const { t } = useI18n()
const library = useLibraryStore()
const icons = ref<Icon[]>([])
const loading = ref(false)
const detailVisible = ref(false)
const detailIcon = ref<Icon | null>(null)
const prefix = computed(() => library.current?.prefix || 'icon')

onMounted(async () => {
  await library.load()
  loading.value = true
  try {
    icons.value = await recentIcons(60)
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div class="im-page">
    <div class="im-page-header">
      <h1 class="im-page-title">{{ t('最近使用') }}</h1>
    </div>
    <div v-loading="loading">
      <IconGrid
        :icons="icons"
        :prefix="prefix"
        :selectable="false"
        @open="(i: Icon) => { detailIcon = i; detailVisible = true }"
      />
    </div>
    <IconDetailDrawer v-model="detailVisible" :icon="detailIcon" :prefix="prefix" />
  </div>
</template>