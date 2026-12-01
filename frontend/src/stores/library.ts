import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { listLibraries } from '@/api/library'
import type { Library } from '@/api/types'

export const useLibraryStore = defineStore('library', () => {
  const libraries = ref<Library[]>([])
  const loaded = ref(false)
  const currentId = ref<number>(Number(localStorage.getItem('im_library') || 0))

  const current = computed(() => libraries.value.find((l) => l.id === currentId.value) || null)

  async function load(force = false) {
    if (loaded.value && !force) return
    const { list } = await listLibraries({ page: 1, page_size: 200 })
    libraries.value = list
    loaded.value = true
    if (!currentId.value && list.length) {
      setCurrent(list[0].id)
    }
  }

  function setCurrent(id: number) {
    currentId.value = id
    localStorage.setItem('im_library', String(id))
  }

  return { libraries, loaded, currentId, current, load, setCurrent }
})