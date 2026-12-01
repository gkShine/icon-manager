<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Icon } from '@iconify/vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import LangSwitch from '@/components/LangSwitch.vue'

const { t } = useI18n()
const auth = useAuthStore()
const router = useRouter()
const route = useRoute()
const loading = ref(false)
const form = reactive({ username: 'admin', password: '' })

async function onSubmit() {
  if (!form.username || !form.password) {
    ElMessage.warning(t('请输入用户名和密码'))
    return
  }
  loading.value = true
  try {
    await auth.login(form.username, form.password)
    const redirect = (route.query.redirect as string) || '/'
    router.push(redirect)
  } catch (e) {
    ElMessage.error((e as Error).message || t('登录失败'))
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="login">
    <!-- 左侧品牌装饰面板 -->
    <div class="hero">
      <div class="hero-brand">
        <div class="hero-mark"><Icon icon="ui:grid" :width="20" /></div>
        <span>Icon Manager</span>
      </div>

      <span class="shape circle c1" />
      <span class="shape circle c2" />
      <span class="shape circle c3" />
      <span class="shape square s1" />
      <span class="shape square s2" />
      <span class="shape diamond d1" />

      <div class="hero-art">
        <svg viewBox="0 0 320 240" width="340" height="255" fill="none" xmlns="http://www.w3.org/2000/svg">
          <rect x="40" y="40" width="240" height="160" rx="16" fill="#ffffff" stroke="#d2dfff" stroke-width="2" />
          <rect x="40" y="40" width="240" height="34" rx="16" fill="#ecf2ff" />
          <circle cx="60" cy="57" r="5" fill="#5d87ff" />
          <circle cx="76" cy="57" r="5" fill="#aec4ff" />
          <circle cx="92" cy="57" r="5" fill="#d2dfff" />
          <g fill="#5d87ff">
            <rect x="64" y="94" width="40" height="40" rx="10" opacity="0.9" />
            <rect x="120" y="94" width="40" height="40" rx="10" opacity="0.55" />
            <rect x="176" y="94" width="40" height="40" rx="10" opacity="0.3" />
            <rect x="64" y="146" width="40" height="40" rx="10" opacity="0.3" />
            <rect x="120" y="146" width="40" height="40" rx="10" opacity="0.7" />
            <rect x="176" y="146" width="40" height="40" rx="10" opacity="0.45" />
          </g>
          <path d="M84 108l8 8 14-16" stroke="#fff" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" />
          <circle cx="252" cy="150" r="30" fill="#5d87ff" />
          <path d="M240 150l8 8 16-17" stroke="#fff" stroke-width="3.5" stroke-linecap="round" stroke-linejoin="round" />
        </svg>
      </div>

      <div class="hero-copy">
        <h2>{{ t('一款兼具设计美学与高效管理的图标平台') }}</h2>
        <p>{{ t('搜索 · 安全处理 · 导入 · 分类 · 导出标准 IconifyJSON，一站式企业图标资产管理') }}</p>
      </div>
    </div>

    <!-- 右侧表单 -->
    <div class="panel">
      <div class="lang-corner"><LangSwitch /></div>
      <div class="form-box">
        <h1>{{ t('欢迎回来') }}</h1>
        <p class="subtitle">{{ t('输入您的账号和密码登录') }}</p>
        <el-form label-position="top" @submit.prevent="onSubmit">
          <el-form-item :label="t('用户名')">
            <el-input v-model="form.username" size="large" autocomplete="username" :placeholder="t('请输入用户名')">
              <template #prefix><Icon icon="ui:folder" :width="16" /></template>
            </el-input>
          </el-form-item>
          <el-form-item :label="t('密码')">
            <el-input
              v-model="form.password"
              size="large"
              type="password"
              show-password
              autocomplete="current-password"
              :placeholder="t('请输入密码')"
              @keyup.enter="onSubmit"
            >
              <template #prefix><Icon icon="ui:cog" :width="16" /></template>
            </el-input>
          </el-form-item>
          <el-button type="primary" size="large" class="submit" :loading="loading" @click="onSubmit">
            {{ t('登录') }}
          </el-button>
        </el-form>
        <p class="foot">{{ t('私有化部署 · 安全可信 · 离线渲染') }}</p>
      </div>
    </div>
  </div>
</template>

<style scoped>
.login {
  height: 100vh;
  display: flex;
}
.hero {
  flex: 1.2;
  position: relative;
  overflow: hidden;
  background: linear-gradient(160deg, #eef3ff 0%, #e3ebff 55%, #d7e3ff 100%);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 40px;
}
.hero-brand {
  position: absolute;
  top: 28px;
  left: 32px;
  display: flex;
  align-items: center;
  gap: 10px;
  font-weight: 700;
  font-size: 18px;
  color: var(--im-text);
}
.hero-mark {
  width: 36px;
  height: 36px;
  border-radius: 10px;
  background: linear-gradient(135deg, #5d87ff, #8aa9ff);
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 4px 12px rgba(93, 135, 255, 0.3);
}
.hero-art {
  z-index: 2;
  filter: drop-shadow(0 16px 40px rgba(93, 135, 255, 0.18));
}
.hero-copy {
  z-index: 2;
  text-align: center;
  margin-top: 36px;
  max-width: 460px;
}
.hero-copy h2 {
  font-size: 22px;
  font-weight: 700;
  color: var(--im-text);
  margin: 0 0 12px;
}
.hero-copy p {
  font-size: 14px;
  color: var(--im-text-regular);
  margin: 0;
  line-height: 1.7;
}
.shape {
  position: absolute;
  z-index: 1;
  opacity: 0.5;
}
.circle {
  border-radius: 50%;
  background: #cdd9ff;
}
.c1 { width: 220px; height: 220px; top: -60px; right: -40px; opacity: 0.4; }
.c2 { width: 60px; height: 60px; top: 120px; left: 60px; }
.c3 { width: 28px; height: 28px; bottom: 160px; right: 120px; }
.square {
  background: #bcd0ff;
  border-radius: 8px;
  transform: rotate(15deg);
}
.s1 { width: 70px; height: 70px; bottom: 80px; left: 70px; opacity: 0.45; }
.s2 { width: 40px; height: 40px; top: 200px; right: 80px; opacity: 0.4; }
.diamond {
  background: #aec4ff;
  transform: rotate(45deg);
  border-radius: 6px;
}
.d1 { width: 46px; height: 46px; bottom: 220px; left: 160px; opacity: 0.4; }

.panel {
  flex: 1;
  position: relative;
  background: var(--im-surface);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40px;
}
.lang-corner {
  position: absolute;
  top: 24px;
  right: 28px;
}
.form-box {
  width: 100%;
  max-width: 380px;
}
.form-box h1 {
  font-size: 28px;
  font-weight: 700;
  color: var(--im-text);
  margin: 0 0 8px;
}
.subtitle {
  color: var(--im-text-secondary);
  font-size: 14px;
  margin: 0 0 32px;
}
.submit {
  width: 100%;
  margin-top: 8px;
  font-weight: 600;
  letter-spacing: 2px;
}
.foot {
  margin-top: 28px;
  text-align: center;
  font-size: 12px;
  color: var(--im-text-secondary);
}
@media (max-width: 860px) {
  .hero { display: none; }
}
</style>