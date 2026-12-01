import { useAuthStore } from '@/stores/auth'

export function usePermission() {
  const auth = useAuthStore()
  return {
    hasPerm: (code: string) => auth.hasPerm(code),
    hasAnyPerm: (...codes: string[]) => auth.hasAnyPerm(...codes),
  }
}