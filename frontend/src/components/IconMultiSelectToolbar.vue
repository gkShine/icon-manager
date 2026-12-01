<script setup lang="ts">
import { useI18n } from 'vue-i18n'

const { t } = useI18n()

defineProps<{ count: number; total: number }>()
const emit = defineEmits<{
  (e: 'select-all'): void
  (e: 'clear'): void
  (e: 'move'): void
  (e: 'delete'): void
  (e: 'export'): void
}>()
</script>

<template>
  <div v-if="count > 0" class="toolbar">
    <span>{{ t('已选择') }} <strong>{{ count }}</strong> / {{ total }}</span>
    <el-button size="small" @click="emit('select-all')">{{ t('全选本页') }}</el-button>
    <el-button size="small" @click="emit('clear')">{{ t('清除') }}</el-button>
    <el-button v-perm="'icon:update'" size="small" type="primary" @click="emit('move')">{{ t('移动分类') }}</el-button>
    <el-button v-perm="'export:create'" size="small" type="success" @click="emit('export')">{{ t('导出所选') }}</el-button>
    <el-button v-perm="'icon:delete'" size="small" type="danger" @click="emit('delete')">{{ t('删除') }}</el-button>
  </div>
</template>

<style scoped>
.toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 12px;
  background: #ecf5ff;
  border: 1px solid #d9ecff;
  border-radius: 8px;
  margin-bottom: 12px;
  flex-wrap: wrap;
}
</style>