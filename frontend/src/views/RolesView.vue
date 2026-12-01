<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { listRoles, createRole, updateRole, deleteRole, listPermissions } from '@/api/role'
import type { PermissionGroup, Role } from '@/api/types'

const { t } = useI18n()

const roles = ref<Role[]>([])
const groups = ref<PermissionGroup[]>([])
const loading = ref(false)

const dialogVisible = ref(false)
const editing = ref<Role | null>(null)
const form = ref({ code: '', name: '', description: '', permissions: [] as string[] })
const saving = ref(false)

const isBuiltinEdit = () => !!editing.value && editing.value.is_builtin === 1

async function load() {
  loading.value = true
  try {
    roles.value = await listRoles()
  } catch (e) {
    ElMessage.error(t((e as Error).message))
  } finally {
    loading.value = false
  }
}

async function loadCatalog() {
  try {
    groups.value = await listPermissions()
  } catch {
    groups.value = []
  }
}

onMounted(() => {
  load()
  loadCatalog()
})

function openCreate() {
  editing.value = null
  form.value = { code: '', name: '', description: '', permissions: [] }
  dialogVisible.value = true
}

function openEdit(row: Role) {
  editing.value = row
  form.value = {
    code: row.code,
    name: row.name,
    description: row.description,
    permissions: [...row.permissions],
  }
  dialogVisible.value = true
}

function groupAll(g: PermissionGroup) {
  return g.permissions.every((p) => form.value.permissions.includes(p.code))
}
function groupSome(g: PermissionGroup) {
  const n = g.permissions.filter((p) => form.value.permissions.includes(p.code)).length
  return n > 0 && n < g.permissions.length
}
function toggleGroup(g: PermissionGroup, checked: boolean) {
  const set = new Set(form.value.permissions)
  for (const p of g.permissions) {
    if (checked) set.add(p.code)
    else set.delete(p.code)
  }
  form.value.permissions = [...set]
}

async function submit() {
  saving.value = true
  try {
    if (editing.value) {
      if (editing.value.is_builtin === 1) {
        await updateRole(editing.value.id, { permissions: form.value.permissions })
      } else {
        await updateRole(editing.value.id, {
          name: form.value.name,
          description: form.value.description,
          permissions: form.value.permissions,
        })
      }
      ElMessage.success(t('已更新，相关用户权限即时生效'))
    } else {
      await createRole(form.value)
      ElMessage.success(t('已创建'))
    }
    dialogVisible.value = false
    await load()
  } catch (e) {
    ElMessage.error(t((e as Error).message))
  } finally {
    saving.value = false
  }
}

async function remove(row: Role) {
  try {
    await ElMessageBox.confirm(t('确定删除角色「{name}」？', { name: row.name }), t('删除确认'), {
      type: 'warning',
      confirmButtonText: t('删除'),
      cancelButtonText: t('取消'),
    })
  } catch {
    return
  }
  try {
    await deleteRole(row.id)
    ElMessage.success(t('已删除'))
    await load()
  } catch (e) {
    ElMessage.error(t((e as Error).message))
  }
}
</script>

<template>
  <div class="im-page">
    <div class="im-page-header">
      <h1 class="im-page-title">{{ t('系统管理 · 角色管理') }}</h1>
      <el-button type="primary" @click="openCreate">{{ t('新建角色') }}</el-button>
    </div>
    <div class="im-card">
      <el-table v-loading="loading" :data="roles" size="default">
        <el-table-column prop="code" :label="t('代码')" width="140" />
        <el-table-column prop="name" :label="t('名称')" width="140" />
        <el-table-column prop="description" :label="t('描述')" show-overflow-tooltip />
        <el-table-column :label="t('类型')" width="90">
          <template #default="{ row }">
            <el-tag size="small" :type="row.is_builtin === 1 ? 'warning' : 'info'">
              {{ row.is_builtin === 1 ? t('内置') : t('自定义') }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="user_count" :label="t('用户数')" width="80" />
        <el-table-column :label="t('权限数')" width="80">
          <template #default="{ row }">{{ row.permissions.length }}</template>
        </el-table-column>
        <el-table-column :label="t('操作')" width="140" fixed="right">
          <template #default="{ row }">
            <el-button v-if="row.code !== 'admin'" text size="small" @click="openEdit(row)">{{ t('编辑') }}</el-button>
            <el-tooltip v-else :content="t('内置管理员拥有全部权限，不可修改')" placement="top">
              <el-button text size="small" disabled>{{ t('锁定') }}</el-button>
            </el-tooltip>
            <el-button text size="small" type="danger" :disabled="row.is_builtin === 1" @click="remove(row)">
              {{ t('删除') }}
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog
      v-model="dialogVisible"
      :title="editing ? t('编辑角色 · {name}', { name: editing.name }) : t('新建角色')"
      width="760px"
      top="6vh"
    >
      <el-form label-width="80px">
        <el-form-item :label="t('代码')">
          <el-input v-model="form.code" :disabled="!!editing" :placeholder="t('小写字母开头，2-64 位')" />
        </el-form-item>
        <el-form-item :label="t('名称')">
          <el-input v-model="form.name" :disabled="isBuiltinEdit()" :placeholder="t('角色显示名')" />
        </el-form-item>
        <el-form-item :label="t('描述')">
          <el-input v-model="form.description" :disabled="isBuiltinEdit()" type="textarea" :rows="2" />
        </el-form-item>
        <el-form-item :label="t('权限矩阵')">
          <div class="matrix">
            <div v-for="g in groups" :key="g.module" class="matrix-group">
              <div class="matrix-head">
                <el-checkbox
                  :model-value="groupAll(g)"
                  :indeterminate="groupSome(g)"
                  @change="(v: boolean) => toggleGroup(g, v)"
                >
                  <span class="matrix-module">{{ g.module_name }}</span>
                </el-checkbox>
              </div>
              <el-checkbox-group v-model="form.permissions" class="matrix-items">
                <el-checkbox v-for="p in g.permissions" :key="p.code" :value="p.code">
                  {{ p.name }}
                </el-checkbox>
              </el-checkbox-group>
            </div>
          </div>
          <div class="im-hint">{{ t('已选 {n} 项权限；保存后对该角色所有用户即时生效', { n: form.permissions.length }) }}</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">{{ t('取消') }}</el-button>
        <el-button type="primary" :loading="saving" @click="submit">{{ t('保存') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.matrix {
  width: 100%;
  border: 1px solid var(--im-border-light);
  border-radius: 10px;
  padding: 8px 14px;
  max-height: 46vh;
  overflow-y: auto;
}
.matrix-group {
  padding: 8px 0;
  border-bottom: 1px dashed var(--im-border-light);
}
.matrix-group:last-child {
  border-bottom: none;
}
.matrix-head {
  margin-bottom: 4px;
}
.matrix-module {
  font-weight: 600;
}
.matrix-items {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 18px;
  padding-left: 24px;
}
</style>