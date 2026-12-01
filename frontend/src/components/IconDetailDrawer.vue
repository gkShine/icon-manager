<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Icon } from '@iconify/vue'
import IconPreview from './IconPreview.vue'
import { fetchIconSvg } from '@/api/icon'
import type { Icon as IconType } from '@/api/types'

const { t } = useI18n()

const props = defineProps<{ modelValue: boolean; icon: IconType | null; prefix: string }>()
const emit = defineEmits<{
  (e: 'update:modelValue', v: boolean): void
  (e: 'favorite', icon: IconType): void
  (e: 'edit', icon: IconType): void
  (e: 'deleted', id: number): void
}>()

const svgSource = ref('')
const loadingSvg = ref(false)
const fullName = computed(() => (props.icon ? `${props.prefix}:${props.icon.name}` : ''))

watch(
  () => [props.modelValue, props.icon?.id],
  async ([open]) => {
    if (open && props.icon) {
      loadingSvg.value = true
      svgSource.value = ''
      try {
        svgSource.value = await fetchIconSvg(props.icon.id)
      } catch {
        svgSource.value = ''
      } finally {
        loadingSvg.value = false
      }
    }
  },
)

async function copy(text: string, label: string) {
  try {
    await navigator.clipboard.writeText(text)
    ElMessage.success(t('{label}已复制', { label }))
  } catch {
    ElMessage.error(t('复制失败'))
  }
}

async function onDelete() {
  if (!props.icon) return
  await ElMessageBox.confirm(t('确定删除图标 {name}？此操作不可恢复。', { name: props.icon.name }), t('删除确认'), {
    type: 'warning',
  })
  emit('deleted', props.icon.id)
}
</script>

<template>
  <el-drawer
    :model-value="modelValue"
    :title="t('图标详情')"
    size="480px"
    @update:model-value="emit('update:modelValue', $event)"
  >
    <div v-if="icon">
      <div style="display: flex; justify-content: center; padding: 20px; background: #fafafa; border-radius: 8px">
        <IconPreview :icon="icon" :prefix="prefix" :size="120" />
      </div>

      <el-descriptions :column="1" border style="margin-top: 16px">
        <el-descriptions-item :label="t('名称')">{{ icon.name }}</el-descriptions-item>
        <el-descriptions-item :label="t('引用名')">
          <span style="display: inline-flex; align-items: center; gap: 6px">
            <code>{{ fullName }}</code>
            <el-button link size="small" @click="copy(fullName, t('引用名'))">
              <Icon icon="ui:copy" :width="16" />
            </el-button>
          </span>
        </el-descriptions-item>
        <el-descriptions-item :label="t('标题')">{{ icon.title || '—' }}</el-descriptions-item>
        <el-descriptions-item :label="t('尺寸')">{{ icon.width }} × {{ icon.height }}</el-descriptions-item>
        <el-descriptions-item :label="t('作者')">{{ icon.author || '—' }}</el-descriptions-item>
        <el-descriptions-item :label="t('许可证')">{{ icon.license || 'unknown' }}</el-descriptions-item>
        <el-descriptions-item :label="t('分类')">
          <el-tag v-for="c in icon.categories || []" :key="c.id" size="small" style="margin-right: 4px">
            {{ c.name }}
          </el-tag>
          <span v-if="!icon.categories?.length">—</span>
        </el-descriptions-item>
        <el-descriptions-item :label="t('标签')">
          <el-tag v-for="tag in icon.tags || []" :key="tag" size="small" type="success" style="margin-right: 4px">
            {{ tag }}
          </el-tag>
          <span v-if="!icon.tags?.length">—</span>
        </el-descriptions-item>
        <el-descriptions-item :label="t('内容 Hash')">
          <span class="im-muted" style="word-break: break-all">{{ icon.content_hash }}</span>
        </el-descriptions-item>
      </el-descriptions>

      <div style="margin-top: 16px; display: flex; gap: 8px; flex-wrap: wrap">
        <el-button v-perm="'favorite:use'" size="small" @click="emit('favorite', icon)">
          {{ icon.favorite ? t('取消收藏') : t('收藏') }}
        </el-button>
        <el-button v-perm="'icon:update'" size="small" @click="emit('edit', icon)">{{ t('编辑') }}</el-button>
        <el-button size="small" @click="copy(svgSource, 'SVG')" :disabled="!svgSource">{{ t('复制 SVG') }}</el-button>
        <el-button v-perm="'icon:delete'" size="small" type="danger" @click="onDelete">{{ t('删除') }}</el-button>
      </div>

      <div style="margin-top: 16px">
        <div class="im-muted" style="margin-bottom: 6px">{{ t('SVG 源码（只读）') }}</div>
        <pre v-loading="loadingSvg" class="im-source-pre">{{ svgSource }}</pre>
      </div>
    </div>
  </el-drawer>
</template>