import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import * as authApi from '@/api/auth'
import { getToken } from '@/api/client'
import type { User } from '@/api/types'

export const useAuthStore = defineStore('auth', () => {
  const user = ref<User | null>(null)
  const token = ref<string>(getToken())
  let mePromise: Promise<User | null> | null = null

  const permissions = computed<string[]>(() => user.value?.permissions ?? [])
  const isAdmin = computed(() => user.value?.role === 'admin')

  function hasPerm(code: string): boolean {
    if (!user.value) return false
    if (isAdmin.value) return true
    return permissions.value.includes(code)
  }

  function hasAnyPerm(...codes: string[]): boolean {
    return codes.some((c) => hasPerm(c))
  }

  async function login(username: string, password: string) {
    user.value = await authApi.login(username, password)
    token.value = getToken()
  }

  // ensureMe memoizes the in-flight /auth/me call so the router guard and
  // App.vue share one request.
  function ensureMe(): Promise<User | null> {
    if (user.value) return Promise.resolve(user.value)
    if (!getToken()) return Promise.resolve(null)
    if (!mePromise) {
      mePromise = authApi
        .me()
        .then((u) => {
          user.value = u
          return u
        })
        .catch(() => {
          user.value = null
          return null
        })
        .finally(() => {
          mePromise = null
        })
    }
    return mePromise
  }

  function logout() {
    authApi.logout()
    user.value = null
    token.value = ''
  }

  return { user, token, permissions, isAdmin, hasPerm, hasAnyPerm, login, ensureMe, logout }
})