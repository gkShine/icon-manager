import type { Directive } from 'vue'
import { useAuthStore } from '@/stores/auth'

// v-perm="'icon:delete'" or v-perm="['a','b']" (any-of). Removes the element
// at mount when the user lacks the permission. For reactive cases use
// v-if="hasPerm(...)" instead.
export const permDirective: Directive<HTMLElement, string | string[]> = {
  mounted(el, binding) {
    const auth = useAuthStore()
    const codes = Array.isArray(binding.value) ? binding.value : [binding.value]
    if (!codes.some((c) => auth.hasPerm(c))) {
      el.parentNode?.removeChild(el)
    }
  },
}