import { ref, onUnmounted } from 'vue'
import { getTask } from '@/api/task'
import type { Task, TaskStatus } from '@/api/types'

const TERMINAL: TaskStatus[] = ['succeeded', 'failed', 'cancelled']

export function useTaskPolling() {
  const task = ref<Task | null>(null)
  const polling = ref(false)
  const error = ref('')
  let timer: ReturnType<typeof setTimeout> | null = null
  let stopped = false

  function stop() {
    stopped = true
    polling.value = false
    if (timer) clearTimeout(timer)
    timer = null
  }

  async function poll(id: number, delay = 1000) {
    if (stopped) return
    try {
      const t = await getTask(id)
      task.value = t
      error.value = ''
      if (TERMINAL.includes(t.status)) {
        polling.value = false
        return
      }
    } catch (e) {
      error.value = (e as Error).message
    }
    const next = Math.min(delay * 1.3, 5000)
    timer = setTimeout(() => poll(id, next), delay)
  }

  function start(id: number) {
    stop()
    stopped = false
    task.value = null
    error.value = ''
    polling.value = true
    poll(id, 800)
  }

  onUnmounted(stop)

  return { task, polling, error, start, stop }
}