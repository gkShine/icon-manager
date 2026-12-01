<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { categoryTree, createCategory, updateCategory, deleteCategory } from '@/api/category'
import { listTags, createTag, deleteTag } from '@/api/tag'
import { useLibraryStore } from '@/stores/library'
import { usePermission } from '@/composables/usePermission'
import CategoryTree from '@/components/CategoryTree.vue'
import type { Category, Tag } from '@/api/types'

const { t } = useI18n()
const { hasPerm } = usePermission()
const library = useLibraryStore()
const tree = ref<Category[]>([])
const tags = ref<Tag[]>([])
const currentId = ref(0)

const catDialog = ref(false)
const catForm = ref({ id: 0, name: '', parent_id: 0 })
const newTag = ref('')

async function load() {
  tree.value = await categoryTree(library.currentId || undefined)
  tags.value = await listTags()
}
onMounted(async () => {
  await library.load()
  await load()
})
watch(() => library.currentId, load)

function openCreate(parentId = 0) {
  catForm.value = { id: 0, name: '', parent_id: parentId }
  catDialog.value = true
}
function openEdit(node: Category) {
  catForm.value = { id: node.id, name: node.name, parent_id: node.parent_id }
  catDialog.value = true
}
async function saveCat() {
  if (!catForm.value.name) {
    ElMessage.warning(t('请输入名称'))
    return
  }
  try {
    if (catForm.value.id) {
      await updateCategory(catForm.value.id, { name: catForm.value.name })
    } else {
      await createCategory({ library_id: library.currentId, name: catForm.value.name, parent_id: catForm.value.parent_id })
    }
    catDialog.value = false
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}
async function removeCat(node: Category) {
  await ElMessageBox.confirm(t('确定删除分类 {name}？', { name: node.name }), t('删除确认'), { type: 'warning' })
  try {
    await deleteCategory(node.id)
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}
async function addTag() {
  if (!newTag.value) return
  try {
    await createTag(newTag.value)
    newTag.value = ''
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}
async function removeTag(tag: Tag) {
  await ElMessageBox.confirm(t('确定删除标签 {name}？', { name: tag.name }), t('删除确认'), { type: 'warning' })
  try {
    await deleteTag(tag.id)
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}
</script>

<template>
  <div class="im-page">
    <div class="im-page-header">
      <h1 class="im-page-title">{{ t('分类与标签') }}</h1>
      <el-button v-perm="'category:manage'" type="primary" @click="openCreate(0)">{{ t('新建根分类') }}</el-button>
    </div>
    <el-row :gutter="16">
      <el-col :span="14">
        <div class="im-card">
          <h3>{{ t('分类树') }}</h3>
          <el-empty v-if="tree.length === 0" :description="t('暂无分类')" />
          <el-tree
            v-else
            :data="tree"
            :props="{ label: 'name', children: 'children' }"
            node-key="id"
            default-expand-all
            :expand-on-click-node="false"
          >
            <template #default="{ data }">
              <span style="display: flex; align-items: center; justify-content: space-between; width: 100%; padding-right: 8px">
                <span>{{ data.name }}</span>
                <span>
                  <el-button v-perm="'category:manage'" link size="small" @click.stop="openCreate(data.id)">{{ t('添加子级') }}</el-button>
                  <el-button v-perm="'category:manage'" link size="small" @click.stop="openEdit(data)">{{ t('编辑') }}</el-button>
                  <el-button v-perm="'category:manage'" link size="small" type="danger" @click.stop="removeCat(data)">{{ t('删除') }}</el-button>
                </span>
              </span>
            </template>
          </el-tree>
        </div>
      </el-col>
      <el-col :span="10">
        <div class="im-card">
          <h3>{{ t('标签') }}</h3>
          <div v-perm="'tag:manage'" style="display: flex; gap: 8px; margin-bottom: 12px">
            <el-input v-model="newTag" :placeholder="t('新标签名称')" @keyup.enter="addTag" />
            <el-button type="primary" @click="addTag">{{ t('添加') }}</el-button>
          </div>
          <el-tag
            v-for="tag in tags"
            :key="tag.id"
            :closable="hasPerm('tag:manage')"
            style="margin: 0 8px 8px 0"
            @close="removeTag(tag)"
          >
            {{ tag.name }}
          </el-tag>
          <el-empty v-if="tags.length === 0" :description="t('暂无标签')" :image-size="60" />
        </div>
      </el-col>
    </el-row>

    <el-dialog v-model="catDialog" :title="catForm.id ? t('编辑分类') : t('新建分类')" width="420px">
      <el-form label-width="80px">
        <el-form-item :label="t('名称')">
          <el-input v-model="catForm.name" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="catDialog = false">{{ t('取消') }}</el-button>
        <el-button type="primary" @click="saveCat">{{ t('保存') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
h3 {
  margin: 0 0 12px;
  font-size: 15px;
}
</style>