<script setup lang="ts">
import { useI18n } from 'vue-i18n'

const { t } = useI18n()

defineProps<{
  groups: { license: string; count: number; icons: string[] }[]
  warnings?: string[]
}>()
</script>

<template>
  <div>
    <el-alert
      v-for="(w, i) in warnings || []"
      :key="i"
      :title="w"
      type="warning"
      :closable="false"
      style="margin-bottom: 8px"
    />
    <el-table :data="groups" size="small" border>
      <el-table-column prop="license" :label="t('许可证')" width="180">
        <template #default="{ row }">
          <el-tag :type="row.license === 'unknown' ? 'warning' : 'success'" size="small">
            {{ row.license }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="count" :label="t('图标数')" width="90" />
      <el-table-column :label="t('图标')" min-width="240">
        <template #default="{ row }">
          <span class="im-muted">{{ row.icons.slice(0, 12).join(', ') }}{{ row.icons.length > 12 ? ' …' : '' }}</span>
        </template>
      </el-table-column>
    </el-table>
  </div>
</template>