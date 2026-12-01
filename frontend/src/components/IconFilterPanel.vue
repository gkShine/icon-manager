<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { Category, Tag } from '@/api/types'

const { t } = useI18n()

defineProps<{
  categories: Category[]
  tags: Tag[]
  sourceType: number
  categoryId: number
  tagId: number
  favorite: boolean
}>()
const emit = defineEmits<{
  (e: 'update:sourceType', v: number): void
  (e: 'update:categoryId', v: number): void
  (e: 'update:tagId', v: number): void
  (e: 'update:favorite', v: boolean): void
}>()

function flatten(nodes: Category[], depth = 0): { id: number; label: string }[] {
  const out: { id: number; label: string }[] = []
  for (const n of nodes) {
    out.push({ id: n.id, label: '— '.repeat(depth) + n.name })
    if (n.children?.length) out.push(...flatten(n.children, depth + 1))
  }
  return out
}
</script>

<template>
  <div style="display: flex; gap: 10px; flex-wrap: wrap; align-items: center">
    <el-select
      :model-value="sourceType || undefined"
      :placeholder="t('全部来源')"
      clearable
      style="width: 130px"
      @update:model-value="emit('update:sourceType', $event ?? 0)"
    >
      <el-option :label="t('公共导入')" :value="1" />
      <el-option :label="t('上传')" :value="2" />
      <el-option :label="t('手工')" :value="3" />
    </el-select>
    <el-select
      :model-value="categoryId || undefined"
      :placeholder="t('全部分类')"
      clearable
      filterable
      style="width: 160px"
      @update:model-value="emit('update:categoryId', $event ?? 0)"
    >
      <el-option v-for="c in flatten(categories)" :key="c.id" :label="c.label" :value="c.id" />
    </el-select>
    <el-select
      :model-value="tagId || undefined"
      :placeholder="t('全部标签')"
      clearable
      filterable
      style="width: 140px"
      @update:model-value="emit('update:tagId', $event ?? 0)"
    >
      <el-option v-for="tag in tags" :key="tag.id" :label="tag.name" :value="tag.id" />
    </el-select>
    <el-checkbox
      :model-value="favorite"
      @update:model-value="emit('update:favorite', $event)"
    >
      {{ t('仅收藏') }}
    </el-checkbox>
  </div>
</template>