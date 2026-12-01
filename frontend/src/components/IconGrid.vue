<script setup lang="ts">
import { computed, ref, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import IconCard from './IconCard.vue'
import { useVirtualRows } from '@/composables/useVirtualGrid'
import type { Icon } from '@/api/types'

const { t } = useI18n()

const props = withDefaults(
  defineProps<{
    icons: Icon[]
    prefix: string
    selected?: number[]
    selectable?: boolean
  }>(),
  { selected: () => [], selectable: true },
)

const emit = defineEmits<{
  (e: 'open', icon: Icon): void
  (e: 'toggle-select', id: number): void
  (e: 'toggle-favorite', icon: Icon): void
}>()

const scrollRef = ref<HTMLElement | null>(null)
const columns = ref(6)
const ROW_HEIGHT = 176

function measure() {
  const w = scrollRef.value?.clientWidth ?? 1000
  columns.value = Math.max(2, Math.floor((w - 16) / 160))
}

let ro: ResizeObserver | null = null
onMounted(() => {
  measure()
  if (scrollRef.value) {
    ro = new ResizeObserver(measure)
    ro.observe(scrollRef.value)
  }
})
onUnmounted(() => ro?.disconnect())

const rowCount = computed(() => Math.ceil(props.icons.length / columns.value))
const rows = computed(() => {
  const out: Icon[][] = []
  for (let i = 0; i < props.icons.length; i += columns.value) {
    out.push(props.icons.slice(i, i + columns.value))
  }
  return out
})

const { virtualRows, totalSize } = useVirtualRows(scrollRef, rowCount, ROW_HEIGHT)
const selectedSet = computed(() => new Set(props.selected))
</script>

<template>
  <div ref="scrollRef" class="im-grid-scroll">
    <div v-if="icons.length === 0" class="im-empty">{{ t('暂无图标') }}</div>
    <div v-else :style="{ height: totalSize + 'px', position: 'relative' }">
      <div
        v-for="vr in virtualRows"
        :key="vr.index"
        :style="{
          position: 'absolute',
          top: 0,
          left: 0,
          width: '100%',
          height: ROW_HEIGHT + 'px',
          transform: `translateY(${vr.start}px)`,
          display: 'grid',
          gridTemplateColumns: `repeat(${columns}, 1fr)`,
          gap: '16px',
          padding: '0 8px',
        }"
      >
        <IconCard
          v-for="icon in rows[vr.index]"
          :key="icon.id"
          :icon="icon"
          :prefix="prefix"
          :selectable="selectable"
          :selected="selectedSet.has(icon.id)"
          @open="emit('open', $event)"
          @toggle-select="emit('toggle-select', $event)"
          @toggle-favorite="emit('toggle-favorite', $event)"
        />
      </div>
    </div>
  </div>
</template>