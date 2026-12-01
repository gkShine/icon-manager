import { createI18n } from 'vue-i18n'
import zhCN from './locales/zh-CN'
import enUS from './locales/en-US'
import jaJP from './locales/ja-JP'

export type Locale = 'zh-CN' | 'en-US' | 'ja-JP'

const STORAGE_KEY = 'im-locale'

function detect(): Locale {
  const saved = localStorage.getItem(STORAGE_KEY)
  if (saved === 'zh-CN' || saved === 'en-US' || saved === 'ja-JP') return saved
  const nav = (navigator.language || '').toLowerCase()
  if (nav.startsWith('ja')) return 'ja-JP'
  if (nav.startsWith('en')) return 'en-US'
  return 'zh-CN'
}

// 中文源文案即 key：zh-CN 仅含占位符 key 的恒等映射（缺失回退不做插值），其余缺失 key 原样返回中文。
export const i18n = createI18n({
  legacy: false,
  locale: detect(),
  fallbackLocale: 'zh-CN',
  missingWarn: false,
  fallbackWarn: false,
  messages: {
    'zh-CN': zhCN,
    'en-US': enUS,
    'ja-JP': jaJP,
  },
})

export function setLocale(l: Locale) {
  i18n.global.locale.value = l
  localStorage.setItem(STORAGE_KEY, l)
  document.documentElement.lang = l
}

document.documentElement.lang = i18n.global.locale.value