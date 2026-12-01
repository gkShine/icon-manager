<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Icon } from '@iconify/vue'
import { registerEnterpriseIcon, isIconReady } from '@/composables/useIconData'
import type { Icon as IconType } from '@/api/types'

const props = withDefaults(
  defineProps<{ icon: IconType; prefix: string; size?: number }>(),
  { size: 40 },
)

const name = computed(() => `${props.prefix}:${props.icon.name}`)
const ready = ref(false)

watch(
  () => [props.icon.id, props.icon.body, props.prefix],
  () => {
    registerEnterpriseIcon(props.prefix, props.icon)
    ready.value = isIconReady(name.value)
  },
  { immediate: true },
)
</script>

<template>
  <span class="im-icon-svg" :style="{ width: size + 'px', height: size + 'px' }">
    <Icon v-if="ready" :icon="name" :width="size" :height="size" />
    <span v-else class="im-muted" style="font-size: 11px">…</span>
  </span>
</template>