<script setup lang="ts">
import type { Category } from '@/api/types'

defineProps<{ nodes: Category[]; currentId?: number }>()
const emit = defineEmits<{ (e: 'select', id: number): void }>()

const treeProps = { label: 'name', children: 'children' }

function onClick(data: Category) {
  emit('select', data.id)
}
</script>

<template>
  <el-tree
    :data="nodes"
    :props="treeProps"
    node-key="id"
    :current-node-key="currentId"
    highlight-current
    default-expand-all
    :expand-on-click-node="false"
    @node-click="onClick"
  />
</template>