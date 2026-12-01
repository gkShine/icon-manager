<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import zhCn from 'element-plus/es/locale/lang/zh-cn'
import en from 'element-plus/es/locale/lang/en'
import ja from 'element-plus/es/locale/lang/ja'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const { locale } = useI18n()
const epLocale = computed(() => (locale.value === 'en-US' ? en : locale.value === 'ja-JP' ? ja : zhCn))

onMounted(() => {
  auth.ensureMe()
})
</script>

<template>
  <el-config-provider :locale="epLocale">
    <router-view />
  </el-config-provider>
</template>