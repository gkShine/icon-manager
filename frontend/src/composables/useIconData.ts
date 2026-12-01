import { addIcon, addCollection, iconLoaded } from '@iconify/vue'
import { collectionJson } from '@/api/source'
import type { Icon } from '@/api/types'

const registeredCollections = new Set<string>()

export function fullName(prefix: string, name: string): string {
  return `${prefix}:${name}`
}

// Enterprise icons are rendered from the engine-sanitized body returned by the
// authenticated API. Never use v-html and never query the public Iconify API.
export function registerEnterpriseIcon(prefix: string, icon: Icon): string {
  const name = fullName(prefix, icon.name)
  if (!iconLoaded(name)) {
    addIcon(name, {
      body: icon.body,
      width: icon.width || 24,
      height: icon.height || 24,
    })
  }
  return name
}

export function registerEnterpriseIcons(prefix: string, icons: Icon[]) {
  for (const icon of icons) {
    registerEnterpriseIcon(prefix, icon)
  }
}

export async function ensureCollection(prefix: string): Promise<boolean> {
  if (registeredCollections.has(prefix)) return true
  try {
    const json = await collectionJson(prefix)
    addCollection(json as never)
    registeredCollections.add(prefix)
    return true
  } catch {
    return false
  }
}

export function isIconReady(name: string): boolean {
  return iconLoaded(name)
}