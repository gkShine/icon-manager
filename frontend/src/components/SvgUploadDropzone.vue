<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Icon } from '@iconify/vue'

const { t } = useI18n()

const emit = defineEmits<{ (e: 'files', files: File[]): void }>()

const dragging = ref(false)
const inputRef = ref<HTMLInputElement | null>(null)
const picked = ref<File[]>([])

function accept(files: FileList | null) {
  if (!files) return
  const arr = Array.from(files)
  picked.value = arr
  emit('files', arr)
}

function onDrop(e: DragEvent) {
  dragging.value = false
  accept(e.dataTransfer?.files ?? null)
}

function formatSize(n: number) {
  if (n < 1024) return `${n} B`
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`
  return `${(n / 1024 / 1024).toFixed(2)} MB`
}

function clear() {
  picked.value = []
  emit('files', [])
}
</script>

<template>
  <div>
    <div
      class="dropzone"
      :class="{ dragging }"
      @dragover.prevent="dragging = true"
      @dragleave.prevent="dragging = false"
      @drop.prevent="onDrop"
      @click="inputRef?.click()"
    >
      <Icon icon="ui:upload" :width="36" style="color: #909399" />
      <p>{{ t('拖拽文件到此处，或点击选择') }}</p>
      <p class="im-muted">{{ t('支持 SVG、ZIP、IconifyJSON、iconfont.js') }}</p>
      <input
        ref="inputRef"
        type="file"
        multiple
        accept=".svg,.zip,.json,.js"
        style="display: none"
        @change="accept(($event.target as HTMLInputElement).files)"
      />
    </div>
    <div v-if="picked.length" style="margin-top: 12px">
      <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 6px">
        <span class="im-muted">{{ t('已选择 {n} 个文件', { n: picked.length }) }}</span>
        <el-button link size="small" @click="clear">{{ t('清空') }}</el-button>
      </div>
      <el-tag v-for="f in picked" :key="f.name" size="small" style="margin: 0 6px 6px 0">
        {{ f.name }} · {{ formatSize(f.size) }}
      </el-tag>
    </div>
  </div>
</template>

<style scoped>
.dropzone {
  border: 2px dashed var(--im-border);
  border-radius: 8px;
  padding: 32px;
  text-align: center;
  cursor: pointer;
  background: #fafafa;
  transition: border-color 0.15s;
}
.dropzone.dragging {
  border-color: #409eff;
  background: #ecf5ff;
}
.dropzone p {
  margin: 8px 0 0;
}
</style>