<script setup lang="ts">
import { onMounted, ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Icon } from '@iconify/vue'
import { dashboardStats } from '@/api/dashboard'
import type { DashboardStats } from '@/api/types'

const { t } = useI18n()
const router = useRouter()
const stats = ref<DashboardStats | null>(null)
const loading = ref(false)

onMounted(async () => {
  loading.value = true
  try {
    stats.value = await dashboardStats()
  } finally {
    loading.value = false
  }
})

const cards = computed(() => [
  { label: t('图标库'), value: stats.value?.library_count ?? 0, icon: 'ui:folder', color: '#5d87ff', bg: '#ecf2ff' },
  { label: t('企业图标总数'), value: stats.value?.icon_count ?? 0, icon: 'ui:grid', color: '#00b42a', bg: '#e8ffea' },
  { label: t('我的收藏'), value: stats.value?.favorite_count ?? 0, icon: 'ui:star', color: '#ff7d00', bg: '#fff7e8' },
  { label: t('许可证待检查'), value: stats.value?.license_pending ?? 0, icon: 'ui:warning', color: '#f53f3f', bg: '#ffece8' },
])

const exportStatus = computed<Record<number, string>>(() => ({ 0: t('排队'), 1: t('处理中'), 2: t('成功'), 3: t('失败') }))
const exportTag: Record<number, string> = { 0: 'info', 1: 'warning', 2: 'success', 3: 'danger' }
</script>

<template>
  <div class="im-page" v-loading="loading">
    <div class="im-page-header">
      <div>
        <h1 class="im-page-title">{{ t('工作台') }}</h1>
        <p class="im-muted" style="margin: 6px 0 0">{{ t('企业图标资产概览与最近动态') }}</p>
      </div>
      <el-button type="primary" @click="router.push('/import')">
        <Icon icon="ui:upload" :width="16" style="margin-right: 6px" />{{ t('上传图标') }}
      </el-button>
    </div>

    <el-row :gutter="16">
      <el-col :span="6" v-for="c in cards" :key="c.label">
        <div class="stat-card">
          <div class="stat-badge" :style="{ background: c.bg, color: c.color }">
            <Icon :icon="c.icon" :width="26" />
          </div>
          <div class="stat-body">
            <div class="stat-num">{{ c.value }}</div>
            <div class="stat-label">{{ c.label }}</div>
          </div>
        </div>
      </el-col>
    </el-row>

    <el-row :gutter="16" style="margin-top: 16px">
      <el-col :span="8">
        <div class="im-card panel">
          <div class="panel-head">
            <h3 class="im-card-title">{{ t('最近导入') }}</h3>
            <el-button link type="primary" size="small" @click="router.push('/import')">{{ t('查看') }}</el-button>
          </div>
          <el-table :data="stats?.recent_imports || []" size="small">
            <el-table-column prop="id" label="ID" width="60" />
            <el-table-column :label="t('数量')" width="80">
              <template #default="{ row }">{{ row.success_count }}/{{ row.total_count }}</template>
            </el-table-column>
            <el-table-column prop="created_at" :label="t('时间')" show-overflow-tooltip />
          </el-table>
        </div>
      </el-col>
      <el-col :span="8">
        <div class="im-card panel">
          <div class="panel-head">
            <h3 class="im-card-title">{{ t('最近导出') }}</h3>
            <el-button link type="primary" size="small" @click="router.push('/exports/history')">{{ t('查看') }}</el-button>
          </div>
          <el-table :data="stats?.recent_exports || []" size="small" @row-click="(r: any) => router.push(`/exports/${r.id}`)">
            <el-table-column prop="prefix" label="Prefix" />
            <el-table-column prop="version" :label="t('版本')" width="80" />
            <el-table-column :label="t('状态')" width="90">
              <template #default="{ row }">
                <el-tag size="small" :type="exportTag[row.status]">{{ exportStatus[row.status] }}</el-tag>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-col>
      <el-col :span="8">
        <div class="im-card panel">
          <div class="panel-head">
            <h3 class="im-card-title">{{ t('最近同步') }}</h3>
            <el-button link type="primary" size="small" @click="router.push('/market')">{{ t('查看') }}</el-button>
          </div>
          <el-table :data="stats?.recent_sync_tasks || []" size="small">
            <el-table-column prop="mode" :label="t('模式')" width="80" />
            <el-table-column prop="prefix" label="Prefix" />
            <el-table-column prop="created_at" :label="t('时间')" show-overflow-tooltip />
          </el-table>
        </div>
      </el-col>
    </el-row>
  </div>
</template>

<style scoped>
.stat-card {
  background: var(--im-surface);
  border: 1px solid var(--im-border-light);
  border-radius: var(--im-radius);
  padding: 22px 20px;
  box-shadow: var(--im-shadow);
  display: flex;
  align-items: center;
  gap: 16px;
  transition: box-shadow 0.2s, transform 0.2s;
}
.stat-card:hover {
  box-shadow: var(--im-shadow-hover);
  transform: translateY(-2px);
}
.stat-badge {
  width: 56px;
  height: 56px;
  border-radius: 14px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}
.stat-num {
  font-size: 30px;
  font-weight: 700;
  color: var(--im-text);
  line-height: 1.1;
}
.stat-label {
  font-size: 13px;
  color: var(--im-text-secondary);
  margin-top: 4px;
}
.panel {
  height: 100%;
}
.panel-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}
.panel-head .im-card-title {
  margin: 0;
}
</style>