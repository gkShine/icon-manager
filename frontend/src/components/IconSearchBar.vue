<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { Icon } from '@iconify/vue'

const { t } = useI18n()

defineProps<{ modelValue: string; placeholder?: string }>()
const emit = defineEmits<{ (e: 'update:modelValue', v: string): void }>()
</script>

<template>
  <el-input
    :model-value="modelValue"
    :placeholder="placeholder || t('搜索图标名称')"
    clearable
    style="width: 260px"
    @update:model-value="emit('update:modelValue', $event)"
  >
    <template #prefix>
      <Icon icon="ui:search" :width="16" />
    </template>
  </el-input>
</template>