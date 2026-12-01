export type NameStrategy = 'keep' | 'prefix' | 'custom_map';

// toKebab normalizes a filename/label into a lowercase kebab-case icon name.
export function toKebab(input: string): string {
  return input
    .replace(/\.[^.]+$/, '') // strip extension
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
    .replace(/-{2,}/g, '-');
}

export function deriveName(filename: string, declaredName?: string): string {
  const base = declaredName && declaredName.trim() ? declaredName : filename;
  const name = toKebab(base);
  return name || 'icon';
}

export function applyStrategy(
  name: string,
  strategy: NameStrategy,
  namePrefix: string,
  nameMap: Record<string, string>,
): string {
  switch (strategy) {
    case 'prefix':
      return namePrefix ? `${toKebab(namePrefix)}-${name}` : name;
    case 'custom_map':
      return nameMap[name] ? toKebab(nameMap[name]) : name;
    case 'keep':
    default:
      return name;
  }
}