<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  listUsers,
  createUser,
  updateUser,
  deleteUser,
  resetUserPassword,
  type UserCreateInput,
} from '@/api/user'
import { listRoles } from '@/api/role'
import { useAuthStore } from '@/stores/auth'
import type { Role, User } from '@/api/types'

const { t } = useI18n()

const auth = useAuthStore()
const users = ref<User[]>([])
const roles = ref<Role[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const keyword = ref('')
const roleFilter = ref('')
const statusFilter = ref('')
const loading = ref(false)

const dialogVisible = ref(false)
const editing = ref<User | null>(null)
const form = ref<UserCreateInput>({ username: '', password: '', role: 'viewer', display_name: '', email: '' })
const saving = ref(false)

const pwVisible = ref(false)
const pwTarget = ref<User | null>(null)
const pwValue = ref('')

async function load() {
  loading.value = true
  try {
    const params: Record<string, unknown> = { page: page.value, page_size: pageSize.value }
    if (keyword.value) params.keyword = keyword.value
    if (roleFilter.value) params.role = roleFilter.value
    if (statusFilter.value !== '') params.status = Number(statusFilter.value)
    const { list, meta } = await listUsers(params)
    users.value = list
    total.value = meta.total
  } catch (e) {
    ElMessage.error(t((e as Error).message))
  } finally {
    loading.value = false
  }
}

async function loadRoles() {
  try {
    roles.value = await listRoles()
  } catch {
    roles.value = []
  }
}

onMounted(() => {
  load()
  loadRoles()
})

function search() {
  page.value = 1
  load()
}

function isSelf(row: User) {
  return auth.user?.id === row.id
}

function openCreate() {
  editing.value = null
  form.value = { username: '', password: '', role: 'viewer', display_name: '', email: '' }
  dialogVisible.value = true
}

function openEdit(row: User) {
  editing.value = row
  form.value = {
    username: row.username,
    password: '',
    role: row.role,
    display_name: row.display_name || '',
    email: row.email || '',
  }
  dialogVisible.value = true
}

async function submit() {
  saving.value = true
  try {
    if (editing.value) {
      await updateUser(editing.value.id, {
        display_name: form.value.display_name,
        email: form.value.email,
        role: form.value.role,
      })
      ElMessage.success(t('已更新'))
    } else {
      await createUser(form.value)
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

async function toggleStatus(row: User, active: boolean) {
  try {
    await updateUser(row.id, { status: active ? 1 : 0 })
    ElMessage.success(active ? t('已启用') : t('已禁用'))
  } catch (e) {
    ElMessage.error(t((e as Error).message))
  }
  await load()
}

async function remove(row: User) {
  try {
    await ElMessageBox.confirm(t('确定删除用户「{username}」？此操作不可恢复。', { username: row.username }), t('删除确认'), {
      type: 'warning',
      confirmButtonText: t('删除'),
      cancelButtonText: t('取消'),
    })
  } catch {
    return
  }
  try {
    await deleteUser(row.id)
    ElMessage.success(t('已删除'))
    await load()
  } catch (e) {
    ElMessage.error(t((e as Error).message))
  }
}

function openReset(row: User) {
  pwTarget.value = row
  pwValue.value = ''
  pwVisible.value = true
}

async function submitReset() {
  if (!pwTarget.value) return
  try {
    await resetUserPassword(pwTarget.value.id, pwValue.value)
    ElMessage.success(t('密码已重置'))
    pwVisible.value = false
  } catch (e) {
    ElMessage.error(t((e as Error).message))
  }
}

function fmtTime(s?: string | null) {
  if (!s) return '—'
  return new Date(s).toLocaleString('zh-CN', { hour12: false })
}
</script>

<template>
  <div class="im-page">
    <div class="im-page-header">
      <h1 class="im-page-title">{{ t('系统管理 · 用户管理') }}</h1>
      <el-button type="primary" @click="openCreate">{{ t('新建用户') }}</el-button>
    </div>
    <div class="im-card">
      <div class="filter-bar">
        <el-input
          v-model="keyword"
          :placeholder="t('搜索用户名 / 显示名')"
          clearable
          style="width: 220px"
          @keyup.enter="search"
          @clear="search"
        />
        <el-select v-model="roleFilter" :placeholder="t('角色')" clearable style="width: 150px" @change="search">
          <el-option v-for="r in roles" :key="r.id" :label="r.name" :value="r.code" />
        </el-select>
        <el-select v-model="statusFilter" :placeholder="t('状态')" clearable style="width: 120px" @change="search">
          <el-option :label="t('启用')" value="1" />
          <el-option :label="t('禁用')" value="0" />
        </el-select>
        <el-button @click="search">{{ t('查询') }}</el-button>
      </div>
      <el-table v-loading="loading" :data="users" size="default">
        <el-table-column prop="username" :label="t('用户名')" width="140" />
        <el-table-column prop="display_name" :label="t('显示名')" width="140" />
        <el-table-column :label="t('角色')" width="120">
          <template #default="{ row }">
            <el-tag size="small" :type="row.role === 'admin' ? 'danger' : row.role === 'editor' ? 'primary' : 'info'">
              {{ row.role_name || row.role }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="email" :label="t('邮箱')" show-overflow-tooltip />
        <el-table-column :label="t('状态')" width="90">
          <template #default="{ row }">
            <el-switch
              :model-value="row.status === 1"
              :disabled="isSelf(row)"
              @change="(v: boolean) => toggleStatus(row, v)"
            />
          </template>
        </el-table-column>
        <el-table-column :label="t('最近登录')" width="170">
          <template #default="{ row }">{{ fmtTime(row.last_login_at) }}</template>
        </el-table-column>
        <el-table-column :label="t('操作')" width="180" fixed="right">
          <template #default="{ row }">
            <div class="row-ops">
              <el-button link size="small" type="primary" @click="openEdit(row)">{{ t('编辑') }}</el-button>
              <el-button link size="small" @click="openReset(row)">{{ t('重置密码') }}</el-button>
              <el-button link size="small" type="danger" :disabled="isSelf(row)" @click="remove(row)">{{ t('删除') }}</el-button>
            </div>
          </template>
        </el-table-column>
      </el-table>
      <div class="pager">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="pageSize"
          :total="total"
          :page-sizes="[20, 50, 100]"
          layout="total, sizes, prev, pager, next"
          @current-change="load"
          @size-change="search"
        />
      </div>
    </div>

    <el-dialog v-model="dialogVisible" :title="editing ? t('编辑用户') : t('新建用户')" width="480px">
      <el-form label-width="80px">
        <el-form-item :label="t('用户名')">
          <el-input v-model="form.username" :disabled="!!editing" :placeholder="t('3-50 位字母/数字/_-')" />
        </el-form-item>
        <el-form-item v-if="!editing" :label="t('密码')">
          <el-input v-model="form.password" type="password" show-password :placeholder="t('至少 8 位，含字母和数字')" />
        </el-form-item>
        <el-form-item :label="t('显示名')">
          <el-input v-model="form.display_name" :placeholder="t('可选')" />
        </el-form-item>
        <el-form-item :label="t('邮箱')">
          <el-input v-model="form.email" :placeholder="t('可选')" />
        </el-form-item>
        <el-form-item :label="t('角色')">
          <el-select v-model="form.role" :disabled="editing ? isSelf(editing) : false" style="width: 100%">
            <el-option v-for="r in roles" :key="r.id" :label="`${r.name} (${r.code})`" :value="r.code" />
          </el-select>
          <div v-if="editing && isSelf(editing)" class="im-hint">{{ t('不能修改自己的角色') }}</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">{{ t('取消') }}</el-button>
        <el-button type="primary" :loading="saving" @click="submit">{{ t('保存') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="pwVisible" :title="t('重置密码')" width="420px">
      <el-form label-width="80px">
        <el-form-item :label="t('用户')">
          <span>{{ pwTarget?.username }}</span>
        </el-form-item>
        <el-form-item :label="t('新密码')">
          <el-input v-model="pwValue" type="password" show-password :placeholder="t('至少 8 位，含字母和数字')" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="pwVisible = false">{{ t('取消') }}</el-button>
        <el-button type="primary" @click="submitReset">{{ t('重置') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.filter-bar {
  display: flex;
  gap: 10px;
  margin-bottom: 14px;
}
.pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 14px;
}
.row-ops {
  display: flex;
  align-items: center;
  gap: 2px;
  white-space: nowrap;
}
.row-ops .el-button {
  margin-left: 0;
  padding: 4px 6px;
}
</style>