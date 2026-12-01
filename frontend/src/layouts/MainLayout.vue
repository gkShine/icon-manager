<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Icon } from '@iconify/vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { useLibraryStore } from '@/stores/library'
import { changePassword } from '@/api/auth'
import LangSwitch from '@/components/LangSwitch.vue'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const library = useLibraryStore()

const activeMenu = computed(() => {
  const p = route.path
  if (p.startsWith('/system') || p === '/settings') return p
  if (p.startsWith('/exports')) return p === '/exports/config' ? '/exports/config' : '/exports/history'
  return '/' + (p.split('/')[1] || '')
})
const displayName = computed(() => auth.user?.display_name || auth.user?.username || 'admin')
const avatarChar = computed(() => displayName.value.charAt(0).toUpperCase())
const roleName = computed(() => auth.user?.role_name || auth.user?.role || '')
const showSystem = computed(() => auth.hasAnyPerm('user:manage', 'role:manage', 'audit:view', 'library:manage'))

const pwVisible = ref(false)
const pwForm = ref({ old: '', next: '', confirm: '' })
const pwSaving = ref(false)

onMounted(() => {
  library.load()
})

function onLibraryChange(id: number) {
  library.setCurrent(id)
}

function onUserCommand(cmd: string) {
  if (cmd === 'logout') onLogout()
  if (cmd === 'password') {
    pwForm.value = { old: '', next: '', confirm: '' }
    pwVisible.value = true
  }
}

async function submitPassword() {
  if (!pwForm.value.old || !pwForm.value.next) {
    ElMessage.warning(t('请填写完整'))
    return
  }
  if (pwForm.value.next !== pwForm.value.confirm) {
    ElMessage.warning(t('两次输入的新密码不一致'))
    return
  }
  pwSaving.value = true
  try {
    await changePassword(pwForm.value.old, pwForm.value.next)
    ElMessage.success(t('密码已修改'))
    pwVisible.value = false
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    pwSaving.value = false
  }
}

async function onLogout() {
  try {
    await ElMessageBox.confirm(t('确定退出登录？'), t('提示'), { type: 'warning' })
  } catch {
    return
  }
  auth.logout()
  router.push('/login')
}
</script>

<template>
  <el-container class="layout">
    <el-aside width="230px" class="sidebar">
      <div class="brand">
        <div class="brand-mark">
          <Icon icon="ui:grid" :width="20" />
        </div>
        <div class="brand-text">
          <div class="brand-name">Icon Manager</div>
          <div class="brand-sub">{{ t('企业图标资产平台') }}</div>
        </div>
      </div>
      <el-menu :default-active="activeMenu" router class="side-menu">
        <el-menu-item v-if="auth.hasPerm('dashboard:view')" index="/">
          <Icon icon="ui:dashboard" :width="18" /><span>{{ t('工作台') }}</span>
        </el-menu-item>
        <el-sub-menu v-if="auth.hasPerm('source:browse')" index="public">
          <template #title><Icon icon="ui:store" :width="18" /><span>{{ t('公共图标库') }}</span></template>
          <el-menu-item index="/market">{{ t('图标集市场') }}</el-menu-item>
        </el-sub-menu>
        <el-sub-menu v-if="auth.hasAnyPerm('icon:view', 'favorite:use')" index="mine">
          <template #title><Icon icon="ui:folder" :width="18" /><span>{{ t('我的图标') }}</span></template>
          <el-menu-item v-if="auth.hasPerm('icon:view')" index="/icons">{{ t('全部图标') }}</el-menu-item>
          <el-menu-item v-if="auth.hasPerm('favorite:use')" index="/favorites">{{ t('收藏') }}</el-menu-item>
          <el-menu-item v-if="auth.hasPerm('favorite:use')" index="/recent">{{ t('最近使用') }}</el-menu-item>
        </el-sub-menu>
        <el-menu-item v-if="auth.hasPerm('category:view')" index="/categories">
          <Icon icon="ui:tag" :width="18" /><span>{{ t('分类与标签') }}</span>
        </el-menu-item>
        <el-menu-item v-if="auth.hasPerm('import:manage')" index="/import">
          <Icon icon="ui:upload" :width="18" /><span>{{ t('导入管理') }}</span>
        </el-menu-item>
        <el-sub-menu v-if="auth.hasPerm('export:view')" index="exports">
          <template #title><Icon icon="ui:download" :width="18" /><span>{{ t('导出管理') }}</span></template>
          <el-menu-item index="/exports/config">{{ t('导出配置') }}</el-menu-item>
          <el-menu-item index="/exports/history">{{ t('导出历史') }}</el-menu-item>
        </el-sub-menu>
        <el-menu-item v-if="auth.hasPerm('icon:view')" index="/verify">
          <Icon icon="ui:eye" :width="18" /><span>{{ t('渲染验证') }}</span>
        </el-menu-item>
        <el-sub-menu v-if="showSystem" index="system">
          <template #title><Icon icon="ui:shield" :width="18" /><span>{{ t('系统管理') }}</span></template>
          <el-menu-item v-if="auth.hasPerm('library:manage')" index="/settings">{{ t('图标库管理') }}</el-menu-item>
          <el-menu-item v-if="auth.hasPerm('user:manage')" index="/system/users">{{ t('用户管理') }}</el-menu-item>
          <el-menu-item v-if="auth.hasPerm('role:manage')" index="/system/roles">{{ t('角色管理') }}</el-menu-item>
          <el-menu-item v-if="auth.hasPerm('audit:view')" index="/system/audit">{{ t('审计日志') }}</el-menu-item>
        </el-sub-menu>
      </el-menu>
    </el-aside>

    <el-container>
      <el-header class="header">
        <div class="header-left">
          <span class="header-label">{{ t('当前图标库') }}</span>
          <el-select
            :model-value="library.currentId || undefined"
            :placeholder="t('选择图标库')"
            style="width: 240px"
            @change="onLibraryChange"
          >
            <el-option
              v-for="lib in library.libraries"
              :key="lib.id"
              :label="`${lib.name} (${lib.prefix})`"
              :value="lib.id"
            />
          </el-select>
        </div>
        <div class="header-right">
          <LangSwitch />
          <div class="user-chip">
            <div class="avatar">{{ avatarChar }}</div>
            <span class="username">{{ displayName }}</span>
            <el-tag size="small" type="primary" effect="light">{{ roleName }}</el-tag>
          </div>
          <el-dropdown trigger="click" @command="onUserCommand">
            <el-button size="small" round>{{ t('账户') }}<Icon icon="ui:chevron-down" :width="12" style="margin-left: 4px" /></el-button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="password">{{ t('修改密码') }}</el-dropdown-item>
                <el-dropdown-item command="logout" divided>{{ t('退出登录') }}</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>
      <el-main class="main">
        <router-view />
      </el-main>
    </el-container>

    <el-dialog v-model="pwVisible" :title="t('修改密码')" width="420px">
      <el-form label-width="90px">
        <el-form-item :label="t('原密码')">
          <el-input v-model="pwForm.old" type="password" show-password autocomplete="current-password" />
        </el-form-item>
        <el-form-item :label="t('新密码')">
          <el-input v-model="pwForm.next" type="password" show-password autocomplete="new-password" />
          <div class="im-hint">{{ t('至少 8 位，且包含字母和数字') }}</div>
        </el-form-item>
        <el-form-item :label="t('确认新密码')">
          <el-input v-model="pwForm.confirm" type="password" show-password autocomplete="new-password" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="pwVisible = false">{{ t('取消') }}</el-button>
        <el-button type="primary" :loading="pwSaving" @click="submitPassword">{{ t('保存') }}</el-button>
      </template>
    </el-dialog>
  </el-container>
