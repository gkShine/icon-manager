<script setup lang="ts">
import { onMounted, ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import SvgUploadDropzone from '@/components/SvgUploadDropzone.vue'
import TaskProgress from '@/components/TaskProgress.vue'
import ImportResultList from '@/components/ImportResultList.vue'
import { uploadSvg } from '@/api/icon'
import { importIconifyJson, importIconfontJs } from '@/api/imports'
import { categoryTree } from '@/api/category'
import { listTags } from '@/api/tag'
import { useLibraryStore } from '@/stores/library'
import { useTaskPolling } from '@/composables/useTaskPolling'
import type { Category, Tag, TaskResultItem } from '@/api/types'

const { t } = useI18n()
const library = useLibraryStore()
const files = ref<File[]>([])
const categories = ref<Category[]>([])
const tags = ref<Tag[]>([])
const submitting = ref(false)
const resultItems = ref<TaskResultItem[]>([])
const { task, polling, start } = useTaskPolling()

const form = ref({
  library_id: 0,
  color_mode: 'currentColor',
  name_strategy: 'keep',
  name_prefix: '',
  strip_prefix: '',
  category_ids: [] as number[],
  tag_ids: [] as number[],
})

onMounted(async () => {
  await library.load()
  form.value.library_id = library.currentId
  categories.value = await categoryTree(library.currentId || undefined)
  tags.value = await listTags()
})

watch(() => library.currentId, (id) => {
  form.value.library_id = id
  categoryTree(id || undefined).then((c) => (categories.value = c))
})

function isJson(f: File) {
  return f.name.toLowerCase().endsWith('.json')
}

function isJs(f: File) {
  return f.name.toLowerCase().endsWith('.js')
}

const hasJs = computed(() => files.value.some(isJs))

async function submit() {
  if (!files.value.length) {
    ElMessage.warning(t('请先选择文件'))
    return
  }
  if (!form.value.library_id) {
    ElMessage.warning(t('请选择目标图标库'))
    return
  }
  const jsFiles = files.value.filter(isJs)
  if (jsFiles.length && jsFiles.length !== files.value.length) {
    ElMessage.warning(t('iconfont.js 需单独导入，请勿与其他文件混选'))
    return
  }
  if (jsFiles.length > 1) {
    ElMessage.warning(t('iconfont.js 仅支持单文件导入'))
    return
  }
  submitting.value = true
  resultItems.value = []
  try {
    const jsonFiles = files.value.filter(isJson)
    let task_id: number
    if (jsFiles.length) {
      const res = await importIconfontJs(jsFiles[0], {
        library_id: form.value.library_id,
        color_mode: form.value.color_mode,
        name_strategy: form.value.name_strategy,
        name_prefix: form.value.name_prefix,
        strip_prefix: form.value.strip_prefix,
        category_ids: form.value.category_ids,
        tag_ids: form.value.tag_ids,
      })
      task_id = res.task_id
    } else if (jsonFiles.length && jsonFiles.length === files.value.length) {
      const res = await importIconifyJson(jsonFiles[0], {
        library_id: form.value.library_id,
        color_mode: form.value.color_mode,
        name_strategy: form.value.name_strategy,
        name_prefix: form.value.name_prefix,
        category_ids: form.value.category_ids,
        tag_ids: form.value.tag_ids,
      })
      task_id = res.task_id
    } else {
      const res = await uploadSvg(files.value.filter((f) => !isJson(f)), {
        library_id: form.value.library_id,
        color_mode: form.value.color_mode,
        name_strategy: form.value.name_strategy,
        name_prefix: form.value.name_prefix,
        category_ids: form.value.category_ids,
        tag_ids: form.value.tag_ids,
      })
      task_id = res.task_id
    }
    start(task_id)
    const unwatch = watch(task, (tk) => {
      if (tk && ['succeeded', 'failed', 'cancelled'].includes(tk.status)) {
        resultItems.value = tk.result?.items || []
        unwatch()
        if (tk.status === 'succeeded') ElMessage.success(t('处理完成'))
        else if (tk.status === 'failed') ElMessage.error(tk.error.message || t('处理失败'))
      }
    })
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    submitting.value = false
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
  <div class="im-page">
    <div class="im-page-header">
      <h1 class="im-page-title">{{ t('导入管理') }}</h1>
    </div>
    <el-row :gutter="16">
      <el-col :span="14">
        <div class="im-card">
          <SvgUploadDropzone @files="(f: File[]) => (files = f)" />
          <div v-if="hasJs" class="im-hint" style="margin-top: 10px">
            {{ t('已识别 iconfont.js：将解析其中 <symbol> 精灵图，逐个图标走安全处理后入库。') }}
          </div>
        </div>
        <div v-if="task" style="margin-top: 16px">
          <TaskProgress :task="task" :polling="polling" />
        </div>
        <div v-if="resultItems.length" class="im-card" style="margin-top: 16px">
          <h3 style="margin-top: 0">{{ t('处理结果') }}</h3>
          <ImportResultList :items="resultItems" />
        </div>
      </el-col>
      <el-col :span="10">
        <div class="im-card">
          <el-form label-width="100px">
            <el-form-item :label="t('目标图标库')">
              <el-select v-model="form.library_id" :placeholder="t('选择图标库')" style="width: 100%">
                <el-option v-for="l in library.libraries" :key="l.id" :label="`${l.name} (${l.prefix})`" :value="l.id" />
              </el-select>
            </el-form-item>
            <el-form-item :label="t('颜色处理')">
              <el-radio-group v-model="form.color_mode">
                <el-radio value="currentColor">{{ t('单色转 currentColor') }}</el-radio>
                <el-radio value="keep">{{ t('保留原色') }}</el-radio>
              </el-radio-group>
            </el-form-item>
            <el-form-item :label="t('命名策略')">
              <el-radio-group v-model="form.name_strategy">
                <el-radio value="keep">{{ t('保留原名') }}</el-radio>
                <el-radio value="prefix">{{ t('加前缀') }}</el-radio>
              </el-radio-group>
            </el-form-item>
            <el-form-item v-if="form.name_strategy === 'prefix'" :label="t('名称前缀')">
              <el-input v-model="form.name_prefix" />
            </el-form-item>
            <el-form-item v-if="hasJs" :label="t('去除前缀')">
              <el-input v-model="form.strip_prefix" :placeholder="t('例如 gkc-icon-（可选）')" />
              <div class="im-hint">
                {{ t('从 symbol id 开头移除该前缀；留空时自动去除 icon- 前缀，其余字符转为 kebab-case。') }}
              </div>
            </el-form-item>
            <el-form-item :label="t('分类')">
              <el-select v-model="form.category_ids" multiple filterable style="width: 100%">
                <el-option v-for="c in flatten(categories)" :key="c.id" :label="c.label" :value="c.id" />
              </el-select>
            </el-form-item>
            <el-form-item :label="t('标签')">
              <el-select v-model="form.tag_ids" multiple filterable style="width: 100%">
                <el-option v-for="tag in tags" :key="tag.id" :label="tag.name" :value="tag.id" />
              </el-select>
            </el-form-item>
            <el-button type="primary" style="width: 100%" :loading="submitting" @click="submit">
              {{ t('上传并安全处理') }}
            </el-button>
          </el-form>
        </div>
      </el-col>
    </el-row>
  </div>
</template>