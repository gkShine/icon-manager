<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { listCollections, syncCatalog } from '@/api/source'
import { getTask } from '@/api/task'
import { useUrlQuery } from '@/composables/useUrlQuery'
import type { Collection } from '@/api/types'

const { t } = useI18n()
const router = useRouter()
const q = useUrlQuery({ keyword: '', license: '', page: 1 })
const collections = ref<Collection[]>([])
const total = ref(0)
const loading = ref(false)
const syncing = ref(false)

async function load() {
  loading.value = true
  try {
    const { list, meta } = await listCollections({
      page: q.page,
      page_size: 24,
      keyword: q.keyword || undefined,
      license: q.license || undefined,
    })
    collections.value = list
    total.value = meta.total
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(() => [q.keyword, q.license, q.page], load)

async function onSync() {
  syncing.value = true
  try {
    const { task_id } = await syncCatalog()
    ElMessage.info(t('目录同步任务已提交'))
    for (let i = 0; i < 60; i++) {
      await new Promise((r) => setTimeout(r, 1000))
      const task = await getTask(task_id)
      if (['succeeded', 'failed', 'cancelled'].includes(task.status)) {
        if (task.status === 'succeeded') {
          ElMessage.success(t('目录同步完成'))
          await load()
        } else {
          ElMessage.error(task.error.message || t('同步失败'))
        }
        break
      }
    }
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    syncing.value = false
  }
}
</script>

<template>
  <div class="im-page">
    <div class="im-page-header">
      <h1 class="im-page-title">{{ t('图标集市场') }}</h1>
      <div style="display: flex; gap: 10px">
        <el-input v-model="q.keyword" :placeholder="t('搜索名称 / prefix / 作者')" clearable style="width: 240px" />
        <el-input v-model="q.license" :placeholder="t('许可证筛选')" clearable style="width: 160px" />
        <el-button v-perm="'sync:manage'" type="primary" :loading="syncing" @click="onSync">{{ t('同步目录') }}</el-button>
      </div>
    </div>

    <div v-loading="loading">
      <el-empty v-if="!loading && collections.length === 0" :description="t('暂无图标集，请先同步目录')" />
      <el-row :gutter="16">
        <el-col v-for="c in collections" :key="c.prefix" :span="6" style="margin-bottom: 16px">
          <div class="im-card coll-card" @click="router.push(`/market/${c.prefix}`)">
            <div style="display: flex; justify-content: space-between; align-items: center">
              <strong>{{ c.name || c.prefix }}</strong>
              <el-tag v-if="c.cached" size="small" type="success">{{ t('已缓存') }}</el-tag>
            </div>
            <div class="im-muted" style="margin: 6px 0">{{ c.prefix }} · {{ t('{n} 图标', { n: c.total }) }}</div>
            <div class="im-muted">{{ c.author || t('未知作者') }}</div>
            <el-tag size="small" :type="c.license ? 'info' : 'warning'" style="margin-top: 8px">
              {{ c.license || 'unknown' }}
            </el-tag>
          </div>
        </el-col>
      </el-row>
      <el-pagination
        v-if="total > 24"
        layout="prev, pager, next"
        :total="total"
        :page-size="24"
        :current-page="q.page"
        style="margin-top: 12px; justify-content: center"
        @current-change="(p: number) => (q.page = p)"
      />
    </div>
  </div>
</template>

<style scoped>
.coll-card {
  cursor: pointer;
  transition: border-color 0.15s;
  height: 130px;
}
.coll-card:hover {
  border-color: #409eff;
}
</style>