</template>

<style scoped>
.layout {
  height: 100vh;
}
.sidebar {
  background: var(--im-surface);
  border-right: 1px solid var(--im-border-light);
  display: flex;
  flex-direction: column;
}
.brand {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 20px 20px 16px;
}
.brand-mark {
  width: 40px;
  height: 40px;
  border-radius: 12px;
  background: linear-gradient(135deg, #5d87ff, #8aa9ff);
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 4px 12px rgba(93, 135, 255, 0.3);
  flex-shrink: 0;
}
.brand-name {
  font-size: 17px;
  font-weight: 700;
  color: var(--im-text);
  line-height: 1.2;
}
.brand-sub {
  font-size: 11px;
  color: var(--im-text-secondary);
  margin-top: 2px;
}
.side-menu {
  flex: 1;
  padding: 8px 12px;
  overflow-y: auto;
}
.side-menu :deep(.el-menu-item),
.side-menu :deep(.el-sub-menu__title) {
  height: 46px;
  line-height: 46px;
  border-radius: 10px;
  margin-bottom: 4px;
  color: var(--im-text-regular);
  display: flex;
  align-items: center;
  gap: 10px;
}
.side-menu :deep(.el-menu-item .iconify),
.side-menu :deep(.el-sub-menu__title .iconify) {
  margin-right: 2px;
  color: var(--im-text-secondary);
}
.side-menu :deep(.el-menu-item:hover),
.side-menu :deep(.el-sub-menu__title:hover) {
  background: var(--im-primary-lighter);
  color: var(--im-primary);
}
.side-menu :deep(.el-menu-item.is-active) {
  background: var(--im-primary-light);
  color: var(--im-primary);
  font-weight: 600;
}
.side-menu :deep(.el-menu-item.is-active .iconify) {
  color: var(--im-primary);
}
.side-menu :deep(.el-sub-menu .el-menu-item) {
  height: 40px;
  line-height: 40px;
  padding-left: 44px !important;
  min-width: auto;
}
.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: var(--im-surface);
  border-bottom: 1px solid var(--im-border-light);
  height: 64px;
}
.header-left {
  display: flex;
  align-items: center;
  gap: 12px;
}
.header-label {
  color: var(--im-text-secondary);
  font-size: 13px;
}
.header-right {
  display: flex;
  align-items: center;
  gap: 14px;
}
.user-chip {
  display: flex;
  align-items: center;
  gap: 8px;
}
.avatar {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  background: var(--im-primary-light);
  color: var(--im-primary);
  font-weight: 700;
  font-size: 14px;
  display: flex;
  align-items: center;
  justify-content: center;
}
.username {
  font-size: 14px;
  color: var(--im-text-regular);
  font-weight: 500;
}
.main {
  padding: 0;
  overflow-y: auto;
  background: var(--im-bg);
}
</style>