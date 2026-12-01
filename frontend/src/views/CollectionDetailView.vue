<script setup lang="ts">
import { onMounted, ref, computed, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { Icon } from '@iconify/vue'
import {
  getCollection,
  collectionIcons,
  importFromCollection,
} from '@/api/source'
import { ensureCollection, isIconReady } from '@/composables/useIconData'
import { useUrlQuery } from '@/composables/useUrlQuery'
import { useTaskPolling } from '@/composables/useTaskPolling'
import { useLibraryStore } from '@/stores/library'
import { categoryTree } from '@/api/category'
import { listTags } from '@/api/tag'
import { getTask } from '@/api/task'
import TaskProgress from '@/components/TaskProgress.vue'
import ImportResultList from '@/components/ImportResultList.vue'
import type { Collection, Category, Tag, TaskResultItem } from '@/api/types'

const { t } = useI18n()
const route = useRoute()
const prefix = computed(() => route.params.prefix as string)
const library = useLibraryStore()

const coll = ref<Collection | null>(null)
const names = ref<string[]>([])
const total = ref(0)
const q = useUrlQuery({ page: 1, page_size: 60 })
const keyword = ref('')
const loading = ref(false)
const collectionReady = ref(false)
const selected = ref<Set<string>>(new Set())

const categories = ref<Category[]>([])
const tags = ref<Tag[]>([])

const importVisible = ref(false)
const importForm = ref({
  target_library_id: 0,
  name_strategy: 'keep',
  name_prefix: '',
  color_mode: 'currentColor',
  category_ids: [] as number[],
  tag_ids: [] as number[],
})
const { task, polling, start, stop } = useTaskPolling()
const resultItems = ref<TaskResultItem[]>([])

async function loadNames() {
  loading.value = true
  try {
    const res = await collectionIcons(prefix.value, { page: q.page, page_size: q.page_size, keyword: keyword.value || undefined })
    if (res.notCached) {
      ElMessage.info(t('图标集尚未缓存，正在同步…'))
      await waitTask(res.taskId)
      collectionReady.value = await ensureCollection(prefix.value)
      return loadNames()
    }
    names.value = res.names
    total.value = res.total
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    loading.value = false
  }
}

async function waitTask(id: number) {
  for (let i = 0; i < 120; i++) {
    await new Promise((r) => setTimeout(r, 1000))
    const tk = await getTask(id)
    if (['succeeded', 'failed', 'cancelled'].includes(tk.status)) {
      if (tk.status !== 'succeeded') throw new Error(tk.error.message || t('同步失败'))
      return
    }
  }
  throw new Error(t('同步超时'))
}

onMounted(async () => {
  await library.load()
  try {
    coll.value = await getCollection(prefix.value)
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
  collectionReady.value = await ensureCollection(prefix.value)
  await loadNames()
  categories.value = await categoryTree()
  tags.value = await listTags()
  importForm.value.target_library_id = library.currentId
})

watch([() => q.page, () => q.page_size, keyword], () => loadNames())

function toggle(name: string) {
  const s = new Set(selected.value)
  if (s.has(name)) s.delete(name)
  else s.add(name)
  selected.value = s
}

function selectAllPage() {
  const s = new Set(selected.value)
  for (const n of names.value) s.add(n)
  selected.value = s
}

function openImport() {
  if (selected.value.size === 0) {
    ElMessage.warning(t('请先选择图标'))
    return
  }
  importForm.value.target_library_id = library.currentId
  importVisible.value = true
}

async function doImport() {
  if (!importForm.value.target_library_id) {
    ElMessage.warning(t('请选择目标图标库'))
    return
  }
  importVisible.value = false
  resultItems.value = []
  try {
    const { task_id } = await importFromCollection(prefix.value, {
      names: Array.from(selected.value),
      target_library_id: importForm.value.target_library_id,
      name_strategy: importForm.value.name_strategy,
      name_prefix: importForm.value.name_prefix,
      color_mode: importForm.value.color_mode,
      category_ids: importForm.value.category_ids,
      tag_ids: importForm.value.tag_ids,
    })
    start(task_id)
    const unwatch = watch(task, (tk) => {
      if (tk && ['succeeded', 'failed', 'cancelled'].includes(tk.status)) {
        resultItems.value = tk.result?.items || []
        unwatch()
        if (tk.status === 'succeeded') {
          ElMessage.success(t('导入完成'))
          selected.value = new Set()
        }
      }
    })
  } catch (e) {
    ElMessage.error((e as Error).message)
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
      <div>
        <h1 class="im-page-title">{{ coll?.name || prefix }}</h1>
        <span class="im-muted">
          {{ prefix }} · {{ t('{n} 图标', { n: coll?.total || total }) }} · {{ coll?.author || t('未知作者') }} ·
          {{ coll?.license || 'unknown' }}
        </span>
      </div>
      <div style="display: flex; gap: 10px">
        <el-input v-model="keyword" :placeholder="t('搜索图标名称')" clearable style="width: 220px" />
        <el-button @click="selectAllPage">{{ t('全选本页') }}</el-button>
        <el-button v-perm="'source:import'" type="primary" :disabled="selected.size === 0" @click="openImport">
          {{ t('导入所选 ({n})', { n: selected.size }) }}
        </el-button>
      </div>
    </div>

    <div v-loading="loading" class="picker-grid">
      <el-empty v-if="!loading && names.length === 0" :description="t('没有匹配的图标')" />
      <div
        v-for="name in names"
        :key="name"
        class="picker-cell"
        :class="{ selected: selected.has(name) }"
        @click="toggle(name)"
      >
        <Icon v-if="collectionReady && isIconReady(`${prefix}:${name}`)" :icon="`${prefix}:${name}`" :width="40" :height="40" />
        <span v-else class="im-muted">…</span>
        <span class="picker-name" :title="name">{{ name }}</span>
      </div>
    </div>

    <el-pagination
      v-if="total > 0"
      layout="total, sizes, prev, pager, next"
      :total="total"
      :page-sizes="[30, 60, 120, 200]"
      :page-size="q.page_size"
      :current-page="q.page"
      style="margin-top: 12px; justify-content: center"
      @current-change="(p: number) => (q.page = p)"
      @size-change="(s: number) => { q.page_size = s; q.page = 1 }"
    />

    <div v-if="task" style="margin-top: 16px">
      <TaskProgress :task="task" :polling="polling" @cancel="stop" />
      <div v-if="resultItems.length" style="margin-top: 12px">
        <ImportResultList :items="resultItems" />
      </div>
    </div>

    <el-dialog v-model="importVisible" :title="t('导入到企业图标库')" width="520px">
      <el-form label-width="110px">
        <el-form-item :label="t('目标图标库')">
          <el-select v-model="importForm.target_library_id" style="width: 100%">
            <el-option v-for="l in library.libraries" :key="l.id" :label="`${l.name} (${l.prefix})`" :value="l.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('命名策略')">
          <el-radio-group v-model="importForm.name_strategy">
            <el-radio value="keep">{{ t('保留原名') }}</el-radio>
            <el-radio value="prefix">{{ t('加前缀') }}</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="importForm.name_strategy === 'prefix'" :label="t('名称前缀')">
          <el-input v-model="importForm.name_prefix" :placeholder="t('例如 lucide')" />
        </el-form-item>
        <el-form-item :label="t('颜色处理')">
          <el-radio-group v-model="importForm.color_mode">
            <el-radio value="currentColor">{{ t('单色转 currentColor') }}</el-radio>
            <el-radio value="keep">{{ t('保留原色') }}</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item :label="t('分类')">
          <el-select v-model="importForm.category_ids" multiple filterable style="width: 100%">
            <el-option v-for="c in flatten(categories)" :key="c.id" :label="c.label" :value="c.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('标签')">
          <el-select v-model="importForm.tag_ids" multiple filterable style="width: 100%">
            <el-option v-for="tag in tags" :key="tag.id" :label="tag.name" :value="tag.id" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="importVisible = false">{{ t('取消') }}</el-button>
        <el-button type="primary" @click="doImport">{{ t('确认导入 {n} 个', { n: selected.size }) }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.picker-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(110px, 1fr));
  gap: 12px;
  min-height: 200px;
}
.picker-grid:has(> .el-empty) {
  align-content: center;
}
.picker-grid .el-empty {
  grid-column: 1 / -1;
}
.picker-cell {
  border: 1px solid var(--im-border);
  border-radius: 8px;
  padding: 12px 6px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  background: #fff;
}
.picker-cell.selected {
  border-color: #409eff;
  box-shadow: 0 0 0 2px rgba(64, 158, 255, 0.2);
}
.picker-name {
  font-size: 12px;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>