<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Icon } from '@iconify/vue'
import IconPreview from './IconPreview.vue'
import type { Icon as IconType } from '@/api/types'

const { t } = useI18n()

const props = defineProps<{
  icon: IconType
  prefix: string
  selected?: boolean
  selectable?: boolean
}>()

const emit = defineEmits<{
  (e: 'open', icon: IconType): void
  (e: 'toggle-select', id: number): void
  (e: 'toggle-favorite', icon: IconType): void
}>()

const sourceLabel = computed(() => {
  switch (props.icon.source_type) {
    case 1:
      return t('公共')
    case 2:
      return t('上传')
    case 3:
      return t('手工')
    default:
      return ''
  }
})
</script>

<template>
  <div
    class="icon-card"
    :class="{ selected }"
    @click="emit('open', icon)"
  >
    <div class="icon-card-top">
      <el-checkbox
        v-if="selectable"
        :model-value="selected"
        @click.stop
        @change="emit('toggle-select', icon.id)"
      />
      <el-button
        link
        size="small"
        :title="icon.favorite ? t('取消收藏') : t('收藏')"
        @click.stop="emit('toggle-favorite', icon)"
      >
        <Icon :icon="icon.favorite ? 'ui:star' : 'ui:star-outline'" :width="18" />
      </el-button>
    </div>
    <div class="icon-card-preview">
      <IconPreview :icon="icon" :prefix="prefix" :size="48" />
    </div>
    <div class="icon-card-name" :title="icon.name">{{ icon.name }}</div>
    <div class="icon-card-meta">
      <el-tag size="small" type="info">{{ sourceLabel }}</el-tag>
      <span v-if="icon.license" class="im-muted">{{ icon.license }}</span>
    </div>
  </div>
</template>

<style scoped>
.icon-card {
  border: 1px solid var(--im-border-light);
  border-radius: var(--im-radius);
  padding: 12px;
  cursor: pointer;
  background: var(--im-surface);
  transition: border-color 0.18s, box-shadow 0.18s, transform 0.18s;
  height: 160px;
  display: flex;
  flex-direction: column;
}
.icon-card:hover {
  border-color: var(--im-primary);
  box-shadow: var(--im-shadow-hover);
  transform: translateY(-2px);
}
.icon-card.selected {
  border-color: var(--im-primary);
  box-shadow: 0 0 0 2px rgba(93, 135, 255, 0.2);
  background: var(--im-primary-lighter);
}
.icon-card-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
  height: 24px;
}
.icon-card-preview {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--im-text);
}
.icon-card-name {
  font-size: 13px;
  font-weight: 500;
  text-align: center;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--im-text-regular);
}
.icon-card-meta {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  margin-top: 6px;
}
</style>