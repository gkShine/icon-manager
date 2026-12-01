<script setup lang="ts">
import { onMounted, ref, watch, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { listIcons, updateIcon, deleteIcon, batchDelete, batchMove, duplicateIcon } from '@/api/icon'
import { addFavorite, removeFavorite } from '@/api/favorite'
import { categoryTree } from '@/api/category'
import { listTags } from '@/api/tag'
import { useLibraryStore } from '@/stores/library'
import { useUrlQuery } from '@/composables/useUrlQuery'
import IconGrid from '@/components/IconGrid.vue'
import IconDetailDrawer from '@/components/IconDetailDrawer.vue'
import IconFilterPanel from '@/components/IconFilterPanel.vue'
import IconSearchBar from '@/components/IconSearchBar.vue'
import IconMultiSelectToolbar from '@/components/IconMultiSelectToolbar.vue'
import type { Icon, Category, Tag } from '@/api/types'

const { t } = useI18n()
const router = useRouter()
const library = useLibraryStore()
const q = useUrlQuery({
  keyword: '',
  source_type: 0,
  category_id: 0,
  tag_id: 0,
  favorite: false,
  page: 1,
  page_size: 48,
  sort: 'updated_at',
})

const icons = ref<Icon[]>([])
const total = ref(0)
const loading = ref(false)
const categories = ref<Category[]>([])
const tags = ref<Tag[]>([])
const selected = ref<number[]>([])

const detailVisible = ref(false)
const detailIcon = ref<Icon | null>(null)

const editVisible = ref(false)
const editForm = ref({ id: 0, name: '', title: '', category_ids: [] as number[], tag_ids: [] as number[] })

const moveVisible = ref(false)
const moveCategoryIds = ref<number[]>([])

const prefix = computed(() => library.current?.prefix || 'icon')

async function load() {
  if (!library.currentId) return
  loading.value = true
  try {
    const { list, meta } = await listIcons({
      library_id: library.currentId,
      keyword: q.keyword || undefined,
      source_type: q.source_type || undefined,
      category_id: q.category_id || undefined,
      tag_id: q.tag_id || undefined,
      favorite: q.favorite || undefined,
      page: q.page,
      page_size: q.page_size,
      sort: q.sort,
    })
    icons.value = list
    total.value = meta.total
    selected.value = []
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  await library.load()
  categories.value = await categoryTree(library.currentId || undefined)
  tags.value = await listTags()
  await load()
})

watch(() => [q.keyword, q.source_type, q.category_id, q.tag_id, q.favorite, q.page, q.page_size, q.sort, library.currentId], load)

function toggleSelect(id: number) {
  selected.value = selected.value.includes(id)
    ? selected.value.filter((x) => x !== id)
    : [...selected.value, id]
}

function openDetail(icon: Icon) {
  detailIcon.value = icon
  detailVisible.value = true
}

async function toggleFavorite(icon: Icon) {
  try {
    if (icon.favorite) await removeFavorite(icon.id)
    else await addFavorite(icon.id)
    icon.favorite = !icon.favorite
    if (detailIcon.value?.id === icon.id) detailIcon.value.favorite = icon.favorite
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function onDeleted(id: number) {
  try {
    await deleteIcon(id)
    ElMessage.success(t('已删除'))
    detailVisible.value = false
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

function openEdit(icon: Icon) {
  editForm.value = {
    id: icon.id,
    name: icon.name,
    title: icon.title,
    category_ids: (icon.categories || []).map((c) => c.id),
    tag_ids: [],
  }
  editVisible.value = true
}

async function saveEdit() {
  try {
    await updateIcon(editForm.value.id, {
      name: editForm.value.name,
      title: editForm.value.title,
      category_ids: editForm.value.category_ids,
    })
    ElMessage.success(t('已保存'))
    editVisible.value = false
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function onBatchDelete() {
  await ElMessageBox.confirm(t('确定删除选中的 {n} 个图标？不可恢复。', { n: selected.value.length }), t('批量删除'), { type: 'warning' })
  try {
    await batchDelete(selected.value)
    ElMessage.success(t('已删除'))
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function onBatchMove() {
  try {
    await batchMove(selected.value, moveCategoryIds.value)
    ElMessage.success(t('已移动'))
    moveVisible.value = false
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

function exportSelected() {
  router.push({ name: 'exports-config', query: { icon_ids: selected.value.join(',') } })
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
      <h1 class="im-page-title">{{ t('全部图标') }}</h1>
      <div style="display: flex; gap: 10px; align-items: center">
        <IconSearchBar v-model="q.keyword" />
        <el-select v-model="q.sort" style="width: 140px">
          <el-option :label="t('最近更新')" value="updated_at" />
          <el-option :label="t('创建时间')" value="created_at" />
          <el-option :label="t('名称')" value="name" />
        </el-select>
        <el-button v-perm="'import:manage'" type="primary" @click="router.push('/import')">{{ t('上传图标') }}</el-button>
      </div>
    </div>

    <IconFilterPanel
      v-model:source-type="q.source_type"
      v-model:category-id="q.category_id"
      v-model:tag-id="q.tag_id"
      v-model:favorite="q.favorite"
      :categories="categories"
      :tags="tags"
      style="margin-bottom: 12px"
    />

    <IconMultiSelectToolbar
      :count="selected.length"
      :total="total"
      @select-all="selected = icons.map((i) => i.id)"
      @clear="selected = []"
      @move="moveVisible = true"
      @delete="onBatchDelete"
      @export="exportSelected"
    />

    <div v-loading="loading">
      <IconGrid
        :icons="icons"
        :prefix="prefix"
        :selected="selected"
        @open="openDetail"
        @toggle-select="toggleSelect"
        @toggle-favorite="toggleFavorite"
      />
    </div>

    <el-pagination
      v-if="total > 0"
      layout="total, sizes, prev, pager, next"
      :total="total"
      :page-sizes="[24, 48, 96, 192]"
      :page-size="q.page_size"
      :current-page="q.page"
      style="margin-top: 12px; justify-content: center"
      @current-change="(p: number) => (q.page = p)"
      @size-change="(s: number) => { q.page_size = s; q.page = 1 }"
    />

    <IconDetailDrawer
      v-model="detailVisible"
      :icon="detailIcon"
      :prefix="prefix"
      @favorite="toggleFavorite"
      @edit="openEdit"
      @deleted="onDeleted"
    />

    <el-dialog v-model="editVisible" :title="t('编辑图标')" width="480px">
      <el-form label-width="90px">
        <el-form-item :label="t('名称')">
          <el-input v-model="editForm.name" />
        </el-form-item>
        <el-form-item :label="t('标题')">
          <el-input v-model="editForm.title" />
        </el-form-item>
        <el-form-item :label="t('分类')">
          <el-select v-model="editForm.category_ids" multiple filterable style="width: 100%">
            <el-option v-for="c in flatten(categories)" :key="c.id" :label="c.label" :value="c.id" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="editVisible = false">{{ t('取消') }}</el-button>
        <el-button type="primary" @click="saveEdit">{{ t('保存') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="moveVisible" :title="t('移动分类')" width="420px">
      <p class="im-muted">{{ t('将替换选中图标的分类（{n} 个）', { n: selected.length }) }}</p>
      <el-select v-model="moveCategoryIds" multiple filterable style="width: 100%">
        <el-option v-for="c in flatten(categories)" :key="c.id" :label="c.label" :value="c.id" />
      </el-select>
      <template #footer>
        <el-button @click="moveVisible = false">{{ t('取消') }}</el-button>
        <el-button type="primary" @click="onBatchMove">{{ t('确定') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>