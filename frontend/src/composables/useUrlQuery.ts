import { reactive, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

type QueryState = Record<string, string | number | boolean>

export function useUrlQuery<T extends QueryState>(defaults: T) {
  const route = useRoute()
  const router = useRouter()
  const state = reactive({ ...defaults }) as T

  function readFromRoute() {
    for (const key of Object.keys(defaults)) {
      const raw = route.query[key]
      if (raw === undefined || raw === null) continue
      const def = defaults[key]
      if (typeof def === 'number') {
        const n = Number(raw)
        if (!Number.isNaN(n)) (state as QueryState)[key] = n
      } else if (typeof def === 'boolean') {
        ;(state as QueryState)[key] = raw === 'true' || raw === '1'
      } else {
        ;(state as QueryState)[key] = String(raw)
      }
    }
  }

  readFromRoute()

  let timer: ReturnType<typeof setTimeout> | null = null
  let internal = false

  watch(
    () => ({ ...state }),
    () => {
      if (internal) return
      if (timer) clearTimeout(timer)
      timer = setTimeout(() => {
        const query: Record<string, string> = { ...route.query } as Record<string, string>
        for (const key of Object.keys(defaults)) {
          const val = (state as QueryState)[key]
          const def = defaults[key]
          if (val === def || val === '' || val === undefined) {
            delete query[key]
          } else {
            query[key] = String(val)
          }
        }
        router.replace({ query })
      }, 300)
    },
    { deep: true },
  )

  watch(
    () => route.query,
    () => {
      internal = true
      readFromRoute()
      setTimeout(() => {
        internal = false
      }, 0)
    },
  )

  return state
}