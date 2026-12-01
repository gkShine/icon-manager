import { createRouter, createWebHistory } from 'vue-router'
import { ElMessage } from 'element-plus'
import { getToken } from '@/api/client'
import { useAuthStore } from '@/stores/auth'
import { i18n } from '@/i18n'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', name: 'login', component: () => import('@/views/LoginView.vue'), meta: { public: true } },
    {
      path: '/',
      component: () => import('@/layouts/MainLayout.vue'),
      children: [
        { path: '', name: 'dashboard', component: () => import('@/views/DashboardView.vue'), meta: { perm: 'dashboard:view' } },
        { path: 'market', name: 'market', component: () => import('@/views/MarketView.vue'), meta: { perm: 'source:browse' } },
        { path: 'market/:prefix', name: 'collection', component: () => import('@/views/CollectionDetailView.vue'), meta: { perm: 'source:browse' } },
        { path: 'icons', name: 'icons', component: () => import('@/views/LibraryIconsView.vue'), meta: { perm: 'icon:view' } },
        { path: 'favorites', name: 'favorites', component: () => import('@/views/FavoritesView.vue'), meta: { perm: 'favorite:use' } },
        { path: 'recent', name: 'recent', component: () => import('@/views/RecentView.vue'), meta: { perm: 'favorite:use' } },
        { path: 'categories', name: 'categories', component: () => import('@/views/CategoriesView.vue'), meta: { perm: 'category:view' } },
        { path: 'import', name: 'import', component: () => import('@/views/ImportView.vue'), meta: { perm: 'import:manage' } },
        { path: 'exports', redirect: '/exports/config' },
        { path: 'exports/config', name: 'exports-config', component: () => import('@/views/ExportConfigView.vue'), meta: { perm: 'export:view' } },
        { path: 'exports/history', name: 'exports-history', component: () => import('@/views/ExportHistoryView.vue'), meta: { perm: 'export:view' } },
        { path: 'exports/:id', name: 'export-detail', component: () => import('@/views/ExportDetailView.vue'), meta: { perm: 'export:view' } },
        { path: 'settings', name: 'settings', component: () => import('@/views/SettingsView.vue'), meta: { perm: 'library:manage' } },
        { path: 'verify', name: 'verify', component: () => import('@/views/VerifyRenderView.vue'), meta: { perm: 'icon:view' } },
        { path: 'system/users', name: 'system-users', component: () => import('@/views/UsersView.vue'), meta: { perm: 'user:manage' } },
        { path: 'system/roles', name: 'system-roles', component: () => import('@/views/RolesView.vue'), meta: { perm: 'role:manage' } },
        { path: 'system/audit', name: 'system-audit', component: () => import('@/views/AuditView.vue'), meta: { perm: 'audit:view' } },
      ],
    },
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
})

router.beforeEach(async (to) => {
  if (to.meta.public) return true
  if (!getToken()) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }
  const auth = useAuthStore()
  const u = await auth.ensureMe()
  if (!u) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }
  const perm = to.meta.perm as string | undefined
  if (perm && !auth.hasPerm(perm)) {
    ElMessage.warning(i18n.global.t('无权限访问该页面'))
    if (to.name === 'dashboard') return true
    return { name: 'dashboard' }
  }
  return true
})

export default router