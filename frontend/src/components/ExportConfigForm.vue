<script setup lang="ts">
import { reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { Library, Category } from '@/api/types'
import type { ExportInput } from '@/api/export'

const { t } = useI18n()

const props = defineProps<{
  libraries: Library[]
  categories: Category[]
  selectedIconIds?: number[]
}>()
const emit = defineEmits<{
  (e: 'preview', input: ExportInput): void
  (e: 'create', input: ExportInput): void
}>()

const form = reactive({
  library_id: 0,
  prefix: '',
  export_type: 1,
  category_ids: [] as number[],
  version: '1.0.0',
  include_info: true,
  include_categories: true,
  include_aliases: true,
  format: 'json',
})

watch(
  () => props.libraries,
  (libs) => {
    if (!form.library_id && libs.length) {
      form.library_id = libs[0].id
      form.prefix = libs[0].prefix
    }
  },
  { immediate: true },
)

watch(
  () => form.library_id,
  (id) => {
    const lib = props.libraries.find((l) => l.id === id)
    if (lib) form.prefix = lib.prefix
  },
)

function buildInput(): ExportInput {
  return {
    library_id: form.library_id,
    prefix: form.prefix,
    export_type: form.export_type,
    category_ids: form.export_type === 2 ? form.category_ids : [],
    icon_ids: form.export_type === 3 ? props.selectedIconIds || [] : [],
    version: form.version,
    include_info: form.include_info,
    include_categories: form.include_categories,
    include_aliases: form.include_aliases,
    format: form.format,
  }
}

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
  <el-form label-width="120px" style="max-width: 640px">
    <el-form-item :label="t('目标图标库')">
      <el-select v-model="form.library_id" :placeholder="t('选择图标库')" style="width: 100%">
        <el-option v-for="l in libraries" :key="l.id" :label="`${l.name} (${l.prefix})`" :value="l.id" />
      </el-select>
    </el-form-item>
    <el-form-item label="Prefix">
      <el-input v-model="form.prefix" :placeholder="t('留空沿用图标库 prefix')" />
    </el-form-item>
    <el-form-item :label="t('导出范围')">
      <el-radio-group v-model="form.export_type">
        <el-radio :value="1">{{ t('全部') }}</el-radio>
        <el-radio :value="2">{{ t('按分类') }}</el-radio>
        <el-radio :value="3" :disabled="!selectedIconIds?.length">{{ t('手动选择 ({n})', { n: selectedIconIds?.length || 0 }) }}</el-radio>
      </el-radio-group>
    </el-form-item>
    <el-form-item v-if="form.export_type === 2" :label="t('分类')">
      <el-select v-model="form.category_ids" multiple filterable style="width: 100%">
        <el-option v-for="c in flatten(categories)" :key="c.id" :label="c.label" :value="c.id" />
      </el-select>
    </el-form-item>
    <el-form-item :label="t('版本号')">
      <el-input v-model="form.version" placeholder="1.0.0" />
    </el-form-item>
    <el-form-item :label="t('包含内容')">
      <el-checkbox v-model="form.include_info">info</el-checkbox>
      <el-checkbox v-model="form.include_categories" :disabled="form.format === 'vue'">categories</el-checkbox>
      <el-checkbox v-model="form.include_aliases">aliases</el-checkbox>
    </el-form-item>
    <el-form-item :label="t('格式')">
      <el-radio-group v-model="form.format">
        <el-radio value="json">{{ t('缩进 JSON') }}</el-radio>
        <el-radio value="minify">{{ t('压缩 JSON') }}</el-radio>
        <el-radio value="vue">{{ t('Vue 组件包') }}</el-radio>
      </el-radio-group>
      <div v-if="form.format === 'vue'" class="im-hint" style="margin-top: 6px">
        {{ t('生成可直接 import 的 Vue 3 组件压缩包（.zip），按需导入、用法类似') }}
        <code>@element-plus/icons-vue</code>{{ t('，已预编译无需额外构建配置。') }}
      </div>
      <div v-else class="im-hint" style="margin-top: 6px">
        {{ t('生成标准 IconifyJSON，供') }} <code>@iconify/vue</code> {{ t('通过 addCollection 使用。') }}
      </div>
    </el-form-item>
    <el-form-item>
      <el-button @click="emit('preview', buildInput())">{{ t('预览') }}</el-button>
      <el-button type="primary" v-perm="'export:create'" @click="emit('create', buildInput())">{{ t('生成导出') }}</el-button>
    </el-form-item>
  </el-form>
</template>