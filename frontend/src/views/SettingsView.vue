<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { listLibraries, createLibrary, updateLibrary, deleteLibrary, type LibraryInput } from '@/api/library'
import { useLibraryStore } from '@/stores/library'
import type { Library } from '@/api/types'

const { t } = useI18n()

const library = useLibraryStore()
const libraries = ref<Library[]>([])
const dialogVisible = ref(false)
const editing = ref<Library | null>(null)
const form = ref<LibraryInput>({ name: '', prefix: '', description: '' })

async function load() {
  const { list } = await listLibraries({ page: 1, page_size: 100 })
  libraries.value = list
}
onMounted(load)

function openCreate() {
  editing.value = null
  form.value = { name: '', prefix: '', description: '' }
  dialogVisible.value = true
}
function openEdit(row: Library) {
  editing.value = row
  form.value = { name: row.name, prefix: row.prefix, description: row.description }
  dialogVisible.value = true
}

async function submit() {
  try {
    if (editing.value) {
      await updateLibrary(editing.value.id, { name: form.value.name, description: form.value.description })
      ElMessage.success(t('已更新'))
    } else {
      await createLibrary(form.value)
      ElMessage.success(t('已创建'))
    }
    dialogVisible.value = false
    await load()
    await library.load()
  } catch (e) {
    ElMessage.error(t((e as Error).message))
  }
}

async function remove(row: Library) {
  try {
    await ElMessageBox.confirm(t('确定删除图标库「{name}」？此操作不可恢复。', { name: row.name }), t('删除确认'), {
      type: 'warning',
      confirmButtonText: t('删除'),
      cancelButtonText: t('取消'),
    })
  } catch {
    return
  }
  try {
    await deleteLibrary(row.id)
    ElMessage.success(t('已删除'))
    await load()
    await library.load()
  } catch (e) {
    ElMessage.error(t((e as Error).message))
  }
}
</script>

<template>
  <div class="im-page">
    <div class="im-page-header">
      <h1 class="im-page-title">{{ t('系统管理 · 图标库管理') }}</h1>
      <el-button type="primary" @click="openCreate">{{ t('新建图标库') }}</el-button>
    </div>
    <div class="im-card">
      <el-table :data="libraries" size="default">
        <el-table-column prop="name" :label="t('名称')" />
        <el-table-column prop="prefix" label="Prefix" width="140" />
        <el-table-column prop="description" :label="t('描述')" show-overflow-tooltip />
        <el-table-column prop="version" :label="t('版本')" width="90" />
        <el-table-column :label="t('操作')" width="160">
          <template #default="{ row }">
            <el-button text size="small" @click="openEdit(row)">{{ t('编辑') }}</el-button>
            <el-button text size="small" type="danger" @click="remove(row)">{{ t('删除') }}</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog v-model="dialogVisible" :title="editing ? t('编辑图标库') : t('新建图标库')" width="480px">
      <el-form label-width="80px">
        <el-form-item :label="t('名称')">
          <el-input v-model="form.name" :placeholder="t('企业图标库')" />
        </el-form-item>
        <el-form-item label="Prefix">
          <el-input v-model="form.prefix" placeholder="gokuai" :disabled="!!editing" />
          <div class="im-hint">{{ t('小写字母/数字/连字符，2-32 位，全局唯一，创建后不可改') }}</div>
        </el-form-item>
        <el-form-item :label="t('描述')">
          <el-input v-model="form.description" type="textarea" :rows="2" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">{{ t('取消') }}</el-button>
        <el-button type="primary" @click="submit">{{ t('保存') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>