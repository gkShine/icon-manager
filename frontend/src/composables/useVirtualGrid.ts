import { computed, type Ref } from 'vue'
import { useVirtualizer } from '@tanstack/vue-virtual'

export function useVirtualRows(
  parentRef: Ref<HTMLElement | null>,
  rowCount: Ref<number>,
  estimateSize = 180,
) {
  const virtualizer = useVirtualizer({
    get count() {
      return rowCount.value
    },
    getScrollElement: () => parentRef.value,
    estimateSize: () => estimateSize,
    overscan: 4,
  })

  const virtualRows = computed(() => virtualizer.value.getVirtualItems())
  const totalSize = computed(() => virtualizer.value.getTotalSize())

  return { virtualizer, virtualRows, totalSize }
}